# Interlude · 架构与核心机制

本文档记录当前 0.8.x 原生版的模块边界、数据流与关键工程约束。

## 1. 整体分层

应用采用 **Go 业务核心 + NSGo TSX 原生界面** 的双层结构，不包含 WebView：

- **Go 核心层（根包 + `internal/`）**：负责音频播放控制（`controller`）、多音源聚合搜索与流解析、网易云登录态、音频 LRU 缓存、本地持久化，以及通过 `tsx.RegisterFunctions("interlude/full", ...)` 向 UI 暴露状态信号（`readScreen`、`readPlayback`）与动作入口。
- **NSGo TSX 原生 UI 层（`nativeui/`）**：基于响应式信号渲染原生控件与 `Canvas`，只处理展示、手势和纯前端动画；业务状态全部以 Go 层为唯一真相。

## 2. 多音源聚合与跨源兜底

- **统一注册表（`internal/source`）**：网易云、B 站、YouTube 实现统一的 `AudioSource` 接口，搜索时按请求代次（`searchEpoch`）防串页，确保慢响应不会覆盖新查询结果。
- **最高音质策略**：
  - 网易云优先请求 `jymaster` / 高解析度档位并解析实际码率与音质标签。
  - B 站使用 `fnval=4048` 请求 DASH 高码率音频轨（含 Hi-Res / Dolby 兼容回退）。
  - YouTube 通过 InnerTube 优先选取高码率 Opus / M4A 音频流。
- **VIP / 受限曲目自动兜底（`internal/source/fallback.go`）**：当网易云曲目无版权或返回试听片段时，自动按歌名与歌手在 B 站 / YouTube 检索并评分匹配完整版，匹配结果持久化到 `prefs.Fallbacks`；用户也可在歌曲「更多」菜单中手动指定或重置替代音源。

## 3. 本地持久化布局

所有数据均存放在 `cx.DataDir()` 下，按职责隔离，均采用临时文件 + `os.Rename` 原子写入：

| 文件 / 目录 | 内容 | 约束与策略 |
| :--- | :--- | :--- |
| `native-interlude.json` | 收藏列表、收藏曲目元数据、播放模式、左手模式、搜索历史、替代音源映射 | 经 `internal/state` 读写，硬上限 **32 KB（`MaxPrefs`）**，不放长队列快照 |
| `playback-session.json` | 上次播放曲目 ID、断点进度、队列标题与 ID 顺序、队列曲目元数据快照 | 独立存储（上限 512 KB，队列以当前曲目为中心最多留 200 首）；切歌/换队列/暂停/拖动/退出时立即保存，播放中每 8 秒节流保存 |
| `netease-session.json` | 网易云登录会话 | 与偏好和队列解耦 |
| `audio-cache/` | 已播放音频的本地文件缓存（带请求 Header） | 默认上限 **2 GB**，LRU 自动淘汰，设置页可一键清空 |

冷启动恢复规则：
- 启动时读取 `playback-session.json`，恢复上次曲目、进度与队列，保持**暂停态**且不发起网络请求。
- 若上次队列为「我喜欢的音乐」，启动时自动与最新收藏列表同步；若上次播放进度距离结尾不足 5 秒，自动归零。
- 首次点播放时优先命中 `audio-cache`，未命中再实时解析直链，加载完成后自动跳转到断点位置。

## 4. 动效与渲染体系

- **5×5 随机播放页动效**：`NativePlayer.tsx` 在每次切换新曲目（`track.id` 变化）时，在 `themes.ts` 的 5 种中心动效与 `PlayerControls.tsx` 的 5 种进度条动效之间独立真随机组合（带防连重），避免视觉疲劳。
- **GPU 弹簧动画与流畅进度条**：页面转场、弹窗、MiniPlayer 均基于 `nativeui/motion.ts` 的弹簧参数，仅驱动 `transform` / `opacity`；播放进度条结合 `requestAnimationFrame` 插值，在 60/120Hz 屏幕上保持平滑推进。
- **全系统字体**：UI 全部使用系统字体，不再内嵌自定义字体文件。
