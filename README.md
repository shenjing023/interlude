# Interlude · 间奏

从忙碌里抽出一小段时间，听一首歌。

**Interlude · 间奏** 是一款移动端的极简原生音乐播放器，基于 Go + [NSGo](https://nsgo.dev/) + [NSGo TSX](https://nsgo.dev/tsx/docs/) 构建，采用单一深色主题 **雾窗地平 · Horizon Mist**，专注单手操作与无干扰听歌体验。

## 核心特性

- **三音源聚合与最高音质直连**：通过 `internal/source` 统一调度网易云音乐、B 站与 YouTube 的搜索、音频解析与歌词获取，播放器实时展示当前音质角标。
- **VIP / 受限曲目跨源自动兜底**：网易云 VIP 或无版权曲目自动在 B 站 / YouTube 匹配完整版音源并记住偏好，支持在歌曲菜单手动切换替代音源。
- **网易云账号同步**：支持扫码登录，同步个人歌单、每日推荐与推荐歌单，支持歌单分页加载与下拉刷新。
- **自动离线音频缓存**：播放时自动缓存音频到本地（LRU 淘汰），已缓存曲目展示离线角标，支持在设置页一键清空。
- **冷启动断点与队列恢复**：独立持久化上次播放曲目、进度与队列，重开 App 秒显上次曲目并保持暂停态，点播放再按需拉流续播。
- **播放页动效与单手手势**：5×5 随机中心视觉与进度条动效、弹簧页面转场、边缘右滑返回（含左手镜像）、MiniPlayer 上拉展开与左右滑切歌、零重排歌词动效。

## 开发与构建

环境要求：Go 1.27+、Android SDK、JDK 21，NSGo 版本由 `go.mod` 锁定。应用包名为 `com.shenjing023.interlude.native`，支持 Android 9（API 28）及以上 ARM64 设备。

```powershell
# 运行全量校验（嵌入检查 + go vet + go test + tsc）
.\scripts\verify.ps1

# 校验 NSGo / TSX 工程配置
go tool nsgo check

# 递增版本号、构建 Android ARM64 APK（连接设备时自动覆盖安装）
.\scripts\build_update.ps1
```

## 相关文档

- [Android 构建与真机验收](docs/ANDROID_BUILD.md)
- [Agent 协作约束](AGENTS.md)
- [NSGo TSX 文档](https://nsgo.dev/tsx/docs/)
