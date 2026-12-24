# minfo

`minfo` 是一个面向本地媒体资源的 Web 工具，支持生成 `MediaInfo`、`BDInfo`，以及截图、缩略图合图和上传图床。

![minfo 主界面](docs/images/ui-main.png)

> 本仓库 Fork 自 [mirrorb/minfo](https://github.com/mirrorb/minfo)（MIT 许可证，保留原作者署名），在原项目基础上新增了 **20 格缩略图合图、截图保留预览、查看上次结果、熄屏恢复**等功能（见下文「相比原版增加了什么」）。镜像由 GitHub Actions 自动构建（推送 `master` 或打版本标签触发）：`ghcr.io/ss0927/minfo:latest`（amd64 / arm64）。

**版本号规则**：格式为 `上游版本-contact.小版本`，例如 `1.1.8-contact.2`。每批 Fork 改动小版本 +1；同步上游新版本后换成新的上游版本号，小版本重新从 `.1` 数。当前版本：`1.1.8-contact.2`。每次更新内容见 [更新日志](CHANGELOG.md)。

## 界面预览

主界面：选择媒体、配置截图参数，操作栏一键生成（见上方截图）。

MediaInfo 输出，可复制或一键下载为 `.nfo` 文件：

![MediaInfo 输出](docs/images/ui-mediainfo.png)

下载截图完成后的预览区：单张截图与 20 格合图保留 1 小时，可预览、单张或整包下载，并显示文件大小：

![截图预览与合图](docs/images/ui-preview.png)

## 支持功能

- 制作种子
- 输出 `MediaInfo` 信息
- 输出 `BDInfo` 信息，支持精简报告和完整报告，底层使用 [tetrahydroc/BDInfoCLI](https://github.com/tetrahydroc/BDInfoCLI)
- 生成截图并打包为 ZIP 下载
- 生成截图后上传到 `Pixhost`
- **生成 20 格缩略图合图**（Fork 新增，见下文）
- **MediaInfo / BDInfo 一键下载为 `.nfo` 文件**（Fork 新增）
- **截图结果保留 1 小时 + 预览下载**（Fork 新增）
- **全部功能查看上次结果、熄屏/关网页自动恢复**（Fork 新增）
- 有损压缩的 PNG 支持重拍 JPG 或下载无损原图；图床窗口或对应条目消失时主动清理原图，并保留 30 分钟过期清理作为兜底
- PNG 截图下载仅使用 oxipng 无损优化，不受图床大小限制，不执行有损压缩
- 截图支持 `PNG` / `JPG`
- 像素宽高比 (SAR) 支持智能和原始像素；智能模式在像素宽高比偏差不超过 0.5% 时保留原始像素尺寸
- 色彩标准支持 `SDR` / `HDR` / `Dolby Vision`
- HDR / DV 色彩空间转换支持 `libplacebo`、`zscale` 和禁用
- 截图数量支持 `1` 到 `10` 张
- 截图支持字幕自动选择或关闭字幕
- 支持外挂字幕、内封文字字幕、内封位图字幕
- 支持 ISO 挂载与 `ISO:/path/to/file.iso!/inner/path` 虚拟路径

## 20 格缩略图合图（Fork 新增）

PT 发种时常用的一张图排满小格子的预览图（contact sheet）：

- **自动生成**：执行「下载截图」或「生成图床链接」时，在正常截图之外，用项目自带截图引擎额外均匀截取 20 帧（影片 5%–95% 区间），拼成一张合图 `contact-sheet.jpg`，与正常截图一起输出到 ZIP 和图床链接中，无需额外操作
- **单独生成**：操作区的「生成合图」按钮可只生成并下载合图
- **版式**：横 4 列 × 竖 5 行，每格最高 2560px 宽（只缩小不放大，低分辨率源不强行拉伸）拼接，清晰度与单张截图一致
- **一致性**：截帧走自带引擎，HDR / Dolby Vision 色调映射、字幕、SAR 处理与正常截图完全一致；合图固定输出 JPG
- **清晰度**：截帧走无损 PNG 中间帧，最终只编码一次 JPG（最高质量 q1、4:4:4 色度采样、Lanczos 缩放），避免多次有损转码
- **体积保护**：合图超过 9MB 时自动循环降档质量重编码，避免超过 Pixhost 单图 10MB 上限被过滤
- **容错**：合图生成失败只在日志中记录，不影响正常截图流程

接口（供脚本调用）：`POST /api/contact-sheet`，表单参数 `path`（必填）、`count`（默认 20）、`cols`（默认 4）、`thumb_width`（默认 2560），返回 `image/jpeg`。

## 相比原版增加了什么

本 Fork 在原版基础上新增/改进的内容：

| 功能 | 说明 |
|---|---|
| 20 格缩略图合图 | 截图时附带生成 4×5 合图，一起进 ZIP / 图床链接；可开关；也可单独生成 |
| 合图清晰度与速度 | 无损中间帧 + 单次编码（q1、4:4:4），每格最高 2560px；跳过无意义的 oxipng 优化，速度大幅提升 |
| 合图进度 | 日志与百分比包含合图阶段（按是否勾选附带合图计算） |
| MediaInfo/BDInfo 下载 .nfo | 输出框一键下载，文件名与视频一致 |
| 截图保留预览 | 下载截图结果保留 1 小时，下方预览、单张/整包下载、显示文件大小，错过弹窗不用重截 |
| 查看上次结果 | 全部功能（截图/链接/MediaInfo/BDInfo/做种）保留上次结果 1 小时，操作栏按钮带生成时间，仅当前视频生成过才显示 |
| 熄屏/关网页恢复 | 任务创建即记录，熄屏、切后台、关网页重开自动接上进度并展示结果 |
| 旧截图弹窗提示 | 同一视频重复下载截图时提示查看旧结果或重新截取 |
| 任务并发上限 | 同时运行上限 2 个，超出排队，保护磁盘/内存 |
| 保留文件自动清理 | 启动清理遗留文件 + 后台定时清理过期保留结果 |

## 新功能使用说明

### 截图保留预览

点击「下载截图」后，截图与合图在服务器保留 **1 小时**。完成后页面下方出现预览区：每张图可点击看原图、单独下载，右上角可「下载全部 ZIP」或「清空」（同时删除服务器保留文件）。浏览器下载弹窗错过、页面刷新都不影响，回来点「查看上次截图」即可找回；超过 1 小时自动过期清理。

### 查看上次结果

每个功能（下载截图、图床链接、MediaInfo、BDInfo、做种）的上次结果保留 1 小时。选中之前生成过的视频时，操作栏对应按钮旁会出现虚线边框的「查看上次X 12:03」按钮（带生成时间），点击后结果显示在下方对应区域：截图进预览区、链接进链接面板、MediaInfo/BDInfo 进输出框（可复制、下载 .nfo）、做种重新下载种子文件。没生成过或已过期则不显示按钮。

### 熄屏 / 关网页恢复

任务一创建就记录在浏览器本地。手机熄屏、切换应用、甚至关闭网页，任务都在服务器继续运行；重新打开页面会自动接上进度，完成后把结果填回对应面板。图床链接的追加/重拍也不会丢失已有链接。

## 密码验证（登录鉴权）

minfo 支持 Web 基础认证，**公网部署强烈建议设置**。不设置时任何人打开地址都能浏览挂载的媒体目录、生成截图、做种。

设置方法：在 `docker-compose.yml` 的 `environment` 中加入：

```yaml
    environment:
      WEB_USERNAME: "admin"        # 登录用户名，可自定
      WEB_PASSWORD: "改成你的强密码"  # 设置后鉴权生效
```

然后重启容器：

```bash
docker compose up -d
```

效果：打开页面时浏览器弹出登录框，输入账号密码后正常使用；接口请求同样需要鉴权。只设置 `WEB_PASSWORD` 也可（用户名任意）。局域网内自用、不暴露公网时可以不设置。也可以置于带鉴权的反向代理之后，二选一即可。

## 支持媒体

- 普通视频文件
- 蓝光目录、`BDMV` 目录、`STREAM` 目录
- DVD 目录、`VIDEO_TS` 目录、`IFO` / `BUP` / `VOB` 文件
- 普通 ISO 文件
- 蓝光 ISO、DVD ISO
- ISO 内部虚拟路径

## 技术特性

### 1. 色彩映射 (Tone Mapping)

项目集成 **libplacebo** 渲染库，用于处理 HDR 及杜比视界资源至 SDR 空间的色彩映射。

- **格式支持**：完整支持 HDR10、HDR10+ 以及杜比视界 (Dolby Vision) Profile 5/7/8 格式，修正截图常见的发灰或紫绿偏色问题。
- **渲染机制**：基于 **Vulkan** API 实现高质量色彩空间转换。

### 2. 截图压缩

为适配 Pixhost 图床的体积限制，项目内置 PNG 自动化处理策略，在保留 `.png` 格式的前提下优化文件体积。

- **无损压缩 (oxipng)**
  - **属性**：无损。
  - **原理**：通过优化 Zlib 压缩字典及清理元数据减少体积。
- **有损量化 (pngquant)**
  - **属性**：有损。
  - **原理**：将 24-bit 真彩色图像量化为 8-bit 索引色。
  - **逻辑**：当无损压缩后体积仍超出图床限制时自动启用。在视觉损失较小的前提下大幅降低文件体积，确保 4K 截图正常上传。
- **处理策略**：系统根据文件大小阈值自动调度压缩算法。

## 部署方式

直接使用已发布镜像 `ghcr.io/ss0927/minfo:latest`。

示例 `docker-compose.yml`：

```yaml
services:
  minfo:
    image: ghcr.io/ss0927/minfo:latest
    container_name: minfo
    privileged: true
    ports:
      - "28080:28080"
    environment:
      PORT: "28080"
      REQUEST_TIMEOUT: "20m"
      FFMPEG_SSE_COMPAT: "0"
      # 可选：Web 登录账号密码，不设置则无鉴权
      # WEB_USERNAME: "admin"
      # WEB_PASSWORD: "改成你的强密码"
    volumes:
      - /lib/modules:/lib/modules:ro # 用于挂载 ISO，保持默认
      - /your/media/path1:/media_path1:ro
      - /your/media/path2:/media_path2:ro
    restart: unless-stopped
```

启动：

```bash
docker compose up -d
```

更新到最新版：

```bash
docker compose pull && docker compose up -d
```

## 运行要求

- 支持 AMD64 和 ARM64
- 需要以 `privileged: true` 运行容器，以便挂载 ISO 和处理相关系统能力
- 若需要挂载 ISO，请保留 `/lib/modules:/lib/modules:ro`
- 建议将媒体目录只读挂载进容器
- 公网部署时建议设置 `WEB_USERNAME` / `WEB_PASSWORD` 开启登录鉴权，或置于反向代理之后

## 配置项

- `PORT`：Web 服务监听端口，默认 `28080`
- `REQUEST_TIMEOUT`：单次请求超时时间，默认 `20m`
- `FFMPEG_SSE_COMPAT`：SSE 兼容模式，默认关闭；需要时设为 `1`
- `WEB_USERNAME` / `WEB_PASSWORD`：Web 基础认证账号密码；设置 `WEB_PASSWORD` 后生效，未设置则无鉴权（详见上文「密码验证」一节，公网部署强烈建议设置）

## 与上游同步

本仓库保留与上游 [mirrorb/minfo](https://github.com/mirrorb/minfo) 的 Fork 关联。上游更新后，可在 GitHub 仓库页点击 **Sync fork** 同步，再处理与合图改动的冲突（Fork 改动文件见 [更新日志](CHANGELOG.md)，主要集中在合图、结果保留、进度与前端恢复逻辑）。

## 许可证

本项目采用 [MIT License](LICENSE)，原项目版权归 mirrorb 所有，Fork 新增代码同以 MIT 许可证发布。
