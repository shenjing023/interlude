# Interlude · 间奏

从忙碌里抽出一小段时间，听一首歌。

## Android 首版

NSGo 0.6.0 承载 Android 窗口、返回事件、原生音频与系统媒体会话；在 App 内的离线 WebView 保留已确认的七套原版画面和手势，不重新临摹。顶部系统栏由 Android 显示，不需要访问网站。

- 逐日、倒带、星环、调频、海风、月轨、磁带。每次**冷启动**随机选一款，避免相邻两次重复；切后台再回来不重新选。
- 保留 19 个页面及状态：音乐库、歌单、喜欢、最近播放、搜索/无结果、播放、歌词、队列、换源与不可用状态、歌曲操作、创建/添加歌单、设置、插件、授权示意。
- 20 首随包的原创合成试听可播放、暂停、换曲和定位，使用同一份原生播放状态。歌单、喜欢、历史和备用来源启停保存在本机应用目录。
- 网易云、B 站和 YouTube 是**模拟来源**。不登录平台、不抓取或分离第三方音轨，不跳原平台，也不需要账户信息。“会员歌曲”标签演示换源界面，不代表真实平台的播放权限。

## 构建与运行

需要 Go **1.27.5** 或更高版本（依赖固定在 NSGo **v0.6.0**）。在项目目录：

    go test ./...
    go vet ./...
    go tool nsgo build -target android_arm64

APK 在 dist/releases。该包适合 ARM64 Android，使用 NSGo 的项目测试签名，不是商店发布包。

连接已启用 USB 调试的 ARM64 手机，安装 Android SDK Platform Tools 并允许 adb 后：

    adb devices
    go tool nsgo dev -target android

无手机时，可以在本机浏览器看同一个 App 界面（不跑 Android 媒体服务、无真实发声）：

    go run ./cmd/preview -style moon

浏览器打开命令输出的本机地址。可选值：sun、back、orbit、radio、coast、moon、catape。

## 交付验收边界

- 常规程序测试：主题轮选、本地数据、队列和本地界面入口。
- 浏览器模拟 390px 触屏：七种原版、19 个页面、JS 到 NSGo 的消息格式与恢复接口。
- Android 真机仍要验证：安装启动、通知栏播放控制、锁屏续播、耳机拔出和来电中断。配置了媒体会话与前台播放，不等同于这些行为已经实机通过。

resources/audio 内的试听可用 Python 3 与 FFmpeg 重新合成：

    python scripts/generate_audio.py

[NSGo WebView](https://nsgo.dev/docs/web-views/) · [NSGo Audio](https://nsgo.dev/docs/media/) · [字体许可](docs/THIRD_PARTY_FONTS.md)

测试包的离线检查：

    python scripts/verify_apk.py dist/releases/interlude-0.1.0-android-arm64.apk

代码保留 APK 调试签名策略。安装到各自设备前，请通过正常的 Android 安装提示确认应用名和包名，调试包不用于正式分发。

离线示例保留各原稿的曲目文案与编组，示例收藏和歌单按原稿分组保存。将来接入可授权的真实音乐库时，曲库、收藏和歌单应以独立的歌曲标识建模，不以界面风格分组。
