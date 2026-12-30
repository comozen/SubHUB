# SubHUB（原 ChineseSubFinder）

自托管的影视字幕与弹幕管理面板：扫描本地电影 / 剧集目录，管理外挂字幕、视频内封字幕轨与弹幕，用 AI 把内封字幕翻译成中文（支持双语 ASS 与双语对照），校准时间轴、在线预览，并把结果推送到 Emby / Jellyfin。

**不抓取、不下载任何字幕站的字幕。** 字幕只有两个来源：你自己上传的外挂字幕，以及视频文件自带的内封字幕轨。唯一会联网获取的是弹幕——按需从视频站搜索，由你确认后下载为 ASS。

## 产品定位

不是又一个「搜字幕」工具，而是本地媒体库里**已有字幕的管理与加工中心**：

- **给谁用**：用 MoviePilot / Emby / Jellyfin 管理媒体库的人，想统一解决字幕命名杂乱、时间轴错位、内封字幕轨没有中文的问题。
- **做什么**：外挂字幕整理与整季上传、内封字幕轨探测与 AI 翻译、双语 ASS 生成、双语对照质检、弹幕搜索下载、时间轴校准、在线预览、推送媒体服务器。
- **怎么用**：单容器自托管，数据与配置都在本地；新片入库由目录监控或入库事件自动接管，结果写回视频目录并刷新 Emby / Jellyfin。

## 核心优势

- **内封字幕也能变成中文**：ffprobe 只读文件头识别文本型字幕轨（`subrip` / `ass` / `mov_text` 等），轨标题解析出语言、格式与 SDH / Forced / Stripped 变体，按「English · subrip · 英语」展示；位图轨（PGS / VobSub）只读展示、不参与翻译。文本轨可逐条预览、导出 SRT、AI 翻译，写回同目录 `.zh.srt` 或双语 `.zh.ass`。
- **翻译质量可看可改**：内置 OpenAI / DeepSeek / Claude / 通义千问 / Ollama 与自定义接口；直译分批（默认 500 条/批）、缺失重试、截断恢复、术语预分析、占位符保护。任务页提供「双语对照」逐句核对时间码与译文，可一键重新生成 ASS。
- **弹幕按需下载，不靠猜**：同一搜索面板给出字幕站外链与弹幕候选（腾讯 / 哔哩哔哩 / 优酷 / 爱奇艺 / 芒果TV，按站点开关），带匹配打分、剧集多选批量下载；落盘为 ASS 并兼容 danmuplus 命名，条目过少不写空文件。
- **自动化接得住新片**：目录监控（fsnotify）新增 / 删除视频自动同步，网络挂载自动降级为手动更新；兼容 MoviePilot 默认命名模板与 `add-event` 入库事件，可自动翻译新入库视频的内封字幕；Emby / Jellyfin 支持全库推送，上传、删除、翻译后按物理路径刷新对应视频。
- **字幕工具链齐全**：单集 / 整季上传、ffsubsync 时间轴校准（自动备份 `.csf-bk`、可中止）、在线预览字幕、统一任务页管理翻译 / 校时 / 弹幕任务（进度、终止、删除、异常状态）；常规 / Emby / 与视频同名三种命名格式，常规命名按字幕内容给出 `.zh` / `.en` / `.zh-en` 等语言后缀。
- **轻量自托管**：单个 Go 服务内嵌前端与 SQLite，镜像自带 ffmpeg / ffprobe / ffsubsync，不含 Chromium 与 OCR；配置本地保存，界面适配桌面与手机浏览器。

## 界面预览

|  |  |
| --- | --- |
| **影视列表**<br>卡片标出外挂弹幕 / 外挂中字 / 内封中字 | **任务列表**<br>翻译、校时、弹幕任务统一管理 |
| ![影视列表](./screenshot/screenshot_list.png) | ![任务列表](./screenshot/screenshot_task.png) |
| **字幕列表**<br>内封字幕轨逐条列出，语言 / 格式 / 变体一目了然 | **双语对照**<br>逐句核对时间码与译文，可重新生成 ASS |
| ![字幕列表](./screenshot/screenshot_sub.png) | ![双语对照](./screenshot/screenshot_subreview.png) |
| **字幕与弹幕搜索**<br>字幕站外链与弹幕候选一站直达 | **字幕预览**<br>对已生成的字幕/弹幕播放预览 |
| ![字幕与弹幕搜索](./screenshot/screenshot_danmudown.png) | ![字幕预览](./screenshot/screenshot_preview.png) |

## 与上游的关系

当前仓库建立在 [ChineseSubFinder](https://github.com/ChineseSubFinder/ChineseSubFinder) 与 [narrator-z/ChineseSubFinder-optimization](https://github.com/narrator-z/ChineseSubFinder-optimization) 之上，媒体库扫描、字幕整理、时间轴处理与 WebUI 能力继承自原项目。上游已停止维护，本仓库将定位调整为字幕、弹幕管理与翻译，物理删除了整条字幕爬取链路：

- 第三方字幕源的搜索、抓取、自动下载与回退编排
- 下载队列、通知中心、调试模式与性能监控
- 视频锁定、Emby「跳过已观看」
- 镜像中的 Chromium、ddddocr、tesseract、xvfb、Subflow

旧配置里的未知字段会被直接忽略，可以沿用已有的 `ChineseSubFinderSettings.json`。

## 媒体库目录与命名要求

SubHUB 按「配置的媒体根目录」区分电影与剧集，不看目录层级，所以根目录下可以再分二级分类（国产电影、外语电影、动画电影等）。但每个条目必须有自己的独立目录：

```text
<电影根>/[分类/]标题 (年份)/标题[.part][.resourceType][.videoFormat][.audioCodec]-releaseGroup.ext
<剧集根>/[分类/]标题 (年份)/Season N/标题.SxxExx[.part][.resourceType][.videoFormat]-releaseGroup.ext
```

| 硬性要求 | 不满足的后果 |
| --- | --- |
| 每部电影一个独立目录，视频不能直接平铺在媒体根或分类目录下 | 卡片名、排序时间、海报都取视频所在目录，平铺会让整类电影同名、同图、同排序时间，同目录多个 `.nfo` 还可能取错元数据 |
| 剧集目录里必须有 `tvshow.nfo` | 剧集靠它定位，整部剧不会出现在媒体库，入库事件也会跳过 |
| 单集要有与视频同名的 `.nfo`（内含 season / episode）；没有 nfo 时文件名要带集号（`S01E01`，或 `E` 加两位以上数字，季号取自季目录名 `Season 1` / `S 1` / `第1季`） | 季集号解析不出的分集会被跳过，日志里是 `Skip UnParse Video` |
| 季目录名用自然数写法（`Season 1` / `S 1` / `第1季`） | 解析季号与排序都只认这三种写法，纯数字、中文数字或带后缀的目录名不算季目录 |
| 电影根与剧集根不能互相嵌套，也不能互为前缀（如 `/media/Movie` 与 `/media/Movies`） | 路径归属按前缀匹配且电影根优先，嵌套或前缀重叠会判错类型 |
| 分类目录里不要直接放视频文件，也不要放 `tvshow.nfo` | 前者会被当成一部电影，后者会把整个分类当成一部剧 |

季集号的解析顺序：先读与视频同名的 `.nfo`，nfo 缺失或字段不全时用文件名补齐，季号仍为 0 时取父目录的季目录名（`Season 1`、`S 1`、`第1季` 这类自然数写法）。所以每集都有同名 nfo 时，文件名写 `S01E01` 还是 `E01` 都不影响识别。

外挂字幕的文件名必须以对应视频的文件名（去掉扩展名）开头，后面再接语言等后缀：

```text
标题.S01E01.1080p.WEB-DL.x264-Group.mkv
标题.S01E01.1080p.WEB-DL.x264-Group.zh.srt
```

### MoviePilot 命名模板

本项目是 MoviePilot 的配套服务，按 MoviePilot 默认模板落盘即满足以上全部要求。

电影：

```text
{{title}}{% if year %} ({{year}}){% endif %}/{{title}}{% if part %}.{{part}}{% endif %}{% if resourceType %}.{{resourceType}}{% endif %}{% if videoFormat %}.{{videoFormat}}{% endif %}{% if audioCodec %}.{{audioCodec}}{% endif %}{% if releaseGroup %}-{{releaseGroup}}{% endif %}{{fileExt}}
```

剧集：

```text
{{title}}{% if year %} ({{year}}){% endif %}/Season {{season}}/{{title}}.{{season_episode}}{% if part %}.{{part}}{% endif %}{% if resourceType %}.{{resourceType}}{% endif %}{% if videoFormat %}.{{videoFormat}}{% endif %}{% if releaseGroup %}-{{releaseGroup}}{% endif %}{{fileExt}}
```

带 `{{part}}` 时同一部电影（或同一集）会有多个视频文件，它们各自是一条条目，列表里会出现同名卡片。

## 外部接口与搜索配置

- 字幕搜索站点：在「配置中心 → 连接与集成 → 字幕搜索站点」填写 URL 模板（关键词用 `%s` 占位），只在浏览器里拼外链打开
- 入库事件：`POST /api/v1/add-event`（旧路径 `add-job` 保留兼容）触发，30 秒内合并 → 重建缓存索引 → 按 `auto_translate_on_ingest` 开关自动翻译内封字幕轨（暂无界面开关，需直接改配置）
- `GET /api/v1/job-status` 只回执，没有任务队列；接口用设置里的 API Key 鉴权

## Docker 部署

镜像：

```text
ghcr.io/comozen/subhub:latest
```

```bash
cp .env.example .env
# 编辑 .env：CSF_IMAGE、媒体/配置路径与端口
docker compose -f docker-compose.yaml config
docker compose -f docker-compose.yaml pull
docker compose -f docker-compose.yaml up -d
```

`compose.yaml` 是同一份配置的兼容别名，给自动发现默认文件名的工具使用。

健康检查与访问：

```bash
curl http://127.0.0.1:19035/system-status
```

浏览器打开 `http://<host>:19035`，首次进入会引导创建管理员账号。

> **预览需要 HTTPS 环境**：明文 HTTP + 局域网 IP 访问时，浏览器会禁用多线程 WASM 解码，播放器退回软解，4K 等高码率视频会卡顿。请通过 HTTPS 反向代理访问（`localhost` 访问不受影响）。

### `.env` 关键项

| 变量 | 说明 |
| --- | --- |
| `CSF_IMAGE` | 镜像地址，默认 `ghcr.io/comozen/subhub:latest` |
| `CSF_CONFIG_DIR` | 宿主机配置目录，映射到容器 `/config` |
| `CSF_MEDIA_DIR` | 宿主机影视库根目录，映射到容器 `/media` |
| `CSF_CONTAINER_NAME` / `CSF_HOSTNAME` | 容器名与主机名，默认都是 SubHUB |
| `CSF_WEB_PORT` | WebUI 与 API 端口，默认 `19035` |
| `CSF_STATIC_PORT` | 静态文件服务端口，默认 `19037`，把电影/剧集目录挂成直链供预览使用 |
| `PUID` / `PGID` / `PERMS` / `TZ` / `UMASK` | 容器运行参数；`PERMS=true` 会递归修改 `/media` 属主 |

路径示例：

```dotenv
# Windows / 本地
CSF_CONFIG_DIR=./config
CSF_MEDIA_DIR=./media

# FnOS / Linux
CSF_CONFIG_DIR=./config
CSF_MEDIA_DIR=/vol2/1000/video/link
PUID=999
PGID=901
PERMS=false
```

镜像内已包含 ffmpeg/ffprobe、ffsubsync（`/opt/csf-ocr/bin/ffsubsync`）和前端产物，不需要额外挂浏览器或 OCR 目录。

## 本地开发

后端用 `go:embed` 嵌入前端产物，第一次需要先构建前端：

```bash
cd frontend && npm ci && npm run build
```

前端开发服务器（默认 `127.0.0.1:10001`，`/api` 代理到后端 19035）：

```bash
scripts/dev-frontend.sh
```

后端（配置、数据库、日志落在 `devdata/`，不影响 `~/.config`）：

```bash
scripts/dev-backend.sh              # 默认 19035
scripts/dev-backend.sh --build      # 只编译校验
PORT=19040 scripts/dev-backend.sh   # 换端口
```

校验：

```bash
go build ./...
go vet ./...
go test ./...
cd frontend && npx eslint --ext .js,.vue ./ && npm run build
```

SQLite 驱动依赖 CGO，编译时需要 `CGO_ENABLED=1` 且 `PATH` 里有 `gcc`（Windows 例如 MinGW）。

## 构建镜像

```bash
scripts/build-image.sh                    # 只构建 subhub:latest（linux/amd64）
scripts/build-image.sh --tag v0.55.5      # 指定 tag
scripts/build-image.sh --push             # 构建后推 ghcr.io/comozen/subhub:latest
scripts/build-image.sh --platform linux/arm64
```

推送到 GHCR 需要带 `write:packages` 的 token；更新 scope 后要重新 `docker login ghcr.io`。

也可以从当前源码直接起容器：

```bash
docker compose -f compose.source.yaml up -d --build
```

## 相关文档

- [内封字幕探测与 AI 翻译实测记录](./docs)
- [当前仓库 Issues](https://github.com/comozen/SubHUB/issues)
- [上游使用文档](https://github.com/ChineseSubFinder/ChineseSubFinder/tree/docs/DesignFile)
- [电影和剧集目录结构示例](https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/%E7%94%B5%E5%BD%B1%E5%92%8C%E8%BF%9E%E7%BB%AD%E5%89%A7%E7%9B%AE%E5%BD%95%E7%BB%93%E6%9E%84%E7%A4%BA%E4%BE%8B.md)
- [剧集目录要求](https://github.com/ChineseSubFinder/ChineseSubFinder/blob/docs/DesignFile/%E8%BF%9E%E7%BB%AD%E5%89%A7%E7%9B%AE%E5%BD%95%E7%BB%93%E6%9E%84%E8%A6%81%E6%B1%82.md)

## ⚠️ 免责声明

**在使用本项目之前，请务必仔细阅读并理解本声明。当您拉取代码、部署或使用本项目，即视为您已阅读、理解并同意接受以下全部条款：**

1. **项目定位与非商业用途**
   本项目建立在对上游优秀开源项目的学习与优化之上，仅供个人技术研究、学习交流以及家庭媒体库的自动化管理使用。**严禁将本项目用于任何形式的商业用途、非法盈利或构建公共服务。**

2. **版权与内容声明**
   本项目作为纯技术工具，**本身不提供、不发布、不存储**任何形式的影视资源及字幕文件，也不从任何第三方站点抓取或下载字幕。程序中出现的所有字幕，要么来自用户自行上传，要么来自用户自己的视频文件所内置的字幕轨。用户应自行承担使用这些内容的版权风险，遵守所在国家/地区的版权法律法规，建议仅为已获得合法授权的媒体内容匹配字幕。

3. **第三方服务合规**
   本项目的 AI 翻译能力依赖用户自行配置的第三方模型服务，媒体信息补全依赖 TMDB，字幕推送依赖 Emby 或 Jellyfin。这些服务的所有权及最终解释权归原厂商所有。请使用者遵守各第三方平台的《用户服务协议》及 API 使用规范。因用户滥用接口（如高频并发请求）导致的账号封禁、IP 屏蔽或引发的任何法律纠纷，均由使用者本人自行承担，与本项目及开发者无关。

4. **无担保与责任限制（AS-IS）**
   本项目代码（包括上游继承代码及修改后的代码）按“原样”（AS-IS）提供，没有任何形式的明示或暗示保证（包括但不限于对特定用途的适用性、程序稳定性、数据无损性等）。由于安装、配置、修改或使用本软件而造成的任何直接或间接损失（包括但不限于数据丢失、系统损坏、业务中断或法律纠纷），**当前项目的开发者、贡献者以及上游项目（ChineseSubFinder）的原作者均不承担任何法律及连带责任。**

5. **权益保护**
   如果您是某个第三方服务接口的所有权人，且认为本项目的实现侵犯了您的合法权益或给您的服务器带来了困扰，请通过提交 Issue 告知，我们会在核实后第一时间进行评估并移除相关功能代码。

## License

[Apache License 2.0](LICENSE)
