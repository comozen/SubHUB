# 入库自动化流水线设计（事件 → 后处理 step）

> 状态：已实施缓存索引与自动翻译；弹幕、编码后处理未实施
> 日期：2026-12-12
> 范围：外部入库事件、字幕后处理（翻译/校时/编码）、弹幕下载的编排方式
> 相关文档：[弹幕机制调研](danmaku-research.md)

---

## 0. 结论先行

1. `POST /api/v1/add-event`（兼容别名 `add-job`）是**事件**入口，不是任务入口；它只负责受理并广播，不直接执行业务。
2. 入库事件必须先经过**缓存建立（IndexStep）**：主列表、字幕信息缓存、媒体服务器 item id 缓存；它是后续 step 的前置门禁，失败则后续全部跳过。
3. 自动化能力统一抽象为**进程内 Step 接口**（Kind / Enabled / ShouldRun / Run），不引入插件框架、动态加载或进程外插件。
4. 三条链**互不串联**（入库链的前置是缓存建立）：
   - 入库 → 缓存建立 → 翻译（不接编码/校时）
   - 入库 → 缓存建立 → 弹幕（产生新文件）
   - 上传外挂字幕 → 编码 → 简繁 → 校时（现状）
5. 顺序固定由 pipeline 决定：缓存先于一切业务 step；编码必须早于解析类操作（校时、翻译）；简繁转换必须晚于 UTF-8 编码。
6. 自动翻译必须做"已有中文"判断；`ShouldRun` 规则任一命中即跳过（详见 §4）。
7. 用户发起的耗时操作（翻译、校时）落 `TaskRecord`，任务页可见、可取消；自动化中间环节（缓存索引）只写日志；编码保持写盘内联。

---

## 1. 目标 / 非目标

### 目标

- MoviePilot 等工具入库推送后，能按开关自动触发翻译、弹幕下载等后处理。
- 每个自动化能力可独立开关、独立失败、结果可追溯（任务页）。
- 控制重复执行：已有中文、已有弹幕、已完成任务不重复跑。
- 保持 MoviePilot 插件零改动（`add-job` 与 `job_id` 兼容）。

### 非目标

- 不做插件注册/生命周期/版本/权限体系。
- 不做 Go 动态加载或进程外插件 IPC。
- 不做通用任务队列框架；长任务复用现有 `TaskRecord` + 单 worker 模式。
- 不把编码/简繁改成异步任务（它们属于写盘动作）。
- 不在本设计中解决"翻译后校时"，见待定事项。

---

## 2. 现状（可直接复用的积木）

| 积木 | 位置 | 说明 |
|---|---|---|
| 事件入口 | `internal/backend/controllers/v1/api.go` `AddEventHandler` | 入参 `ReqMediaIngestedEvent`，字段与 MoviePilot 插件契约一致；返回 `event_id` + `job_id`（同值） |
| 任务模型 | `internal/models/task_record.go` | `TaskKindTranslate` / `TaskKindTimelineFix`，状态 pending/running/done/failed/cancelled |
| 任务接口 | `base_router.go` `/v1/tasks*` | 列表/删除/终止/对照/重新生成 ASS；对照与重新生成仅对 translate 有意义 |
| 主列表缓存 | `pkg/downloader/cache_info.go` `SetMovieAndSeasonInfoV2` / `AppendMovieToMainList` / `AppendSeriesToMainList` | `movie_main_list.json` / `season_main_list.json`（一级目录）；全量重扫与增量追加并存 |
| 字幕信息缓存 | `pkg/video_list_helper/sub_info_cache.go` | 落盘；`UpdateVideoSubFPaths` 只更新**已存在条目**的字幕文件列表，新视频必须先 `PutMovie`/`PutSeries` |
| 媒体服务器 item id 缓存 | `pkg/logic/media_server_helper/item_id_cache.go` `RebuildItemIDCache` / `MergeRecentItemIDs` | 按路径尾部三段匹配（尾两段兜底）；全量重建与增量合并并存 |
| 编码 | `pkg/save_sub_helper/save_sub_helper.go:57` | 写盘后同步转 UTF-8/GBK，随后做简繁转换（`:68`） |
| 上传后校时 | `pkg/manual_upload_sub_2_local/processor.go:228` | 上传落盘后异步创建 `timeline_fix` 任务并入队 |
| 翻译 | `internal/backend/controllers/v1/translate_embedded.go` | 输入为内嵌文本轨（`video_f_path` + `stream_index`），异步落 `TaskRecord`，产出 SRT/ASS |
| 内嵌轨探测 | `ffmpeg_helper.ProbeEmbeddedTextSubs` | 返回 index/codec/language/title；位图轨不参与翻译 |
| 弹幕识别 | `pkg/sub_helper/sub_helper.go:58` `IsDanmakuSub` | 文件名含 `danmu`（大小写不敏感），前端同口径 |
| 弹幕命名 | 见 `danmaku-research.md` | `<视频名无后缀>.chs[<ProviderId>_danmu].ass`，中间格式为 B 站 XML |
| 单视频刷新 | `VideoListHelper.RefreshOneVideoSubs`、`Downloader.RefreshMediaServerOneVideoSubList` | 写文件后刷新缓存与媒体服务器 |

注意：`TaskRecord` 的取消/删除按 Kind 通用；比对/重新生成 ASS 只适用于 translate，新增 Kind 时需在控制器按 Kind 准入。

---

## 3. 事件与编排

### 3.1 事件

```go
type MediaIngestedEvent struct {
    EventID    string
    VideoFPath string
    VideoType  int  // 0 电影 / 1 剧集
    IsBluray   bool
}
```

- 来源：`AddEventHandler` 校验通过后生成，交给事件总线广播。
- 事件本身**不持久化**；需要追踪的执行结果一律落 `TaskRecord`。
- 派发方式：受理请求立即返回，订阅者各自 goroutine 执行，每个订阅者独立 `recover`，单个 step 失败不影响其他 step 与主进程。

### 3.2 Step 接口

```go
type StepMode int

const (
    StepAsync  StepMode = iota // 落 TaskRecord，由 worker 执行
    StepInline                 // 写盘流程内同步执行
)

type Step interface {
    Kind() string                              // 对应 TaskRecord.Kind
    Mode() StepMode
    Enabled() bool                             // 读取各自设置开关
    ShouldRun(ev MediaIngestedEvent) (bool, string) // false 时返回跳过原因（写日志/结果说明）
    Run(ctx context.Context, ev MediaIngestedEvent, taskID uint) error
}
```

约束：

- Step 之间**不互相调用**，顺序只由 pipeline 决定。
- `ShouldRun` 必须是幂等、轻量的只读判断（ffprobe、文件名匹配、查任务表），不允许发起下载。
- `Run` 的失败写回 `TaskRecord`（failed + error_message），不吞错。

### 3.3 三条链

```
入库事件 add-event
  └─ IndexStep（异步，前置门禁；失败则后续全部跳过）
       ├─ TranslateStep   （异步）
       └─ DanmakuStep     （异步）

上传外挂字幕
  ├─ EncodeStep      （内联，写盘函数内）
  ├─ ChsChtStep      （内联，依赖 UTF-8）
  └─ TimelineFixStep （异步，现状）
```

三条链不串联的原因：翻译的输入是**内嵌轨**，校时的输入是**外挂文件**，弹幕产生的是**新文件**；跨链串联需要先统一"字幕来源"抽象，收益小、风险大。

### 3.4 顺序规则

| 场景 | 顺序 | 理由 |
|---|---|---|
| 上传外挂字幕 | 编码 → 简繁 → 校时 | 解析前必须编码正确；简繁依赖 UTF-8；校时不改编码 |
| 入库翻译 | 翻译 →（可选）重新生成 ASS | 内嵌轨时间轴天然与视频对齐，无需校时 |
| 入库弹幕 | 下载 → 归一化 → 转 ASS → 落盘 → 刷新 | 与字幕链无文件冲突（弹幕文件名含 danmu） |

### 3.5 缓存建立（IndexStep，入库链前置）

入库事件只带来一个物理路径，后续 step 依赖的缓存都不存在，必须先补齐。

**职责**

| 环节 | 动作 |
|---|---|
| 归属判断 | 路径是否落在 `CommonSettings.MoviePaths` / `SeriesPaths` 下；不在则跳过并记录原因（不算错误） |
| 主列表 | 把新视频 / 剧集根目录写入 `movie_main_list.json` / `season_main_list.json` |
| 字幕信息缓存 | 新视频用 `PutMovie` / `PutSeries` 建条目（匹配字幕文件 + ffprobe 内嵌轨）；已存在则 `UpdateVideoSubFPaths` |
| 媒体服务器 item id | 合并最近 N 条（默认 100）到现有缓存，保证后续单视频刷新能命中 |

**规则**

- **前置门禁**：IndexStep 失败或跳过时，TranslateStep / DanmakuStep 全部不执行，并在事件日志写明原因。
- **蓝光**：`is_bluray` 推送的是目录，增量索引不做处理，跳过并记录，等手动刷新补齐。
- **剧集**：单集文件用 `GetSeriesDirRootFPath` 映射到剧集根目录（需要 `tvshow.nfo`），拿不到则跳过；同一轮内按根目录去重，整季只扫一次。
- **去抖**：批量入库会连发多次事件，缓存建立需合并窗口（建议 30s），窗口内多次事件合并为一次。
- **幂等**：主列表按路径查重，重复事件不会重复追加；字幕缓存按视频 / 剧集重建。
- **可见性**：只写日志，不落任务表；索引项数、跳过项和每条跳过原因都进日志，供后续日志中心读取。

**增量 vs 全量（已定：增量）**

- 入库索引走增量：主列表"读-改-写"追加（`AppendMovieToMainList` / `AppendSeriesToMainList`），字幕缓存按单视频 / 单剧集重建，item id 缓存合并最近 N 条。全库重扫只在手动刷新媒体库时执行。
- 增量的已知代价：**删除或移动的文件不会被发现**，主列表可能残留失效条目；兜底是手动刷新媒体库（现有入口）。

---

## 4. 自动翻译的 ShouldRun 规则

按顺序判断，任意命中即跳过：

| # | 条件 | 数据来源 |
|---|---|---|
| 1 | 已有外挂中文字幕 | 匹配到的字幕文件名/语言（chs/chi/zh/简/繁） |
| 2 | 已有内封中文字幕轨 | `ProbeEmbeddedTextSubs` 的 language，缺失时看 title |
| 3 | 已有未失败的翻译任务/记录 | `TaskRecord`（Kind=translate，status != failed/cancelled） |
| 4 | 源不可译：无文本轨 / 只有位图轨 / 源本身是中文 | `ProbeEmbeddedTextSubs` 的 codec 与 language |
| 5 | 蓝光原盘：ISO/BDMV | 现有探测规则 |

选轨规则（通过 ShouldRun 后）：

- 在非中文文本轨中选源，英文优先；无英文则取第一条非中文文本轨。
- 同一视频存在多条候选轨时，按默认轨 > 强制轨 > 首条的顺序，固定规则避免同批结果不一致。

策略口径：**有中文就跳过，不做质量判断**。"覆盖机翻渣字幕"作为未来的可选开关，不进入第一版。

---

## 5. 弹幕 Step

### 5.1 来源与匹配

- 首选 dandanplay 官方开放 API（需 appId/appSecret），B 站作为备选来源；具体取舍见待定事项。
- 匹配以文件名 + 季集为主，**视频时长校验作为硬门槛**（抽样多段，容差见待定事项），不通过直接放弃，防止错配。
- 下载结果先归一化为 B 站 XML 结构，再转 ASS（沿用 `danmaku-research.md` 的结论）。

### 5.2 落盘与识别

- 位置：视频同目录。
- 命名：`<视频名无后缀>.chs[<ProviderId>_danmu].ass`，必须满足 `IsDanmakuSub`（文件名含 `danmu`）。
- 不允许复用普通字幕命名，避免被当成外挂字幕参与编码/校时/翻译链。
- 落盘后调用 `RefreshOneVideoSubs` 与媒体服务器单视频刷新。

### 5.3 执行约束

- 每来源串行 worker + 限速 + 指数退避重试；失败写回 `TaskRecord`（Kind=`danmaku`）。
- 一次入库事件对应多个文件时，每个文件一条 `TaskRecord`、一个 job。
- 已有弹幕文件（含历史 `[xxx_danmu]` 文件）时跳过。

---

## 6. 任务与可见性

- 新增 `TaskKindDanmaku = "danmaku"`；translate / timeline_fix 现有 Kind 不变。缓存索引属于自动化中间环节，不落任务表，只写日志。
- 任务页按 Kind 显示：翻译（对照/重新生成）、校时、弹幕（仅状态/失败原因）。
- 取消：调用取消后，worker 在安全点退出，记录置 `cancelled`。
- 删除：同现有语义；弹幕删除仅删记录，弹幕文件保留（与翻译记录一致）。
- 重启恢复：沿用现有"重启中断未完成任务"的规则；事件本身不恢复，如需补跑依赖手动触发或后续补扫机制（待定）。

---

## 7. 配置开关

| Step | 开关 | 默认 | 备注 |
|---|---|---|---|
| TranslateStep | 入库自动翻译 | 关 | 依赖 AI 能力已启用、接口/模型已配置 |
| TimelineFixStep | 自动校时（现有 `FixTimeLine`） | 现状 | 同时作用于上传链 |
| EncodeStep | 自动编码（现有 `AutoChangeSubEncode`） | 现状 | 内联 |
| ChsChtStep | 简繁转换（现有 `ChsChtChanger`） | 现状 | 依赖 UTF-8 |
| DanmakuStep | 入库自动弹幕 | 关 | 需配置来源与凭据 |

配置中心按"字幕处理 / AI 能力 / 弹幕"分组展示，不新增顶级入口。

---

## 8. 待定事项（需要产品拍板）

1. 弹幕来源：dandanplay（稳定、需申请凭据）还是 B 站（免配置、不稳定）；是否两者都支持、优先级如何。
2. 弹幕错配阈值：时长容差、抽样段数与最小匹配率。
3. 自动翻译是否需要"覆盖已有中文（机翻）"开关。
4. 事件是否补扫：服务停机期间错过的入库事件，要不要提供"扫描新文件并补触发"的入口。
5. 插件边界：确认长期只做进程内接口；若未来允许第三方插件，再设计 HTTP/IPC 契约（当前不做）。
6. 编码/简繁是否也需要任务页可见性；当前保持内联、失败随上传反馈。
7. ~~缓存建立用全库重扫还是增量写入~~（已定：增量；删除/移动的文件靠手动刷新兜底）。
8. 去抖窗口时长（建议 30s），以及是否需要"立即执行"的手动入口。

---

## 9. 实施顺序（建议）

| 里程碑 | 内容 | 依赖 |
|---|---|---|
| M1 | 事件总线 + Step 接口 + IndexStep（增量 + 去抖）+ TranslateStep（含 ShouldRun 判断） | 已完成；缓存建立是前置门禁 |
| M2 | DanmakuStep：下载/匹配/命名/任务可见 | 依赖待定事项 1、2 |
| M3 | ~~上传链 step 化~~（暂不实施） | 上传链当前无功能缺口，改造只换代码形态、有回归风险 |
| M4 | 配置面板聚合 + 任务页 Kind 展示完善 | 依赖 M1-M2 |

M1 与 M2 可并行设计，但 M2 的匹配规则建议先用小样本验证再落地。每一步都以"现有功能不回归"为前提。

M3 暂不实施：自动翻译的触发点是入库事件（判断没有中文字幕才翻译），外挂字幕是用户主动上传的，不需要自动翻译；step 化只统一代码形态、不新增功能。等上传链确实要加新能力（如上传后自动匹配弹幕、批量上传失败汇总）时，再按 Step 形态改造。