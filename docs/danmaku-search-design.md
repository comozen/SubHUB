# 弹幕搜索设计（搜索面板内抓取 → 匹配 → 改名落盘）

> 状态：设计已定稿，M1 未实施
> 日期：2026-12-14
> 范围：在现有「搜索」功能里新增弹幕搜索能力；后台按站点开关；移植 danmuplus 的匹配打分；下载后改名落盘为 ASS
> 相关文档：[弹幕机制调研](danmaku-research.md)、[入库自动化流水线设计](automation-pipeline-design.md)

下文 `file:line` 相对本仓库根目录；插件侧引用相对 `mouxiaohao/emby-plugin-danmuplus` 仓库根目录。

---

## 0. 结论先行

1. 搜索后端已经算好「剧名 × 季/集」关键词（`internal/backend/controllers/v1/preview.go:55-103`），这正是插件匹配策略需要的输入，弹幕搜索可以直接接在同一入口上。
2. 核心能力做成独立包 `pkg/danmaku`（源接口 + 匹配 + 抓取 + 转换 + 落盘），搜索面板只是它的一个调用方；将来入库自动弹幕（`automation-pipeline-design.md` 的 M2 `DanmakuStep`）复用同一套，不写第二遍。
3. **MVP 只做腾讯一个源**（接口最干净：POST JSON + 分段表，只需 Referer/Origin 与固定 cookie，无签名）。其余 4 站开关保留但置灰标「未支持」。
4. 落盘沿用插件命名 `<视频名无后缀>.chs[<ProviderId>_danmu].ass`，零改动兼容现有 `IsDanmakuSub`（`pkg/sub_helper/sub_helper.go:58`）与前端弹幕分组（`frontend/src/utils/subtitle.js:65-77`），并与 Emby 侧 danmuplus 共存互认。
5. **只落 ASS，不落 sidecar XML**；已有弹幕文件时提示确认后覆盖，不做 7 天跳过。
6. 弹幕搜索是本项目**第一处对外抓取**（媒体服务器 / TMDB / IMDB / AI 之外），因此必须同步修正 README 的「不抓取」定位声明。

---

## 1. 目标 / 非目标

### 目标

- 用户在搜索面板里对一个视频文件发起弹幕搜索，后端按已开启站点抓取候选，列出候选供用户确认，下载后改名为弹幕 ASS 落到视频同目录。
- 站点级开关独立，配置形态与现有「字幕搜索站点」一致（同一面板下的子分组）。
- 匹配打分与 danmuplus 同口径，避免"同名不同番"错配。
- 落盘后刷新字幕缓存与媒体服务器，弹幕文件不参与字幕链（编码 / 简繁 / 校时 / 翻译）。

### 非目标

- 不做整季批量下载（M2）。
- 不做自动选中下载：MVP 一律用户确认；是否对 ≥0.90 候选开放自动下载，看 MVP 抓取实测再定。
- 不做弹幕定时更新；未来若做，必须是显式开关 + 显式动作，不引入用户不可见的后台轮询。
- 不做复合季 / 逻辑季延续 / 余集递归（插件 2.0.7 的重头戏，依赖 Emby 库内物理季结构，本功能没有该上下文）。
- 不做 TMDB 别名链（M3）。
- 不做弹幕播放器渲染（沿用现有文本预览）。
- 不纳入弹弹play（聚合源 + 需用户自备凭据）。

---

## 2. 现状约束（决定设计的 5 条）

1. **搜索后端零网络请求**：`PreviewSearchOtherWeb` 只回传 URL 模板与关键词（`internal/backend/controllers/v1/preview.go:45-53`），前端拼外链（`frontend/src/pages/library/SearchPanelManual.vue:59-64`）。
2. **配置是单 JSON + `schema_version` 迁移**（`pkg/settings/settings.go:17`、`:144`、`:159`），`PUT /v1/settings` 为整体覆盖。新增弹幕块只要字段带零值默认，**不需要 bump `currentSettingsSchemaVersion`**。
3. **字幕落盘无原子写**（`pkg/util.go:429` 直接 `os.Create`），且 `pkg/save_sub_helper/save_sub_helper.go:57-80` 会做编码转换与简繁互转 —— 弹幕必须**独立写盘**，不能复用该管线。
4. **任务 Kind 无白名单**（`internal/models/task_record.go:45-48`），但前端任务页 `kindLabel` 是二选一（非 `timeline_fix` 一律显示「翻译」，`frontend/src/pages/tasks/index.vue:166-168`）。新增 `danmaku` 必须同时改前端。
5. **全局 HTTP 封装不合用**：`pkg/util.go:37-79` 的 `NewHttpClient` UA 固定 `ChineseSubFinder`、无 cookie jar、无限速。腾讯需要 Referer/Origin 与固定 cookie → **另起 danmaku 专用 client**，不改全局（避免影响媒体服务器与 AI 调用）。

---

## 3. 架构

```
搜索面板（新增「弹幕」段，与现有「字幕外链」并列）
  └─ POST /v1/danmaku/search {video_f_path, is_movie}
       └─ pkg/danmaku
            ├─ keyword   复用 GetMixMediaInfo + PTN（剧名 / 季 / 集 / 年）
            ├─ source    Source 接口 + 各站实现
            ├─ matcher   移植插件打分
            ├─ convert   各源弹幕 → 归一化结构 → ASS
            └─ writer    原子写 + 命名 + 刷新缓存 / 媒体服务器
```

Source 接口（对应插件 `Scraper/AbstractScraper.cs`）：

| 方法 | 说明 |
| --- | --- |
| `Name() / ProviderID() / Enabled()` | 站点标识与开关；`ProviderID` 直接进入落盘文件名 |
| `Search(ctx, keyword) ([]Candidate, error)` | 关键词 → 候选列表（标题 / 年份 / 集数 / 源 ID） |
| `Episodes(ctx, candidateID) ([]Episode, error)` | 候选 → 该站剧集列表（用于按集号定位） |
| `Danmaku(ctx, episodeID) (*Danmaku, error)` | 单集弹幕；记录分段总数 / 失败数 |

并发与容错照搬插件语义（`Core/BoundedSearchPolicy.cs`）：全局最多 3 站并发、每站串行；单站失败只记诊断，不丢弃其他站候选。MVP 只有一个源，实际是串行。

---

## 4. MVP 源：腾讯（`TencentID`）

插件实现见 `Scraper/Tencent/TencentApi.cs`。要点：

### 4.1 搜索

- `POST https://pbaccess.video.qq.com/trpc.videosearch.mobile_search.MultiTerminalSearch/MbSearch?vplatform=2`，body `{"query": keyword}`（`TencentApi.cs:70`）。
- 默认头：`Referer` / `Origin` = `https://v.qq.com/`；固定 cookie `pgv_pvid=40b67e3b06027f3d; video_platform=2; vversion_name=8.2.95; video_bucketid=4; video_omgid=0a1ff6bc9407c0b1cff86ee5d359614d`（`:28-37`）。
- 结果取 `data.normal_list` + `data.area_box_list` 的 `item_list`；过滤规则（`:103-114`）：必须有 `qq` 播放站、排除 `video_doc`（短视频/上传视频）、`year` 必须有值、标题与关键词相似度必须 > 0。候选 ID 取 `item.doc.id`。
- 搜索结果缓存 5 分钟；请求前限速 1 秒（`:342-345`）。

### 4.2 剧集列表

- `POST https://pbaccess.video.qq.com/trpc.universal_backend_service.page_server_rpc.PageServer/GetPageData?video_appid=3000010&vplatform=2`，body `{page_params:{cid, page_size:"100", page_context}}`（`:144`）。
- 分页手动拼 `episode_begin / episode_end / episode_step`；过滤预告（`is_trailer == "1"`）与标题含「直拍」「彩蛋」「直播回顾」的条目（`:174`）；防死循环：本次最后一集 `vid` 与上次相同则停止（`:178`）；最终按 `vid` 去重（`:215`）。
- 缓存 30 分钟；分页间隔 300ms。

### 4.3 弹幕

- `GET https://dm.video.qq.com/barrage/base/{vid}` 取分段表（`segment_index` / `segment_start` / `segment_span`）（`:243`）。
- 按 `start` 起、步长 `span` 遍历分段，逐段 `GET https://dm.video.qq.com/barrage/segment/{vid}/{segment_name}`（`:256`）。
- 每段超时 15 秒、最多 4 次尝试（1 次 + 3 次重试）、指数退避 `500 * (1 << attempt)`，**重试时带 `Connection: close`**（腾讯 CDN 会关长连接，`:269-272`）；段间 150ms。
- 记录 `SegmentTotal` / `SegmentFailed` / 失败分段名，用于结果提示；部分分段失败仍落盘并标 partial，全部分段失败才报错（对齐插件 `LibraryManagerEventsHelper.cs:1742-1750`）。

### 4.4 实测结论（2026-12-14 spike）

对四个接口各打了真实请求（关键词「斗罗大陆」，候选 `cid=mzc002001m983fp`，`vid=e4100bkykld`）：**接口全部可用，字段结构与插件 2.0.7r3 一致，无 breaking change**。以下是与插件假设不同、实现时必须注意的点：

| # | 结论 | 影响 |
| --- | --- | --- |
| 1 | 剧集条目在 `data.areaBoxList[].itemList`；`normalList` 的 32 条全是短视频/图文（`videoDoc` 有、`year=0`、`playSites` 空）。62 条里只有 20 条通过插件过滤条件 | 过滤条件必须照搬插件，否则候选全是垃圾 |
| 2 | `normalList` 的 `title` 带 `<em>` 高亮标签（areaBoxList 的剧集条目不带） | 打分前必须剥 HTML 标签，否则相似度被标签拉低 |
| 3 | **分页必须用插件的手动拼法**：`next_page_context` 原样回传无效（实测仍返回第一页），`has_next_page` 不可靠（19 集时也报 `false`）；手动拼 `episode_begin=6&episode_end=10&episode_step=5` 正确返回第 6-10 集 | 判断「还有下一页」只能用「本页条数 == page_size」 |
| 4 | `segment_index` 的 JSON key 是数字字符串（`"0"` / `"30000"`） | Go 侧 map key 必须用 `string`，不能照搬 C# 的 `Dictionary<long, …>` |
| 5 | `segment_name` 含斜杠（`t/v1/0/30000`） | 按路径拼接，不要对斜杠做 URL 编码 |
| 6 | `time_offset` 是毫秒字符串（`"0"` / `"3000"`），`create_time` 是 Unix 秒，`content_style` 是 JSON 字符串（含 `color` / `position` / `gradient_colors`） | 解析时按字符串处理再转数值 |
| 7 | **抽稀视热度而定**：「斗罗大陆」抽样 7 段均 <100 条，但「此刻的生活」每段远超 100（全量 56217 条/6.3MB）。已加每段 100 条均匀抽样上限，与插件 `ExtractToNumber(100)` 一致，实测降至 9500 条/1.08MB | 上限必须保留，否则热门剧 ASS 过大 |
| 8 | **性能是真正的瓶颈**：一集 193 个分段（`segment_span=30000`），单段 9-38KB（合计约 3.3MB JSON），单段 0.07-0.25s；按插件段间 150ms 串行约 60-70 秒/集；估算约 5400 条/集 → ASS 约 5400 行 | 需要定分段并发策略；前端文本预览压力确认存在（见 §13） |
| 9 | 搜索响应 845KB（`pagesize=20` 实际返回 62 条） | 注意内存与带宽，不必缓存整个响应体 |

未验证：超过 100 集的长剧翻页（本次候选仅 19 集，用 `page_size=5` 强制翻页验证了手动拼法有效）。

---

## 5. 匹配策略移植范围

**做**（插件 `Scraper/DanmuMatchScorer.cs`，数值见 `danmaku-research.md` §5）：

- 剧集：`score = 父剧名相似度 × 0.60 + 季名相似度 × 0.20 + 年份 × 0.20`（集数不参与打分）
- 电影：`score = 标题相似度 × 0.82 + 年份 × 0.18`
- 相似度：宽松规范化后的 Levenshtein 归一化相似度
- 阈值：自动绑定 `>= 0.90`；季候选标题资格下限 `0.58`（MVP 只用 0.58 做候选资格、0.90 做标注，不自动下载）
- 季号解析：`第N季` / `Season N` / `S01` / `Part N`
- 独特季名搜不到时，用标准 `Season N` 再搜一轮
- 集定位：搜索入口是**单个视频文件**，集号已知 → 按集号精确匹配，失败按标题数字兜底；仍不匹配则明确报「该站无对应集」

**不做**：复合季 / 逻辑季延续 / 余集递归、TMDB 别名链、时长校验。

---

## 6. 落盘与命名

- 目录：视频文件所在目录（与 `pkg/save_sub_helper/save_sub_helper.go:31` 一致）
- 命名：`<视频名无后缀>.chs[<ProviderId>_danmu].ass`（插件 `LibraryManagerEventsHelper.cs:1964`）
- **只落 ASS**，不落 `<视频名>_<ProviderId>.xml`；代价是转换出错或想换参数重转时只能重新抓
- 独立写盘：临时文件 → 校验长度 → `os.Rename`（弹幕文件大且会覆盖，必须原子；字幕链现无原子写）
- **临时文件必须 `finally` 清理**：SMB 实测 rename 失败时临时文件会残留在视频目录（见 §6.2），插件 `WriteDanmuAtomicallyAsync` 同样在 finally 删除
- **不走** `save_sub_helper`：不编码、不简繁、不校时、不翻译
- 已有弹幕文件（含历史 `[xxx_danmu]` 文件）时，前端提示确认后覆盖；不做插件的 7 天跳过与七日重放
- 落盘后：`VideoListHelper.RefreshOneVideoSubs` + 媒体服务器单视频刷新（`pkg/logic/media_server_helper/media_server_helper.go:36`）

### 6.1 ASS 转换

Go 生态无现成库，需移植插件 `Core/Danmaku2Ass/`（约 10 个 C# 文件，算法公开）：

- mode 映射：1/2/3/6 → 滚动，4 → 底部，5 → 顶部，7-15（高级 / 代码 / BAS）→ 丢弃
- `Producer` 按 top / bottom / scroll filter 过滤；`Creater` 用防重叠布局计算滚动时长
- 固定三种样式 `Default` / `Alternate` / `Danmaku`；默认 1920×1080、黑体、字号 60、不透明度 1.0
- 统一清洗 XML 1.0 非法字符（插件 `Core/Extensions/Xml10Sanitizer.cs`）

### 6.2 落盘原子性实测（2026-12-14，SMB）

在真实媒体挂载（`//Como@10.0.0.15/media` → `/Volumes/media`，macOS smbfs，配置里的 `movie_paths` / `series_paths` 就在该挂载上）跑了一遍「临时文件 → `os.Rename`」：

| 场景 | 结果 |
| --- | --- |
| rename 到不存在的目标 | 成功，31ms，无临时文件残留 |
| rename 覆盖已存在目标 | 成功，32ms，内容正确，无残留 |
| 5MB 文件覆盖（模拟数千行 ASS） | 写 126-140ms、rename 30ms，内容正确 |
| 目标被只读句柄持有时覆盖 | 成功（smbfs 不阻塞） |
| 跨子目录 rename | 成功 |
| 失败注入（rename 到不存在的目录） | 正确报错，**原目标内容完好**；但临时文件残留 → 必须 finally 清理 |

结论：`os.Rename` 覆盖在 SMB 上语义正确，失败不会破坏已有文件，可直接用于弹幕覆盖更新。客户端无法证明服务端 rename 的严格原子性（断电 / 网络中断场景测不出来），MVP 不额外加 `fsync`。

另注：SMB 挂载上写入的文件权限是 `-rwx------`（0700），**不受 Go 传入的 0644 影响**；现有字幕文件同样是 0700，属既有行为，弹幕写入不引入新风险。

---

## 7. 配置

新增独立块 `danmaku_settings`（不塞进 `advanced_settings`：字段多且未来可能含凭据）：

```
enabled          bool      总开关
sources          []        站点开关 + 顺序；5 站：哔哩哔哩 / 优酷 / 爱奇艺 / 腾讯 / 芒果TV
ass.font         string    字体
ass.font_size    int       字号
ass.line_count   int       行数
ass.speed        int       滚动速度
ass.text_opacity float     透明度
min_score        float     默认 0.90，MVP 仅用于候选标注
```

- **不预留弹弹play 凭据字段**（该源不纳入，不留死配置）。
- 不 bump `currentSettingsSchemaVersion`：新增字段零值即可用。
- 位置：**配置中心 → 连接与集成 → 字幕搜索站点**，作为其子分组（现有面板 `frontend/src/pages/settings/SettingsPanelSubtitleSite.vue`，注册在 `frontend/src/pages/settings/index.vue:122-126`）。
- 触达文件：`pkg/settings/*`（新块 + `ensureDefaults`）、`internal/backend/controllers/v1/settings.go`、`frontend/src/pages/settings/index.vue` + 面板 + `use-settings.js` + `constants/SettingConstants.js`。

---

## 8. 前端

- **搜索面板**（`frontend/src/pages/library/SearchPanelManual.vue`）：现状是「站点 × 关键词外链」，弹幕是「源 → 候选 → 下载」，形态不同 → 同面板内并列两段，「字幕外链」保持不动。弹幕段流程：搜索 → 候选列表（标题 / 年份 / 集数 / 打分 / 来源，标注是否 ≥0.90）→ 用户选定 → 下载 → 结果（文件名 + 弹幕条数 + 分段失败数）；已有弹幕时覆盖确认。移动端沿用现有 ≤599px 适配。
- **配置面板**：字幕搜索站点下新增弹幕站点子分组；未实现站点置灰标「未支持」。
- **任务页**：`kindLabel` 增加 `danmaku` 分支，否则会显示成「翻译」。

---

## 9. 任务与可见性

- 落 `TaskRecord`，`Kind = "danmaku"`；一个视频一条记录（不做插件的逐集多条 + 七日重放）。
- 状态机复用 pending / running / done / failed / cancelled；重启把未完成任务置 failed 的现有规则（`internal/dao/init.go:86-91`）沿用。
- 取消 / 删除语义同现有；删除仅删记录，不删已落盘的弹幕文件。

---

## 10. 同期修复项（与本功能强相关）

1. **README 定位口径（2026-12-14 复核：`:5` 不用改）**：`README.md:5` 是「本项目不抓取、不下载任何第三方**字幕**站点的内容。字幕只有两个来源：你自己上传的外挂字幕，以及视频文件自带的内封字幕轨」。弹幕抓取上线后这句依然成立（弹幕平台不是字幕站点，弹幕也不算字幕），因此措辞不动；要补的是 M1 落地时在「字幕搜索」小节（`README.md:57-60`）加一条弹幕搜索说明，交代弹幕来源与站点开关。
2. **剧集侧批量改名未排除弹幕（窄缺口）**：
   - 「已有中文字幕」判定在剧集侧**已不存在**：`readSeriesInfo` / `whichSeasonEpsNeedDownloadSub` 全仓零命中（随 nocrawl 删除下载链路一并删除），`pkg/logic/series_helper/seriesHelper.go` 只剩 `GetSeriesListFromDirs`（:13）与 `GetSeriesList`（:44）。因此不存在「弹幕抑制剧集字幕补全」的风险，`danmaku-research.md:128` 的描述已过期。
   - 现存「已有中文字幕」判定只有两处，**均已排除弹幕**：`MovieHasChineseSub`（`pkg/logic/movie_helper/moviehelper.go:17`，排除在 `:36`；引用方 `pkg/sub_formatter/sub_format_changer.go:118`、`pkg/hot_fix/hot_fix_001.go:104`）与 `hasChineseExternalSub`（`internal/backend/controllers/v1/step_translate.go:99`，排除在 `:107`；引用方 `translateStep.ShouldRun` `:55`）。
   - 真正未排除弹幕的是**两处批量改名**：① 启动时的命名格式转换 `internal/backend/backend.go:171` → `autoDetectMSeriesThenChangeTo`（`pkg/sub_formatter/sub_format_changer.go:131`）→ `SearchMatchedSubFileByDir`（不排除弹幕）→ `autoDetectAndChange`（`:167`）；② 旧版命名前缀修复 `pkg/hot_fix/hot_fix_001.go:151`（`fixSeries`）。常规弹幕名 `<视频名>.chs[<ProviderId>_danmu].ass` 不会被任何 formatter 命中（Emby 要 `.chinese(`；`same_as_video_name` 要求文件名只有 1 个点；normal 的 `(?mi)\.(\b<语言码>\b)(\.\S+)` 在 `.chs[` 处失败，剩余 `.ass` 中 `ass` 不是语言码），`IsOldVersionSubPrefixName` 的站点白名单也不含 `TencentID` 之类。
   - **例外（视频名自带语言段时）**：如视频 `Show.S01E01.zh.mp4` → 弹幕 `Show.S01E01.zh.chs[TencentID_danmu].ass`，normal 会把 `.zh.chs[...].ass` 整段当扩展名并改名。`danmu` 字样仍在（它落在扩展名段被保留），但**文件名前缀不再等于视频名**（`Show.S01E01.zh` → `Show.S01E01.chinese(简)`），`SearchMatchedSubFileByOneVideo` 的前缀匹配（`pkg/sub_helper/sub_helper.go:98`）随之失效 → 弹幕不再出现在该视频的字幕 / 弹幕列表里。
   - **已修（2026-12-14）**：`autoDetectAndChange` 入口与 `fixSeries` 循环各按 `IsDanmakuSub` 跳过弹幕；回归测试 `pkg/sub_formatter/sub_format_changer_danmaku_test.go`（临时撤掉 guard 会失败，已验证）。弹幕命名固定为 `<视频名无后缀>.chs[<ProviderId>_danmu].ass`，前缀恒等于视频名，不参与任何命名格式转换。
3. **校时间轴不参与弹幕（已修，2026-12-14）**：弹幕会进入校时列表，对弹幕做时间轴校准会改写内容并破坏 `\move` 定位。
   - 前端入口取消：字幕列表抽屉的校时按钮按分组隐藏（`frontend/src/pages/library/PanelSubtitleList.vue`，`v-if="group.key !== 'danmaku'"`，复用 `groupSubtitles` 已有的分组口径，不重复判定文件名）。弹幕行仍保留「打开原文件」「删除」。
   - 后端拒绝：`POST /v1/subtitles/fix_timeline`（`internal/backend/controllers/v1/subtitles.go` `FixSubtitleTimeline`）按 `IsDanmakuSub` 直接报错返回，防止旧列表或直接调接口改写弹幕。
   - 上传后的自动校时（`pkg/manual_upload_sub_2_local/processor.go:205` `enqueueAutoTimelineFix`）输入是刚写入的外挂字幕，不会是弹幕，无需改动。
4. **搜索面板文案与实际位置不符（已修，2026-12-14）**：`frontend/src/pages/library/SearchPanelManual.vue:70` 与 `README.md:59` 都写「配置中心 → 字幕处理 → 字幕搜索站点」，而面板实际注册在**连接与集成**（`frontend/src/pages/settings/index.vue:122-126`）。两处文案均已改为「连接与集成」。

---

## 11. 里程碑

| 里程碑 | 内容 |
| --- | --- |
| **M1** | `pkg/danmaku` 骨架 + 腾讯源 + 打分 + ASS 转换 + 独立原子写 + 搜索面板弹幕段 + 配置块 + 任务 Kind + 任务页 `kindLabel` + §10 四项修复 |
| **M2** | B站（XML 优先，protobuf 分段后置）/ 芒果TV / 优酷 / 爱奇艺；整季批量；覆盖确认策略按实测调整 |
| **M3** | TMDB 别名链；入库自动弹幕 `DanmakuStep` 复用同一套 `pkg/danmaku` |

M1 的匹配规则与抽稀策略先小样本实测再固化。

---

## 12. 已定决策记录

| # | 议题 | 决定 |
| --- | --- | --- |
| 1 | README 口径 | 要改（§10-1） |
| 2 | MVP 源 | 只做腾讯（接口最干净） |
| 3 | 弹弹play | 不纳入；配置不预留凭据字段 |
| 4 | 自动选中 | MVP 一律用户确认；是否对 ≥0.90 开放自动下载看实测 |
| 5 | 已有弹幕 | 提示确认后覆盖；不做 7 天跳过；为未来「更新弹幕」留显式动作，不加隐式定时 |
| 6 | sidecar XML | 不落，只落 ASS |
| 7 | 整季批量 | 一期不做（M2） |
| 8 | 配置位置 | 连接与集成 → 字幕搜索站点的子分组 |
| 9 | 方案载体 | 落成本文档 |
| 10 | 分段并发 | 先照搬插件：分段串行 + 段间 150ms，不引入并发（§13-2） |

---

## 13. 待定 / 实现时实测

1. ~~腾讯分段抽稀~~：已实施——每段最多 100 条均匀抽样（与插件一致）。低密度源不触发上限，热门剧必须靠它控制体积（§4.4-7）。
2. ~~分段并发策略~~：已定——先照搬插件（同一 vid 分段串行、段间 150ms、每段最多 4 次尝试 + 指数退避），不引入并发。代价是约 60-70 秒/集（§4.4-8），因此下载必须异步落 `TaskRecord`、任务页可见。
3. 前端文本预览承受力：约 5400 行 ASS/集，需实测虚拟滚动是否卡顿（`danmaku-research.md` 8.5 已列为风险）。
4. ≥0.90 候选是否开放自动下载：看 MVP 抓取与打分实测。
5. 站点接入顺序（M2）：B站 XML → 芒果TV → 优酷（mtop 双签名最贵）→ 爱奇艺（移动页正则易失效）。
6. 定时更新弹幕：未来能力，必须显式开关 + 显式动作。
7. 弹幕来源展示：是否在字幕列表里由文件名 `[<ProviderId>_danmu]` 反推来源（`danmaku-research.md` §9-4 仍待定）。

---

## 14. 参考

- 插件仓库：<https://github.com/mouxiaohao/emby-plugin-danmuplus>（调研时 2.0.7r3）
- 机制调研与接入面分析：[danmaku-research.md](danmaku-research.md)
- 入库自动化与 `DanmakuStep` 规划：[automation-pipeline-design.md](automation-pipeline-design.md)
