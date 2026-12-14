# 弹幕滚动预览方案

> 状态：方案待评审
> 日期：2026-12-14
> 范围：预览播放器支持弹幕 ASS 的滚动/定位渲染（当前仅静态文本预览）
> 相关：[danmaku-research.md](danmaku-research.md)、[danmaku-search-design.md](danmaku-search-design.md)

## 0. 结论先行

1. 现状不滚动是**自绘 overlay 的适配缺口**，不是 movi-player 限制：预览用 `parseSubtitle→parseAss` 把 `{...}` 覆盖标签（含 `\move/\pos`）全部 stripping，只留纯文本+时间，渲染成静态居中多行。
2. 推荐**自绘轻量渲染层**（解析 `\move/\pos` + rAF 插值），不引 libass-wasm：我们自己的弹幕 ASS 标签子集极简（仅 `\move`/`\pos` + 单一 Danmaku 样式），自绘即可精确还原，零新依赖。
3. 仅对弹幕文件（`isDanmakuSub`）启用新渲染层；对白字幕维持现有文本 overlay 不变。

## 1. 选型对比

| 方案 | 保真度 | 成本 | 结论 |
| --- | --- | --- | --- |
| A. libass-wasm / SubtitlesOctopus | 完整 ASS（任意标签/样式/碰撞） | wasm ~1-2MB、canvas 与播放器时间同步复杂、加载重 | 过杀：预览对象是我们自产的简单 ASS |
| B. 自绘解析 `\move/\pos` + rAF | 精确还原我们生成的 ASS（滚动/顶/底、颜色、透明度、字号） | ~200-300 行、零新依赖 | **推荐** |
| C. 现成弹幕库（CommentCoreLibrary 等） | 需转成库自有格式 | 额外依赖+格式转换 | 过杀 |

B 的边界：只处理我们 ASS 的标签子集（`\move`、`\pos`、单一样式）。外部复杂 ASS 不全支持——可接受，预览目标是自家弹幕。

## 2. 渲染层设计（方案 B）

### 2.1 解析（保留标签）

新增 `parseDanmakuAss(text)`（`utils/subtitle.js` 或新 `utils/danmaku.js`）：
- 读 `[V4+ Styles]` 的 `Danmaku` 行：fontname、fontsize、PrimaryColour（`&HAAFFFFFF` → alpha/颜色）。
- 读 `[Events]` Dialogue：start/end（h:mm:ss.cc → 秒）、text；提取 `{\\move(x1,y1,x2,y2)}` 或 `{\\pos(x,y)}`；其余 `{...}` 丢弃。
- 产出事件数组：`{start,end,kind:'scroll'|'top'|'bottom',x1,y1,x2,y2,text,color,alpha,fontSize}`。
- 复用现有 `subTimeToSeconds`。

### 2.2 渲染组件 `DanmakuOverlay.vue`

- props：`events`、`playResX/playResY`（默认 1920/1080）、`getTime()`（返回当前播放秒）。
- 绝对定位铺满播放舞台；`pointer-events:none`。
- rAF 循环：`t=getTime()`；筛 `start<=t<end` 的事件；
  - scroll：`progress=(t-start)/(end-start)`，`x=lerp(x1,x2,progress)`，`y=y1`；
  - top/bottom：`x,y` 取 `\pos` 静态。
- 坐标/字号按舞台实际尺寸缩放：`scale=stageWidth/playResX`（ResizeObserver 监听舞台，含全屏切换）。
- 每条一个 `<span>`：`transform:translate(x*scale,y*scale)`、`font-size=fontSize*scale`、`color` 带 alpha、`white-space:nowrap`。
- 暂停：t 冻结 → 位置静止（正确）；seek：t 跳变 → 下一帧重算（正确）。
- 并发上限：ASS 已做碰撞限行，活跃条数有界（数十），DOM span 足够；超阈值（如 >200）截断保护。
- 卸载/切字幕：取消 rAF、清空 span。

### 2.3 与预览集成（BtnDialogPreviewVideo.vue）

- 选中字幕若 `isDanmakuSub(name)`：fetch 文本 → `parseDanmakuAss` → 渲染 `<DanmakuOverlay>`，**替代**文本 overlay；否则走现有 `activeTexts` 文本 overlay。
- 时间源：rAF 内读 `moviEl.currentTime`（现有 `@timeupdate` 仅 ~4Hz，不够平滑；rAF 每帧读 currentTime 才顺滑）。seeked 已有监听，无需额外处理。
- 字号控件（subFontSize）对弹幕不生效（弹幕用 ASS 自带字号×缩放）；切到弹幕时隐藏字号步进或置灰。
- 关闭/切换：清 events + 停 rAF。

## 3. 非目标

- 不支持任意复杂 ASS（只自家标签子集）。
- 不做弹幕发送/互动，仅预览。
- 不改对白字幕预览链路。

## 4. 风险与对策

| 风险 | 对策 |
| --- | --- |
| rAF + 大量 span 性能 | 活跃有界（碰撞已限）+ >200 截断；transform 走 GPU |
| 全屏/resize 坐标错位 | ResizeObserver 重算 scale |
| timeupdate 与 rAF 不同步 | 统一 rAF 读 currentTime，弃用 timeupdate 驱动弹幕 |
| 半透明/颜色解析错 | 单测覆盖 `&HAAFFFFFF` → rgba |

## 5. 里程碑

| 里程碑 | 内容 |
| --- | --- |
| M1 | parseDanmakuAss + DanmakuOverlay + 预览分流集成；滚动/顶/底、颜色/透明度/字号缩放正确 |
| M2 | 全屏/resize/seek/暂停打磨、移动端、并发截断、单测 |

验收：打开一个已下载弹幕的视频预览，选中弹幕轨，弹幕按 ASS 的 `\move` 从右向左滚动、分行不重叠，顶/底静止居中；暂停静止、seek 跳转正确。