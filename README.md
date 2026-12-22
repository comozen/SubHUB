# SubHUB（原 ChineseSubFinder）

自托管的媒体库字幕管理面板：扫描本地电影/剧集目录，管理外挂字幕与视频内封字幕轨，用 AI 把内封字幕轨翻译成中文字幕，校准时间轴，在线预览，并把结果推送到 Emby / Jellyfin。

**本项目不抓取、不下载任何第三方字幕站点的内容。** 字幕只有两个来源：你自己上传的外挂字幕，以及视频文件自带的内封字幕轨。

| 根据影视名自动命名字幕文件，根据内封字幕翻译中文，支持单双语 |  |
| --- | --- |
| 识别外挂字幕/弹幕，内封字幕<br>可预览外挂字幕 | 双语对照查看翻译质量<br>AI 翻译后生成双语 ASS 字幕 |

## 与上游的关系

当前仓库建立在 [ChineseSubFinder](https://github.com/ChineseSubFinder/ChineseSubFinder) 与 [narrator-z/ChineseSubFinder-optimization](https://github.com/narrator-z/ChineseSubFinder-optimization) 之上，媒体库扫描、字幕整理、时间轴处理与 WebUI 能力继承自原项目。上游已停止维护，本仓库将定位调整为字幕管理与翻译，物理删除了整条字幕爬取链路：

- 第三方字幕源的搜索、抓取、自动下载与回退编排
- 下载队列、通知中心、调试模式与性能监控
- 视频锁定、Emby「跳过已观看」
- 镜像中的 Chromium、ddddocr、tesseract、xvfb、Subflow

旧配置里的未知字段会被直接忽略，可以沿用已有的 `ChineseSubFinderSettings.json`。

## 功能

**媒体库**

- 递归扫描电影/剧集目录并落盘缓存，工具栏「更新媒体库」手动重建
- 电影与剧集分开浏览，海报取自本地文件（`poster.*`、`movie.*` 等）

**字幕管理**

- 外挂字幕：预览内容、打开原文件、校时间轴、删除；支持单集与整季上传
- 内封字幕：ffprobe 只读文件头列出文本型字幕轨（位图字幕不做），ISO/BDMV 跳过
- 内封字幕轨的语言标签会解析为规范语言码并显示中英文名（兼容 `chi`、`ger`、`cze` 等常见写法）
- 内封字幕轨可预览内容、导出为 SRT 供 AI 翻译

**AI 翻译**

- 内封轨导出为 SRT 后分批直译，默认 500 条/批（「AI 能力」中可调），写回同目录 `<视频名>.zh.srt`；开启双语时输出 `<视频名>.zh.ass`
- 全程异步，前端按「导出字幕轨 → 翻译第 N/M 批 → 写入文件」显示进度
- 任务页（翻译与校时共用）支持中英对照、终止、删除；删除会终止运行中的任务并清理缓存，但不删除已落盘的译文
- 翻译完成后按物理路径刷新对应视频的媒体服务器字幕

**时间轴校准**

- 使用 ffsubsync（镜像内置 0.5.0），依赖 ffmpeg/ffprobe
- 校准前自动备份原字幕，后缀 `.csf-bk`

**入库自动化**

- 外部入库事件 `POST /api/v1/add-event` 触发：30 秒内合并 → 重建缓存索引 → 按 `auto_translate_on_ingest` 开关自动翻译内封字幕轨（暂无界面开关，需直接改配置）

**预览**

- 内嵌播放器播放原文件直链；字幕默认不加载，选择后生效
- **预览依赖浏览器的安全上下文**：通过 `http://<局域网IP>:19035` 访问时会退回软解，4K 等高码率视频明显卡顿；请使用 HTTPS 访问（`localhost` 不受影响）

**字幕搜索**

- 在「配置中心 → 连接与集成 → 字幕搜索站点」填写 URL 模板（关键词用 `%s` 占位）
- 只在浏览器里拼外链打开，不抓取、不下载

**媒体服务器（Emby / Jellyfin）**

- 支持 Emby 与 Jellyfin，连接检测、全库「推送字幕」、上传/删除/翻译后按物理路径刷新单个视频

**配置中心**

- 四个页签：媒体库 / 字幕处理 / 连接与集成（代理、TMDB、开发者接口）/ AI 能力

**外部接口**

- `POST /api/v1/add-event`（旧路径 `add-job` 保留兼容）、`GET /api/v1/job-status`，用设置里的 API Key 鉴权；`job-status` 只回执，没有任务队列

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