# Interlude · 间奏

从忙碌里抽出一小段时间，听一首歌。

## Android 0.6.1 · 原生完整版（动效优化）

同一套原生页面支持 **逐日、倒带、星环、调频、海风、月轨、磁带**。冷启动随机取上一款之外的主题，也可以在设置固定主题。主题只改变绘制与手势，不会重置当前曲目、播放队列或本地数据。

- **可离线使用**：20 首原创试听、歌单、播放、歌词、队列、收藏、最近播放、本地歌单、曲库导入，以及授权自有视频的本地 AAC 提取。
- **可跑完整演示**：首页可打开个人歌单、推荐和日推；模拟扫码后搜索「晚潮来信」，体验网易云模拟会员限制并从 B 站或 YouTube 选备用来源。演示播放的是原创内置音频，不访问任何平台账号。
- **可配置正式服务**：网易云获批后支持扫码、读取歌单、推荐与搜索；YouTube Data API 提供授权搜索元数据；B 站保留显式的官方搜索入口。没有平台许可音频的结果不标为可播，也不抓取网络音轨。正式部署仍按[连接服务文档](docs/provider-gateway.md)。
- APK ID 为 `com.shenjing023.interlude.native`；可与 0.4 正式旧版、0.5 逐日试点同时安装，不会覆盖其曲库或账号。Android 9（API 28）起、ARM64。

0.6.1 优化七款播放器的绘图路径：重复绘制改成可重用的原稿图层，进度、拖动、拨盘和切歌仍实时更新。对照指标和适用范围见[动效性能报告](docs/native-performance.md)。

### 构建和验收

使用 Go 1.27.5、Android SDK 36、JDK 21；NSGo 版本由 `go.mod` 固定：

```sh
go test ./...
go tool nsgo check
sh scripts/build_native_android.sh
go tool nsgo build -target web -open=false
python scripts/smoke_native_full.py "dist/间奏-0.6.1-web"
```

Android 输出 `dist/releases/native-0.6.1-android-arm64.apk`。网页调试使用同一份 Go 状态和 TSX 控件，不是旧版 HTML 预览；网页实播不能替代 Android 设备验收。详见[页面与验收清单](docs/native-full-android.md)。原试点继续留在其原分支和安装文件中；旧 HTML 原稿也保留作视觉参考。

[NSGo TSX](https://nsgo.dev/tsx/docs/) · [字体许可](docs/THIRD_PARTY_FONTS.md)
