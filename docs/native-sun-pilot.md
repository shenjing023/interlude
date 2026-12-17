# 间奏 Android 原生界面试点 · 逐日

基线：0.4.0 (`6aa61f2`)。试点独立分支 `codex/interlude-native-pilot`，应用 ID 为 `com.shenjing023.interlude.pilot`，不会覆盖 0.4.0 的应用数据、曲库或预览。试点只覆盖原版「逐日」播放器及原生歌单页；不接入新音源，不假装其它主题已经完成迁移。

## 实施次序和验收

1. **锁定依赖。** NSGo TSX `v0.1.0`，NSGo `v0.6.1-nightly.20261215.0.20261216011704-1c9ca1f5b325`，仅试点分支使用。按照 NSGo 的运行时构建脚本同步 Android DEX，不改 Go 模块缓存。NSGo Android 根视图不得挂载 WebView。
2. **迁移逐日。** 用 NSGo TSX 把按钮、文字和歌单渲染成原生界面，用 NSGo Canvas 绘制海面、太阳轨迹、渐变和七段换歌动画。移动时预览，松手只提交一次对应的 Go 播放器 seek。滑动切曲和系统媒体按键走原有播放规则；暂停时切歌保持暂停。保留原稿配色和衬线标题，来源明确是内置原创试听。
3. **交叉测试。** 使用实际 NSGo 根界面运行 Go 的无头原生视图模型；检查播放器和歌单无 WebView，模拟拖太阳、拖进度条、取消拖拽、暂停切曲、系统媒体暂停以及返回。在真正的 NSGo Web 构建中用 390×844 触屏流程读媒体元素位置，确认本地 MP3 从所选位置播放、暂停实停；在 320×568 检查小屏控件。独立检查 APK 清单、ARM64、8 首资源与签名。Web 验收不是 Android 真机验收。
4. **真机验收，尚未执行。** 在 Android ARM64 手机上并装「间奏·逐日」，不要卸载 0.4.0。拖太阳和进度条，听声音是否跳到对应位置；连续换歌和来回进歌单，检查动画与滚动；暂停时切曲、不应出声；播放后锁屏，确认能继续播放和切歌，返回后状态一致；检查系统返回和大字体布局。只有真机验证通过后才迁其它六款。

## 构建与复测

Go 1.27.5。网页目标使用相同 TSX 界面和播放控制；请用能提供 MP3 HTTP byte ranges 的本地服务器，或者直接运行下方烟测（自带本地服务器）。不要双击 HTML。

```sh
go mod download
go test ./...
go tool nsgo check
go tool nsgo build -target web -release
python3 scripts/smoke_native_sun.py 'dist/间奏·逐日-0.5.0-web'
```

Android 最终包以 [NSGo 原运行时构建脚本](https://github.com/nsgo-dev/nsgo/blob/1c9ca1f5b325d2feb7c2957d8a4c872204b2893d/internal/platform/android/runtime/build.sh) 重建同一锁定版本的 Java/DEX。这个 nightly 的默认预编译 DEX 与 Java 源码不同，即便 CLI 只报警仍不要把默认生成物当成本试点交付包。Linux/macOS 使用 JDK 17+、Android SDK Platform 36 和 Build Tools 36.0.0：

```sh
ANDROID_HOME=/path/to/sdk sh scripts/build_sun_android.sh
python3 scripts/verify_native_sun.py dist/releases/pilot-0.5.1-android-arm64.apk
"$ANDROID_HOME/build-tools/36.0.0/apksigner" verify --verbose dist/releases/pilot-0.5.1-android-arm64.apk
```

这是测试签名包，不是商店包。正常验证 APK 签名不能证明手机启动、发声、锁屏或触感体验通过。
