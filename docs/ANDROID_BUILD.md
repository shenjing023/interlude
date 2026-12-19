# Android 构建、包体裁剪与真机验收

## 1. 环境与常规构建

依赖版本由 `go.mod` 与 `nsgo.yaml` 锁定，目标平台为 **Android 9（API 28）+ / ARM64**，包名 `com.shenjing023.interlude.native`。

```powershell
# 1. 运行全量单元测试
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

## 2. 包体结构与已落地的裁剪项

根据同口径 ARM64 实测基线，纯 Go `nsgo` 空壳 APK 约 **3.37 MB**，而 `nsgo-tsx` 空壳（内嵌 `moejs` JS 引擎与 TSX 运行时）约 **13.19 MB**。在此基线之上，项目通过以下手段控制业务与资源增量：

- **构建裁剪标签（`nsgo.yaml` `build.tags`）**：默认启用 13 个未用模块裁剪标签（`nsgo_noselectionformat`、`nsgo_notailwind`、`nsgo_nocustomcursor`、`nsgo_noshader`、`nsgo_nogrid`、`nsgo_noscancode`、`nsgo_nobuttonbusy`、`nsgo_nohost`、`nsgo_noauthsession`、`nsgo_nospeak`、`nsgo_nowebview`、`nsgo_noglass`、`nsgo_noupdates`）。
  - **注意**：切勿添加 `nsgo_noimagedecode`，封面图与 `LogoMark.png` 依赖图片解码。
- **消除重复嵌入（`ui_source_dev.go` / `ui_source_bundled.go`）**：Android 打包自带 `nsgo_bundled` 标签，TSX 与资源已编译进 bundle；发布态 `uiSource` 切换为零依赖空 `emptyFS`，不再把原始源码与图片重复打入 `libnsgo.so`。
- **移除自定义字体**：全量使用系统字体，`nsgo.yaml` 的 `mobile.exclude_resources` 继续排除 `fonts/sun-ink.woff`。
- **轻量无损图标**：`assets/Icon.png` 裁剪至 Android `xxxhdpi` 标准尺寸 `192×192`（~31.5 KB），`assets/LogoMark.png` 裁剪至 `168×168`（~15.3 KB）。
- **可选进一步压缩**：`AndroidManifest.xml` 已开启 `android:extractNativeLibs="true"`，如需继续压低安装包体积，可在打包后使用 Deflate-9 / Zopfli 重压 APK 并重新执行 `zipalign` 与 `apksigner`。

## 3. 真机验收清单

单元测试与 `nsgo check` 无法替代 Android 真机验证，发版前建议在真机核对：

1. **音频与系统集成**：外放/耳机切换、拔耳机自动暂停、后台续播、锁屏媒体通知与蓝牙切歌键。
2. **多源与兜底**：网易云扫码登录与歌单刷新、VIP 曲目自动切换 B 站 / YouTube 完整版、歌曲菜单手动换源。
3. **离线与冷启动恢复**：播放中强杀 App 后重开，确认上次曲目、进度与队列正常恢复且不自动外放；断网状态下已缓存曲目可正常播放。
4. **交互与动效**：切歌时 5×5 动效随机切换无闪烁、进度条拖动跟手、左手镜像模式与系统返回手势正常。
