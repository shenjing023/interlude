# Interlude · 间奏

从忙碌里抽出一小段时间，听一首歌。

> **本分支是逐日原生试点，不是 0.4.0 升级包。** 试点默认启动 Android 原生 TSX 播放器和歌单，使用独立应用 ID；0.4.0 的曲库、设置和其他主题不会被覆盖。构建和验收见[原生试点说明](docs/native-sun-pilot.md)。0.5.1 的 APK 变化与复现请见[安装包瘦身记录](docs/native-sun-apk-size.md)。下面的 0.4 说明仅适用于原发布分支。

## Android 0.4

保留逐日、倒带、星环、调频、海风、月轨、磁带的原版布局和手势。NSGo 0.6.0 承载 Android 窗口、系统文件选择器、原生音频和媒体会话。每次冷启动随机一款，避免相邻两次重复，切后台返回不换肤。

[架构整改方案与改动说明](docs/architecture-remediation.md)

### 可直接试用

- 首页「我的曲库 → 试跑完整流程」：本地模拟扫码授权，查看个人歌单、雷达歌单和每日推荐。试搜「晚潮来信」，网易云会模拟为需会员，选 B 站或 YouTube 后在应用内播放同一份内置原创 MP3。可以在不重播的情况下换源、点歌词跳进度、维护队列、退出演示账号。演示完全离线，[完整操作和空错案例](docs/demo-flow.md)。

- 首页「我的曲库 → 本地音频」：导入 MP3、M4A（未加密 AAC）、WAV、FLAC；或从自己有权处理的本地 MP4/MOV 无损提取 AAC 到 M4A。单文件上限 350 MB，只处理非分片 AAC 文件，不修改原素材、不上传。支持暂停、进度、切曲、喜欢和移除应用内副本。真实本地曲库由七款界面共用。
- B 站：在应用内打开 B 站官方搜索页，或粘贴完整的 BV 链接。YouTube：可粘贴公开的视频链接。官方播放器只表示**可见视频备选**，不会加入纯音频队列，不会跳原平台 App。内容可能受网络、嵌入及地区限制。
- 随包 20 首原创示例和原来的 19 个页面/状态保留；旧版 VIP 与换源演示不代表真实平台权利。

### 需要另行配置

- 网易云：间奏开发者先获批开放平台应用，再由用户自行在网易云音乐扫码确认。间奏连接服务用于读取个人歌单、雷达推荐歌单、日推单曲、歌曲搜索及歌单详情；未配真实开发者凭证时，不声称已联通。
- YouTube 应用内搜索：自部署间奏连接服务并配置官方 Data API v3 密钥，无需 Google 用户账号。合法可见播放器和纯音频是不同功能。
- 不提供 B 站的原生全站聚合搜索或平台音轨提取；不提取 YouTube 网络音轨，也没有接网易云在线播流。完整证据及已验证范围见[播放源调研](docs/interlude-source-research-2026-12-16.md)。部署见[连接服务](docs/provider-gateway.md)。

## 构建与运行

需要 Go 1.27.5 或更高版本（NSGo 固定 v0.6.0）：

    go test ./...
    go vet ./...
    go tool nsgo build -target android_arm64

生成 dist/releases/interlude-0.4.0-android-arm64.apk，为项目测试签名的 ARM64 包，不是商店版。连接已允许 adb 的 ARM64 设备执行 go tool nsgo dev -target android。

无 Android 设备时可在本机浏览器查看相同界面：

    go run ./cmd/preview -style sun

可选：sun、back、orbit、radio、coast、moon、catape。浏览器运行与 Android 相同的页面，演示模式真正播放仓库内的 MP3；Android 的音频会话、文件选择和通知需在设备验证。

### 可复现测试

    python scripts/verify_apk.py dist/releases/interlude-0.4.0-android-arm64.apk
    go build -o /tmp/interlude-preview ./cmd/preview
    python scripts/smoke_ui.py /tmp/interlude-preview
    python scripts/smoke_connected.py /tmp/interlude-preview
    python scripts/smoke_search_identity.py /tmp/interlude-preview
    python scripts/smoke_demo_flow.py /tmp/interlude-preview

浏览器测试需要 Python Playwright 和 Chromium；后者可用 INTERLUDE_CHROMIUM 指定。连接流程使用测试替身，不代表真实第三方接通。真机需另验安装、选择文件、发声、通知/锁屏、耳机与蓝牙，以及关闭或后台时视频停止。可用 Python 3 + FFmpeg 通过 scripts/generate_audio.py 重做内置试听。

[NSGo WebView](https://nsgo.dev/docs/web-views/) · [NSGo Audio](https://nsgo.dev/docs/media/) · [字体许可](docs/THIRD_PARTY_FONTS.md)
