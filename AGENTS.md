# Interlude · Agent Guidelines

本文件只保留无法通过 `go test` 静态覆盖、但实测会直接影响改动质量的约束。架构与配置守护检查见 `arch_guard_test.go`、`stability_regression_test.go` 与 `session_native_test.go`。

## 1. 职责边界
- 所有业务状态、网络请求、缓存与持久化归 Go 层（根包与 `internal/`）；`nativeui/` 只消费 `readScreen` / `readPlayback` 并调用 `interlude/full` 导出的动作，不引入 WebView。

## 2. NSGo 动效与叠层约束
- 动效复用 `nativeui/motion.ts` 的 `SPRINGS` / `EFFECTS`，仅驱动 `transform` / `opacity`；不要在高频播放状态或歌词切句时改动 `fontSize`、`lineHeight`、padding 等触发布局重排的属性。
- 全屏叠层（如 `NativePlayer`）在展开动画落定后必须卸载被完全遮挡的底层子树（下拉或返回时再立即挂载），否则 `nsgotest` 的 `app.Find("text:...")` 会因底层残留节点多命中而失败。
- 手势统一使用 `onStartShouldSetResponder`（`nsgo` 不支持 `onMoveShouldSetResponder`，已由 `arch_guard_test.go` 拦截）。

## 3. 验证与发布边界
- 修改代码后先运行 `.\scripts\verify.ps1`（或 `go test ./...` + `go tool nsgo check`）。
- 未经用户明确要求，不要运行 `.\scripts\build_update.ps1` 递增版本号或覆盖安装 APK。
- 涉及蓝牙切歌、拔耳机暂停、锁屏媒体通知、后台续播或真机手势体验的改动，单测通过后需提示按 `docs/ANDROID_BUILD.md` 做真机核对。
