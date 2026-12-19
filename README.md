# Interlude · 间奏

从忙碌里抽出一小段时间，听一首歌。

**Interlude · 间奏** 是一款面向 Android 的极简原生音乐播放器，基于 Go + [NSGo](https://nsgo.dev/) + [NSGo TSX](https://nsgo.dev/tsx/docs/) 构建，采用单一深色主题 **雾窗地平 · Horizon Mist**，专注单手操作与无干扰听歌体验。

## 核心特性

- **三音源聚合与最高音质直连**：通过可插拔音源注册表（`internal/source`）统一调度网易云音乐（`jymaster` 优先）、B 站（`fnval=4048` DASH 高码率）与 YouTube（Opus 优先）的搜索、音频解析与歌词获取，播放器实时展示当前音质角标。
- **VIP / 受限曲目跨源自动兜底**：网易云 VIP 或无版权曲目自动在 B 站 / YouTube 匹配完整版音源并记住偏好，也支持在歌曲菜单中随时手动切换替代音源。
- **网易云账号同步**：支持扫码登录网易云音乐，同步个人歌单、每日推荐与 3 列封面推荐歌单，支持下拉刷新。
- **自动离线音频缓存**：播放时自动缓存音频到本地（默认上限 2 GB，LRU 淘汰），已缓存曲目在列表展示离线角标，支持在设置页一键清空。
- **冷启动断点与队列恢复**：独立持久化上次播放曲目、播放进度与队列快照（`playback-session.json`），重开 App 秒显上次曲目并保持暂停态，点播放再按需拉流续播。
- **5×5 随机播放页动效与顺手交互**：每次切歌在 5 种中心视觉动效 × 5 种进度条动效间真随机组合；全链路 GPU 弹簧转场、60/120fps 丝滑进度条、3-Tab 底部导航栏（首页 / 搜索 / 设置）、左手镜像模式与歌词点按跳转。

## 目录结构

```text
.
├── main.go                     # 入口与原生音频播放控制器
├── full_native.go              # 应用状态机、偏好持久化与 TSX 桥接
├── full_sources.go             # 多音源搜索、流地址解析、跨源兜底与歌词
├── full_netease.go             # 网易云扫码登录、歌单同步与后台缓存
├── full_pages.go               # 页面状态构建与交互动作分发
├── session_native.go           # 独立播放会话持久化与冷启动断点恢复
├── playback_native.go          # 播放项定义、队列索引与控制辅助
├── native_feedback.go          # 收藏防抖、撤销提示与曲目展示映射
├── native_commands.go          # 快捷键、播放切换与导航栈辅助
├── ui_source_dev.go            # 开发态 TSX/资源嵌入 (!nsgo_bundled)
├── ui_source_bundled.go        # 发布态空 FS，避免重复嵌入 (nsgo_bundled)
├── internal/
│   ├── source/                 # 统一 AudioSource / LyricProvider 接口、Registry 与跨源匹配
│   ├── netease/                # 网易云音乐客户端
│   ├── bilibili/               # B 站 WBI 搜索与 DASH 音频客户端
│   ├── youtube/                # YouTube InnerTube 音频客户端
│   ├── audiocache/             # 带 Header 的本地音频 LRU 缓存
│   └── state/                  # 本地偏好 JSON 原子持久化（32 KB 上限）
├── nativeui/
│   ├── tokens.ts               # Horizon Mist 设计 Token 与公共样式
│   ├── motion.ts               # GPU 弹簧动画与页面方向转场参数
│   ├── themes.ts               # 雾窗地平画布与 5 种播放页中心动效
│   ├── artwork.ts              # 封面渲染与切歌过渡辅助
│   ├── FullApp.tsx             # 顶层页面路由、底部导航与下拉刷新
│   ├── LibraryUI.tsx           # 首页、歌单网格与曲目行组件
│   ├── SearchBox.tsx           # 底部搜索栏、音源筛选与搜索历史
│   ├── NativePlayer.tsx        # 全屏播放器外壳与 5×5 随机动效调度
│   ├── components/             # MiniPlayer、Sheets 等独立组件
│   └── player/                 # LyricsOverlay、PlayerControls（含 5 种进度条动效）
├── assets/                     # Icon.png（192×192）与 LogoMark.png（168×168）
├── docs/                       # 架构设计与 Android 构建说明
└── scripts/
    └── build_update.ps1        # 自动递增版本、构建并覆盖安装 Android ARM64 APK
```

## 开发与构建

环境要求：Go 1.27+、Android SDK、JDK 21，NSGo 版本由 `go.mod` 锁定。

```powershell
# 运行全量单元测试
go test ./...

# 校验 NSGo / TSX 工程配置
go tool nsgo check

# 自动递增版本号、构建 Android ARM64 APK（连接设备时自动覆盖安装）
.\scripts\build_update.ps1
```

应用包名为 `com.shenjing023.interlude.native`，支持 Android 9（API 28）及以上 ARM64 设备。

## 相关文档

- [架构与核心机制](docs/ARCHITECTURE.md)
- [Android 构建、包体裁剪与验收](docs/ANDROID_BUILD.md)
- [NSGo TSX 文档](https://nsgo.dev/tsx/docs/)
