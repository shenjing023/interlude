# Interlude · 间奏

从忙碌里抽出一小段时间，听一首歌。

**Interlude · 间奏** 是一款面向 Android 的极简原生音乐播放器，基于 Go + [NSGo](https://nsgo.dev/) + [NSGo TSX](https://nsgo.dev/tsx/docs/) 构建，采用单一深色美学主题 **雾窗地平 · Horizon Mist**，专注单手操作与无干扰听歌体验。

## 核心特性

- **三音源聚合搜索与直连播放**：通过可插拔音源注册表（`internal/source`）统一调度网易云音乐、B 站与 YouTube 音频搜索、流地址解析与歌词获取。
- **网易云账号同步**：支持扫码登录网易云音乐，同步个人歌单、每日推荐与 3 列封面推荐歌单，支持下拉刷新。
- **自动离线音频缓存**：播放时自动缓存音频至本地（默认上限 2 GB，LRU 淘汰），已缓存曲目在列表展示离线角标，支持在设置页一键清空。
- **顺手单手体验**：3-Tab 底部导航栏（首页 / 搜索 / 设置）、左手镜像模式、底部拇指可达搜索栏与本地搜索历史、迷你播放器封面预览、歌词点按跳转、音频流异常自动静默重试。

## 目录结构

```text
.
├── main.go                     # 入口与原生音频播放控制器
├── full_native.go              # 应用状态机、偏好持久化与 TSX 桥接
├── full_sources.go             # 多音源搜索、播放解析、歌词与搜索历史
├── full_netease.go             # 网易云扫码登录、歌单同步与后台缓存
├── full_pages.go               # 页面状态构建与交互动作分发
├── native_feedback.go          # 收藏防抖、撤销提示与曲目展示映射
├── native_commands.go          # 快捷键与导航栈辅助
├── internal/
│   ├── source/                 # 统一 AudioSource / LyricProvider 接口与 Registry
│   ├── netease/                # 网易云音乐客户端
│   ├── bilibili/               # B 站 WBI 搜索与 DASH 音频客户端
│   ├── youtube/                # YouTube InnerTube 音频客户端
│   ├── audiocache/             # 带 Header 的本地音频 LRU 缓存
│   └── state/                  # 本地偏好 JSON 原子持久化
├── nativeui/
│   ├── tokens.ts               # Horizon Mist 设计 Token 与公共样式
│   ├── FullApp.tsx             # 顶层页面路由、底部导航与下拉刷新
│   ├── LibraryUI.tsx           # 首页、歌单网格与曲目行组件
│   ├── SearchBox.tsx           # 底部搜索栏、音源筛选与搜索历史
│   ├── NativePlayer.tsx        # 全屏播放器外壳与雾窗地平画布
│   ├── components/             # MiniPlayer、Sheets 等独立组件
│   └── player/                 # LyricsOverlay、PlayerControls 播放器子组件
└── scripts/
    └── build_update.ps1        # 自动递增版本并构建 Android ARM64 APK
```

## 开发与构建

环境要求：Go 1.27+、Android SDK、JDK 21，NSGo 版本由 `go.mod` 锁定。

```powershell
# 运行全量单元测试
go test ./...

# 校验 NSGo / TSX 工程配置
go tool nsgo check

# 自动递增版本号并构建 Android ARM64 APK
.\scripts\build_update.ps1
```

应用包名为 `com.shenjing023.interlude.native`，支持 Android 9（API 28）及以上 ARM64 设备。

[NSGo TSX 文档](https://nsgo.dev/tsx/docs/) · [字体许可](docs/THIRD_PARTY_FONTS.md)
