# 间奏 · 播放源接入调研

核对日期：2026 年 12 月 16 日。对象：NSGo Android 版「间奏」。目标是保留纯音频为主的体验，在原曲不可用时让用户自己选择可用来源，不把视频播放或本地示例说成纯音频换源。

## 结论

- **网易云：可以让用户自己扫码。** 平台先给「间奏」的开发者批准开放平台应用及接口权限，用户再给这个应用授权账号。这两步不能互相替代。已找到官方客户端支持扫码、个人歌单、雷达歌单和每日推荐的接入路径，没有用真实项目凭证联测。
- **YouTube：独立音轨在技术上确实存在，但没有找到允许间奏从任意公开视频提取音轨的官方接口。** GitHub 上有可用来论证技术可行性的不同实现，下文按工程适配和权限分别比较。应用内官方搜索、官方可见视频与纯音频是三种不同能力。
- **B 站：官方提供站外视频播放器。** 没有核实到开放平台向本项目提供的全站搜索或纯音频接口。可以在间奏内展示官方搜索页、接受完整 BV 链接以及显示允许外链的视频；这不等于间奏拿到了原生聚合搜索或音轨。
- **已有合法媒体文件时，纯音频可以留在间奏完成。** 0.2 版已用原创测试视频验证未加密 AAC 提取为 M4A，无重编码、无上传。不把这个结果算作成功获取线上视频音频。

## 1. 网易云音乐：授权、账号歌单和推荐

### 把「扫码登录」分成两层

1. 开发者为间奏在[网易云音乐开放平台](https://developer.music.163.com/st/developer/apply/account?type=INDIVIDUAL)入驻，申请应用 App ID 和所需接口权限。官方 [NetEase/skills](https://github.com/NetEase/skills) 要求先配置 App ID 和私钥，再进行登录授权。私钥属于间奏部署者，不是普通用户的凭据，不能随 APK 分发。
2. 间奏的授权页显示官方流程发出的二维码，用户用自己的网易云音乐扫码并确认。这一步授予的是用户数据访问。给普通网易云网页或客户端扫码只登录那个客户端，不会替间奏取得第三方开发权限。间奏不接收网易云密码、验证码或浏览器登录 Cookie。

### 验证的功能入口

| 页面 | 官方 CLI 的意图 | 注意事项 |
| --- | --- | --- |
| 网易云授权 | 获取二维码、检查授权状态 | 需要获批应用；未登录、等待扫码、授权成功和断开不能混用 |
| 我的网易云歌单 | 分别读取用户创建、用户收藏的歌单 | 两类结果可在界面合并，保留分类来源；不能读取另一会话的私有列表 |
| 推荐歌单 | 读取雷达歌单 | 这是歌单集合，不是日推单曲。没有获批时不以示例替代 |
| 每日推荐 | 读取当日的单曲列表 | 与推荐歌单独立；不以平台搜索结果冒充日推 |
| 歌单详情 / 搜索 | 读取已授权歌单曲目、按关键词查歌 |目录权限不等于播流权限，也不自动解除会员、版权或地区限制 |

官方发布：[网易云音乐 CLI 包](https://www.npmjs.com/package/@music163/ncm-cli)；命令及接入依赖：[官方 CLI 说明](https://github.com/NetEase/skills/blob/master/netease-music-cli/SKILL.md)。本次确认的 CLI 版本为 **0.1.7**。真实账户上还需验证该项目核准的权限组、扫码状态、歌单结构以及地区差异；本次没有登录个人账号或拿公共 Cookie 代测。

对间奏的建议：走**官方二维码 + 自有连接服务**。服务把开发者签名和用户会话隔开，应用取最小所需数据；手机只保留间奏自己的会话凭据。这比把通用代理或网页登录 Cookie 放进 APK 更适合长期维护。

## 2. YouTube：音轨为什么能分出来，为什么不能等同于官方支持

### 三种技术情形

1. **平台播放器同时取多路媒体。** 对部分视频，视频轨和音频轨是独立的媒体数据；播放时由播放器同步。YouTube 的[技术案例](https://developers.google.com/media/pdf/Youtube-HTML5-VP9-Case-Study.pdf)说明其自适应传输采用 MPEG-DASH；[yt-dlp 维护者的 FAQ](https://github.com/yt-dlp/yt-dlp/wiki/FAQ)明确提到该站有分开的音视频格式。在能够合法取得独立音轨的前提下，音频可以直接播放或封装，不用先下载并重编码整个视频。若拿到的是已授权本地视频，也可拆出其中的音轨。
2. **官方接口的用途不同。** [搜索 API](https://developers.google.com/youtube/data/reference/rest/v3/search/list)返回视频 ID 和元数据，可以筛选允许嵌入的视频，不提供供间奏原生音频播放器使用的音轨地址。官方 [IFrame Player API](https://developers.google.com/youtube/iframe_api_reference)支持应用内可见视频。根据[官方最低要求](https://developers.google.com/youtube/terms/required-minimum-functionality)，Android WebView 需要传递实际应用标识，播放器不得被遮盖，视区至少为 200 × 200。
3. **能发现音轨不等于获准访问。** [开发者政策](https://developers.google.com/youtube/terms/developer-policies)禁止通过 API 客户端分离音视频和用隐藏播放器后台播放；[服务条款](https://www.youtube.com/t/terms)也分别规定自动访问、下载和复制限制。一个视频能看、甚至作品允许再利用，不代表网站允许任意自动取流。相反，作者用 [YouTube Studio](https://support.google.com/youtube/answer/56100) 下载自己上传的文件，或作者/权利人从自己控制的渠道直接提供已授权音频，再导入间奏，是不同的路径。

### 一手 GitHub 对照

版本和日期为 GitHub 公开 releases 最新正式版（UTC）；仓库活动是维护信号，不代表间奏验证过实时取流。

| 项目 | 做什么 | Android / Go 成本；许可证；维护 |
| --- | --- | --- |
| [yt-dlp](https://github.com/yt-dlp/yt-dlp) | 命令行工具，识别并选择仅含音频的格式；对已有媒体的转封装/转码由独立工具处理 | Python，不是 Android SDK，不适合直接塞进精简的 Go APK。源项目 Unlicense，打包依赖另有许可。[2026.12.12](https://github.com/yt-dlp/yt-dlp/releases/tag/2026.12.12) 于 12/13 发布 |
| [kkdai/youtube](https://github.com/kkdai/youtube) | Go 独立库，发布记录包含音轨支持；项目自称面向 CC0 内容 | MIT，需 Go 1.26+，间奏的 Go 1.27.5 满足。语言上最接近 NSGo，构建容易不代表在真机上稳定取流。[v2.10.8](https://github.com/kkdai/youtube/releases/tag/v2.10.8) 于 11/8 发布 |
| [NewPipe Extractor](https://github.com/TeamNewPipe/NewPipeExtractor) | NewPipe 的 Java 提取核心，可独立使用；仓库公开了音轨模型和修复记录 | 是 Android 侧的真实先例。间奏需额外 Java/AAR 桥接；项目 README 要求 minSdk < 33 的项目启用相应 desugaring。GPL-3.0-or-later，分发前要审其许可证义务。[v0.27.1](https://github.com/TeamNewPipe/NewPipeExtractor/releases/tag/v0.27.1) 于 11/10 发布，12/15 仓库仍有活动 |
| [YouTube.js](https://github.com/LuanRT/YouTube.js) | JavaScript 客户端，对接 YouTube 的内部 InnerTube 接口，而非公共 Data API | MIT；需 JS 运行环境或服务器组件，不是 Go 原生 SDK。[v18.3.0](https://github.com/LuanRT/YouTube.js/releases/tag/v18.3.0) 于 10/23 发布，12/16 仓库仍有活动。以它为依赖之一的 Cobalt [公开故障记录](https://github.com/imputnet/cobalt/issues/1475)出现过因平台端改动导致的 403 |

**工程结论：** NSGo 不是障碍。如果只比较适配成本，纯 Go 库最贴近 Android 端的现有实现，yt-dlp 更像服务端或独立工具，NewPipe 需要原生桥接，YouTube.js 需要独立 JS 环境。但上面所有许可证都授权对应软件代码，而不授予间奏获取任意 YouTube 作品音轨的权利，也不授权用它们越过访问控制。此次未通过这些项目下载真实 YouTube 视频或测试受限内容，不把仓库自述当成真实联网验收。

## 3. B 站：搜索入口与官方嵌入

- [哔哩哔哩开放平台](https://open.bilibili.com/doc/)列出了开放能力和视频稿件管理。没有在该公开目录核实到面向间奏的全站视频搜索 API 或授权纯音频流，不由客户端私有接口反推产品权限。
- [官方站外播放器说明](https://player.bilibili.com/)给出了使用 BV 编号的嵌入方式，也列出了多 P、封面和自动播放等选项。云端已确认官方文档示例的 HTML 返回 HTTP 200；这只证明播放器页面可访问，不代表某个视频已在 Android 真机播放。
- 可选落地是独立 WebView 中的官方搜索网页，再打开允许嵌入的视频。它不要求跳到原平台 App，但也不是间奏自己的结构化搜索 API，更不是纯音频备选。
- 对希望把 B 站作为纯音频源的素材：应由内容方提供受权的音频文件/端点，或提供可合法获得的视频文件再在本地提取。不接会绕开登录、地区、会员或平台保护的链路。

## 4. 交付与下一步验收

| 项目 | 已验证 | 尚未验证 / 不在此次实现 |
| --- | --- | --- |
| 本地音频 | 原创双轨 MP4 提取为 M4A，逐个压缩 AAC 样本一致，原文件不改；本地曲库存取测试 | Android 真机导入、锁屏、耳机和解码兼容 |
| 网易云 | 官方接入路径；程序侧两账户隔离、登出、CLI 响应解析测试 | 获批项目的真实扫码、牌照/权限组、个人歌单和推荐；网易云在线音频播放 |
| YouTube | 官方搜索请求形状、视频 ID 验证；官方政策及 GitHub 对照 | 项目 API Key 联网、供给地区与设备的真实嵌入；没有接入线上音轨提取 |
| B 站 | 官方播放器文档和样例 HTML；应用内站点入口与 BV 参数验证 | Android 真实内容播放、结构化全站搜索、线上音轨 |
