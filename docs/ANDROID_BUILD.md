# Android 构建与真机验收

## 1. 环境与常规构建

依赖版本由 `go.mod` 与 `nsgo.yaml` 锁定，目标平台为 **Android 9（API 28）+ / ARM64**，包名 `com.shenjing023.interlude.native`。

```powershell
# 1. 运行全量单元测试（含架构与包体守护测试）
go test ./...

# 2. 校验 NSGo / TSX 配置与类型
go tool nsgo check

# 3. 递增版本号、构建 ARM64 APK（已连接 adb 设备时自动覆盖安装并保留数据）
.\scripts\build_update.ps1

# 常用可选参数：
#   -NoBump      不递增版本号与 build_number
#   -NoInstall   仅生成 APK，不执行 adb install
#   -Release     以 release 模式构建
```

覆盖安装要求新旧 APK 使用相同签名证书；若更换了本地调试签名，需先卸载旧包一次。

> 包体裁剪配置以 `nsgo.yaml`、`ui_source_bundled.go` 为准，关键约束（禁用 `nsgo_noimagedecode`、发布态零重复嵌入、禁用内嵌字体）已由 `arch_guard_test.go` 自动校验。如需进一步压缩 APK 体积，可在打包后对 APK 执行 Deflate-9 / Zopfli 重压并重新 `zipalign` 与 `apksigner`。

## 2. 真机验收清单

单元测试与 `nsgo check` 无法替代 Android 真机验证，发版前建议在真机核对：

1. **音频与系统集成**：外放/耳机切换、拔耳机自动暂停、后台续播、锁屏媒体通知与蓝牙切歌键。
2. **多源与兜底**：网易云扫码登录与歌单刷新、VIP 曲目自动切换 B 站 / YouTube 完整版、歌曲菜单手动换源。
3. **离线与冷启动恢复**：播放中强杀 App 后重开，确认上次曲目、进度与队列正常恢复且不自动外放；断网状态下已缓存曲目可正常播放。
4. **交互与动效**：切歌时 5×5 动效随机切换无闪烁、歌词与进度条 60fps 流畅、下拉关闭播放页与左手镜像模式正常。
