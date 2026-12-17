# 逐日 Android APK 瘦身记录

基线：0.5.0 试点，提交 `6453852`。此变更保留 NSGo TSX、全套逐日手势、原稿字体和八首离线试听，不改 0.4.0 普通版。

## 安装包为什么大

0.5.0 的 22,003,355 字节中，ARM64 原生程序的 ZIP 压缩数据就占 16,126,038 字节，内置 MP3 占 5,090,787 字节，Android Java DEX 占 645,339 字节。不是多架构包，也不是塞了十几兆的图片。原生程序原本就没有 ELF 调试符号。Go 必需的代码、类型信息和运行时表，以及 TSX 的内嵌 JavaScript/原生 UI 运行组件才是主要成本。

同一版本、同样的 ARM64 裁剪选项、以 zlib Deflate 9 压缩原生二进制，两个空壳的对照：纯 Go 的 NSGo 约 3.37 MB，NSGo TSX 约 13.19 MB。实际逐日试点的裁剪后原生二进制约 13.78 MB（相同算法）。这是链接体积对照，不是安装后磁盘容量，也不是跑分。

## 改了什么

- 旧网页壳、平台接入、MP4 解析、二维码与扫码不进入原生试点的发行构建；普通 Go 测试仍覆盖旧模块，播放、暂停、切歌等逻辑继续共用。
- 用 NSGo 官方 build tags 禁用逐日不使用的功能。删掉已随 TSX 编译嵌入的重复字体文件及仅属于旧入口的附件，字体本身保留。
- 使用 ZIP 无损重压缩，用 Android SDK `zipalign` 对齐，再使用 0.5.0 原测试证书重签。重打包前后各 ZIP 条目的解压字节逐一核对；新旧两版全部八首 MP3 的 SHA-256 逐一相同。
- 不编译/剥除平台所需的 Go 运行时表，不打包可执行压缩壳，不降低码率、不删歌。

## 构建和检查

```sh
go test ./...
go test -tags interlude_slim ./...
go tool nsgo check
go tool nsgo build -target web -release
python3 scripts/smoke_native_sun.py 'dist/间奏·逐日-0.5.1-web'

# 使用与之前相同的 JDK 17+ / Android Platform 36 + Build Tools 36.0.0。
sh scripts/build_sun_android.sh
python3 scripts/repack_sun_apk.py \
  dist/releases/pilot-0.5.1-android-arm64.apk \
  dist/releases/pilot-0.5.1-android-arm64-slim.apk \
  --tools "$ANDROID_HOME/build-tools/36.0.0"
python3 scripts/verify_native_sun.py dist/releases/pilot-0.5.1-android-arm64-slim.apk
```

可给重打包命令加 `--zopfli` 试更慢的无损优化。手上有 0.5.0 APK 时，加 `--reference /path/to/old.apk` 一并核对签名是否相同。余下的占用主要是 TSX 运行时和完整离线音频；要再大幅减小需改变这两项之一，不是再调几次压缩级别。

0.5.1 保留同一包名，版本码从 5 升至 6。交付 APK 与 0.5.0 试点同证书，可覆盖旧试点；与 0.4.0 普通版不同包名。不随源码分发测试私钥，自行构建如果更换签名不能覆盖原测试包。最终 APK 不代表真机安装或装后容量已测。

## 实测结果

| 字节 B | 0.5.0 原包 | 0.5.1 精简包 |
|---|---:|---:|
| APK 文件 | 22,003,355 | 19,526,687 |
| 原生 ARM64 库（ZIP 内） | 16,126,038 | 13,777,257 |
| 八首 MP3（ZIP 内） | 5,090,787 | 5,099,397 |
| Java DEX（ZIP 内） | 645,339 | 616,594 |
| 其他条目（ZIP 内） | 137,473 | 27,056 |
| 原生 ARM64 库（解压后） | 44,040,486 | 38,600,998 |

APK 净减 2,476,668 B（11.26%）；ZIP 内各条目不含 ZIP 头和签名块。音频压缩后差值来自压缩器，音频数据逐字节相同。装后总空间未实测。

已通过普通与裁剪 Go 回归、NSGo/TSX 检查、390×844 网页实播与 320×568 小屏检查，以及 APK 完整性、ARM64、ZIP 对齐、原证书和 v2 签名。尚未在 Android 真机安装。

交付 APK SHA-256：`d3598ee63e476ef7a0f8c828d6810ef693cbf0a520ea4ca952b8c64df8c1e4af`。
