import { Animated, Canvas, Scroll, Text, View, cleanup, computed, effect, lifecycle, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import type { GestureResponderEvent, KeyEvent, Size, ViewStyle, YNode } from "nsgo";
import { action, back, nav, next, previous, readPlayback, seek, toggle } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import { clamp } from "./scene";
import { paintArtwork } from "./artwork";
import { mistToneFor, singleTheme } from "./themes";

const fill: ViewStyle = { position: "absolute", left: 0, right: 0, bottom: 0, top: 0 };
const row: ViewStyle = { flexDirection: "row", alignItems: "center", justifyContent: "space-between" };

function time(seconds: number) {
  const n = Math.max(0, Math.floor(seconds || 0));
  return String(Math.floor(n / 60)).padStart(2, "0") + ":" + String(n % 60).padStart(2, "0");
}

function DeckIconBtn(p: {
  id: string;
  label: string;
  glyph: Glyph;
  action: () => void;
  tint: string;
  size?: number;
}) {
  return (
    <View
      testID={"player-" + p.id}
      role="button"
      accessible={true}
      focusable={true}
      accessibilityLabel={p.label}
      onPress={p.action}
      style={{
        width: 52,
        height: 44,
        borderRadius: 22,
        justifyContent: "center",
        alignItems: "center",
      }}
      pressedStyle={{ opacity: 0.55, backgroundColor: "rgba(255,255,255,0.08)" }}
      focusVisibleStyle={{ borderWidth: 1, borderColor: p.tint }}
    >
      <Icon glyph={p.glyph} tint={p.tint} size={p.size ?? 21} />
    </View>
  );
}

export function NativePlayer(p: { theme: string; family: string; hasFeedback?: boolean; leftHand?: boolean }) {
  const v = computed(() => readPlayback());
  const insets = safeAreaInsets();
  const size = signal<Size>({ width: 390, height: 820 });
  const slider = signal(320);
  const preview = signal<number | null>(null);
  const reveal = signal({ amount: 0, dir: 1 });
  const phase = signal(0);
  const tapSpark = signal(0);
  const showLyrics = signal(false);

  const elapsed = () => (preview() === null ? v().position : (preview() ?? 0) * v().duration);
  const fraction = computed(() => (v().duration > 0 ? clamp(elapsed() / v().duration) : 0));
  const playing = computed(() => !!v().playing);
  const art = computed(() => v().track.art || 0);
  const tone = computed(() => mistToneFor(art()));
  const lyrics = computed(() => v().lyrics || []);
  const activeLyricIdx = computed(() => {
    const parts = lyrics();
    if (!parts.length) return -1;
    return Math.min(parts.length - 1, Math.floor(fraction() * parts.length));
  });

  let lyricPane: YNode | undefined;
  let lastLyricToggleAt = -1000;
  let gesture: { id: number; track: string; mode: "swipe" | "tap" | "slider"; x: number; y: number; at: number } | null = null;
  let slide: ReturnType<typeof Animated.tween> | null = null;
  let pulse: ReturnType<typeof Animated.tween> | null = null;

  function toggleLyricsView() {
    const now = performance.now();
    if (now - lastLyricToggleAt < 120) return;
    lastLyricToggleAt = now;
    showLyrics.set(!showLyrics());
  }

  effect(() => {
    if (!showLyrics()) return;
    const i = activeLyricIdx();
    if (i >= 0) lyricPane?.scrollTo({ y: Math.max(0, i * 64 - 80), animated: true });
  });

  effect(() => {
    if (!playing() || reduceMotion() || lifecycle() !== "active") return;
    const start = performance.now() - untracked(phase) * 1000;
    const tick = setInterval(() => phase.set((performance.now() - start) / 1000), 33);
    return () => clearInterval(tick);
  });

  cleanup(() => {
    slide?.stop();
    pulse?.stop();
  });

  function turn(dir: number, from = 0, commit = true) {
    if (slide) return;
    const switchNow = () => (dir > 0 ? next : previous)();
    if (reduceMotion()) {
      reveal.set({ amount: 0, dir });
      if (commit) switchNow();
      return;
    }
    const track = v().track.id;
    const a = Animated.tween({ from, toValue: commit ? 1 : 0, duration: commit ? 260 : 190, easing: "easeOut" }, (amount) =>
      reveal.set({ amount, dir })
    );
    slide = a;
    a.finished.then((ok) => {
      if (!ok || slide !== a) return;
      if (commit && v().track.id === track) switchNow();
      reveal.set({ amount: 0, dir });
      slide = null;
    });
  }

  function down(e: GestureResponderEvent, fromSlider = false) {
    if (gesture || slide) return;
    const mode = fromSlider ? "slider" : "tap";
    gesture = { id: e.identifier, track: v().track.id || "", mode, x: e.pageX, y: e.pageY, at: performance.now() };
    if (mode === "slider") move(e);
  }

  function move(e: GestureResponderEvent) {
    const g = gesture;
    if (!g || g.id !== e.identifier) return;
    if (g.mode === "slider") {
      preview.set(clamp(e.locationX / Math.max(1, slider())));
      return;
    }
    const dx = e.pageX - g.x;
    if (Math.abs(dx) > 8 && Math.abs(dx) > Math.abs(e.pageY - g.y)) {
      reveal.set({ amount: clamp(Math.abs(dx) / Math.min(255, size().width * 0.78)), dir: dx < 0 ? 1 : -1 });
    }
  }

  function end(e: GestureResponderEvent, cancelled = false) {
    const g = gesture;
    if (!g || g.id !== e.identifier) return;
    if (!cancelled && (g.mode === "slider" || Math.abs(e.pageX - g.x) > 3 || Math.abs(e.pageY - g.y) > 3)) move(e);
    gesture = null;
    const valid = !cancelled && (v().track.id || "") === g.track;
    if (g.mode === "slider") {
      const f = preview();
      if (valid && f !== null) seek(f);
      preview.set(null);
      return;
    }
    const r = reveal();
    const dx = e.pageX - g.x;
    if (r.amount > 0) {
      turn(r.dir, r.amount, valid && (r.amount > 0.4 || (Math.abs(dx) > 46 && performance.now() - g.at < 300)));
      return;
    }
    if (valid && g.mode === "tap") {
      toggleLyricsView();
    }
  }

  function key(e: KeyEvent) {
    const delta = e.key === "ArrowRight" || e.key === "ArrowUp" ? 5 : e.key === "ArrowLeft" || e.key === "ArrowDown" ? -5 : 0;
    if (delta && v().duration > 0) {
      seek(clamp((v().position + delta) / v().duration));
      return true;
    }
    if (e.key === "Home" || e.key === "End") {
      seek(e.key === "Home" ? 0 : 1);
      return true;
    }
  }

  return (
    <View testID="native-player" style={{ flex: 1, backgroundColor: singleTheme.bg }} onLayout={({ bounds }) => size.set(bounds.size)}>
      {/* Full-bleed Horizon Mist ambient canvas */}
      <Canvas
        testID="art-horizon"
        style={{ ...fill, pointerEvents: "none" }}
        draw={(c, b) => {
          const r = reveal();
          paintArtwork(c, b, {
            theme: "sun",
            p: fraction(),
            art: art(),
            phase: phase(),
            amount: r.amount,
            dir: r.dir,
            pulse: tapSpark(),
            playing: playing(),
          });
          const fade = c.createLinearGradient(0, b.height * 0.42, 0, b.height * 0.78);
          fade.addColorStop(0, "rgba(11,13,15,0)");
          fade.addColorStop(0.55, "rgba(11,13,15,0.68)");
          fade.addColorStop(1, "rgba(11,13,15,0.97)");
          c.fillStyle = fade;
          c.fillRect(0, b.height * 0.42, b.width, b.height * 0.58);
        }}
      />

      {/* Upper sky gesture zone: tap toggles inline lyrics, swipe horizontally changes track */}
      <View
        testID="player-cover"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel={showLyrics() ? "隐藏歌词" : "显示歌词"}
        onPress={toggleLyricsView}
        style={{ position: "absolute", left: 0, right: 0, top: 0, height: "54%", cursor: "pointer" }}
        onStartShouldSetResponder={() => gesture === null && slide === null}
        onResponderGrant={(e) => down(e)}
        onResponderMove={move}
        onResponderRelease={(e) => end(e)}
        onResponderTerminate={(e) => end(e, true)}
      />

      {/* Inline synchronized lyrics stage over upper canvas */}
      {showLyrics() && (
        <View
          testID="player-lyrics-stage"
          style={{
            position: "absolute",
            top: 0,
            left: 0,
            right: 0,
            bottom: 300 + insets().bottom,
            backgroundColor: "rgba(11,13,15,0.82)",
            paddingTop: Math.max(52, insets().top + 16),
            paddingHorizontal: 24,
            paddingBottom: 14,
            gap: 8,
          }}
        >
          {lyrics().length > 0 ? (
            <Scroll
              ref={(node) => { lyricPane = node; }}
              hideIndicator={true}
              showsVerticalScrollIndicator={false}
              showsHorizontalScrollIndicator={false}
              style={{ flex: 1 }}
              contentStyle={{ gap: 8, paddingVertical: 18 }}
            >
              {lyrics().map((line, i) => (
                <View
                  testID={"lyric-" + i}
                  role="button"
                  accessible={true}
                  focusable={true}
                  accessibilityLabel={line}
                  onPress={() => seek(i / lyrics().length)}
                  pressedStyle={{ opacity: 0.7 }}
                  style={{
                    minHeight: 54,
                    paddingVertical: 8,
                    paddingLeft: i === activeLyricIdx() ? 12 : 2,
                    borderLeftWidth: i === activeLyricIdx() ? 3 : 0,
                    borderLeftColor: tone().hex,
                    justifyContent: "center",
                  }}
                >
                  <Text
                    style={{
                      color: i === activeLyricIdx() ? "#F2F0E8" : "rgba(232,230,223,0.34)",
                      fontSize: i === activeLyricIdx() ? 22 : 15,
                      fontWeight: i === activeLyricIdx() ? "700" : "500",
                      lineHeight: i === activeLyricIdx() ? 31 : 23,
                    }}
                  >
                    {line}
                  </Text>
                </View>
              ))}
            </Scroll>
          ) : (
            <View
              role="button"
              accessible={true}
              accessibilityLabel="隐藏歌词"
              onPress={() => showLyrics.set(false)}
              style={{ flex: 1, justifyContent: "center", alignItems: "center" }}
            >
              <Text style={{ color: "rgba(232,230,223,0.48)", fontSize: 14 }}>这首歌暂时没有歌词</Text>
            </View>
          )}
          <View
            testID="player-lyrics-close"
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel="隐藏歌词"
            onPress={() => showLyrics.set(false)}
            pressedStyle={{ opacity: 0.45 }}
            style={{ height: 24, alignItems: "center", justifyContent: "center" }}
          >
            <View style={{ width: 34, height: 3.5, borderRadius: 2, backgroundColor: "rgba(232,230,223,0.22)" }} />
          </View>
        </View>
      )}

      {/* Lower One-Handed Control Deck: Title + Source Pill + Heart -> Horizon Wave -> 3-Button Transport -> Balanced 3-Icon Bar */}
      <View style={{ position: "absolute", left: 22, right: 22, bottom: Math.max(24, insets().bottom + 14), gap: 18 }}>
        {/* 1. Track Info + Source Pill + Like Heart */}
        <View style={{ ...row, flexDirection: p.leftHand ? "row-reverse" : "row", alignItems: "center", gap: 12 }}>
          <View style={{ flex: 1, gap: 6 }}>
            <Text
              testID="player-title"
              role="header"
              style={{
                fontFamily: p.family,
                color: "#F2F0E8",
                letterSpacing: 0.4,
                numberOfLines: 1,
                fontSize: Math.min(30, Math.max(24, size().width * 0.072)),
              }}
            >
              {v().track.title || "暂无曲目"}
            </Text>
            <View style={{ flexDirection: "row", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
              <Text testID="player-source-label" style={{ color: "#9AA0A8", fontSize: 13.5, numberOfLines: 1 }}>
                {v().track.artist || "未知歌手"}
              </Text>
              {!!v().track.note && (
                <View
                  style={{
                    paddingHorizontal: 8,
                    paddingVertical: 2.5,
                    borderRadius: 999,
                    backgroundColor: "rgba(255,255,255,0.07)",
                    borderWidth: 1,
                    borderColor: "rgba(255,255,255,0.09)",
                  }}
                >
                  <Text style={{ color: tone().hex, fontSize: 10.5, fontFamily: "monospace", letterSpacing: 0.4, numberOfLines: 1 }}>
                    {v().track.note}
                  </Text>
                </View>
              )}
            </View>
          </View>
          <View
            testID="player-like"
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel={v().track.liked ? "取消喜欢" : "喜欢此曲"}
            accessibilityState={{ pressed: !!v().track.liked }}
            onPress={() => action("now-like", "")}
            pressedStyle={{ opacity: 0.65 }}
            focusVisibleStyle={{ borderWidth: 1, borderColor: tone().hex }}
            style={{
              width: 44,
              height: 44,
              borderRadius: 22,
              backgroundColor: v().track.liked ? "rgba(123,181,183,0.14)" : "rgba(255,255,255,0.05)",
              borderWidth: 1,
              borderColor: v().track.liked ? "rgba(123,181,183,0.32)" : "rgba(255,255,255,0.08)",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Icon glyph="heart" size={20} tint={v().track.liked ? tone().hex : "#C6C8CE"} filled={!!v().track.liked} />
          </View>
        </View>

        {/* 2. Living Acoustic Horizon Progress Beam + Monospace Time Row */}
        <View style={{ gap: 2 }}>
          <View
            testID="player-seek"
            role="adjustable"
            focusable={true}
            accessible={true}
            accessibilityLabel="播放进度"
            accessibilityValue={{ min: 0, max: Math.round(v().duration), now: Math.round(elapsed()), text: time(elapsed()) }}
            accessibilityActions={[
              { name: "increment", label: "快进 5 秒" },
              { name: "decrement", label: "后退 5 秒" },
            ]}
            onAccessibilityAction={({ actionName }) => {
              if (v().duration > 0 && (actionName === "increment" || actionName === "decrement")) {
                seek(clamp((v().position + (actionName === "increment" ? 5 : -5)) / v().duration));
              }
            }}
            onKeyDown={key}
            onLayout={({ bounds }) => slider.set(bounds.size.width)}
            onStartShouldSetResponder={() => gesture === null && slide === null}
            onResponderGrant={(e) => down(e, true)}
            onResponderMove={move}
            onResponderRelease={(e) => end(e)}
            onResponderTerminate={(e) => end(e, true)}
            style={{ height: 40, justifyContent: "center", cursor: "ew-resize" }}
          >
            <Canvas
              style={{ ...fill, pointerEvents: "none" }}
              draw={(c, b) => {
                const w = b.width;
                const h = b.height;
                const mid = h / 2;
                const px = w * fraction();
                const t = playing() ? phase() * 2.2 : 0;
                const amp = playing() ? 6.2 : 0.6;
                const [r, g, bl] = tone().rgb;

                const glow = c.createLinearGradient(0, mid - 14, 0, mid + 14);
                glow.addColorStop(0, "rgba(0,0,0,0)");
                glow.addColorStop(0.5, `rgba(${r},${g},${bl},${playing() ? 0.3 : 0.1})`);
                glow.addColorStop(1, "rgba(0,0,0,0)");
                c.fillStyle = glow;
                c.fillRect(0, mid - 14, px, 28);

                c.beginPath();
                c.moveTo(px, mid);
                c.lineTo(w, mid);
                c.strokeStyle = "rgba(232,230,223,0.18)";
                c.lineWidth = 1.4;
                c.stroke();

                c.beginPath();
                for (let x = 0; x <= px; x += 2) {
                  const env = Math.sin((x / Math.max(1, px)) * Math.PI);
                  const y = mid + Math.sin(x * 0.08 + t) * amp * env + Math.cos(x * 0.17 - t * 1.3) * (amp * 0.36) * env;
                  if (x === 0) c.moveTo(x, y);
                  else c.lineTo(x, y);
                }
                c.strokeStyle = "#F2F0E8";
                c.lineWidth = 2;
                c.stroke();

                c.fillStyle = tone().hex;
                c.beginPath();
                c.arc(px, mid, preview() !== null ? 6.4 : 4.4, 0, Math.PI * 2);
                c.fill();
                c.fillStyle = "#FFFFFF";
                c.beginPath();
                c.arc(px, mid, 1.9, 0, Math.PI * 2);
                c.fill();
              }}
            />
            {preview() !== null && (
              <View
                style={{
                  position: "absolute",
                  left: Math.max(0, Math.min(slider() - 52, fraction() * slider() - 26)),
                  top: -18,
                  pointerEvents: "none",
                  width: 52,
                  height: 24,
                  borderRadius: 7,
                  alignItems: "center",
                  justifyContent: "center",
                  backgroundColor: "#F2F0E8",
                }}
              >
                <Text style={{ color: "#0B0D0F", fontSize: 10.5, fontWeight: "700", fontFamily: "monospace" }}>{time(elapsed())}</Text>
              </View>
            )}
          </View>
          <View style={row}>
            <Text testID="player-elapsed" style={{ color: "#9EA4AC", fontSize: 11, fontFamily: "monospace" }}>
              {time(elapsed())}
            </Text>
            <Text testID="player-duration" style={{ color: "#686E78", fontSize: 11, fontFamily: "monospace" }}>
              {time(v().duration)}
            </Text>
          </View>
        </View>

        {/* 3. Centered 3-Button Transport */}
        <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "center", gap: 36, paddingVertical: 2 }}>
          <View
            testID="player-prev"
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel="上一首"
            onPress={() => turn(-1)}
            pressedStyle={{ opacity: 0.55 }}
            focusVisibleStyle={{ borderWidth: 1, borderColor: tone().hex }}
            style={{ width: 52, height: 52, borderRadius: 26, justifyContent: "center", alignItems: "center" }}
          >
            <Icon glyph="backward" tint="#EAE8E1" size={26} />
          </View>

          <View
            testID="player-play"
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel={v().playing ? "暂停" : "播放"}
            onPress={() => {
              toggle();
              if (!reduceMotion()) {
                pulse?.stop();
                pulse = Animated.tween({ from: 1, toValue: 0, duration: 540, easing: "easeOut" }, tapSpark.set);
              }
            }}
            pressedStyle={{ opacity: 0.78 }}
            focusVisibleStyle={{ borderWidth: 2, borderColor: tone().hex }}
            style={{
              width: 68,
              height: 68,
              borderRadius: 34,
              backgroundColor: "#F2F0E8",
              justifyContent: "center",
              alignItems: "center",
            }}
          >
            <Icon glyph="power" size={28} tint="#0B0D0F" fold={playing() ? 1 : 0} />
          </View>

          <View
            testID="player-next"
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel="下一首"
            onPress={() => turn(1)}
            pressedStyle={{ opacity: 0.55 }}
            focusVisibleStyle={{ borderWidth: 1, borderColor: tone().hex }}
            style={{ width: 52, height: 52, borderRadius: 26, justifyContent: "center", alignItems: "center" }}
          >
            <Icon glyph="forward" tint="#EAE8E1" size={26} />
          </View>
        </View>

        {/* 4. Balanced 3-Column Borderless Bottom Icon Bar (Sources / Queue / Collapse) */}
        <View style={{ flexDirection: p.leftHand ? "row-reverse" : "row", alignItems: "center", justifyContent: "space-around", paddingTop: 2, paddingHorizontal: 10 }}>
          <DeckIconBtn id="sources" glyph="connect" label="播放来源" tint="#A8AEB6" action={() => action("now-source", "")} />
          <DeckIconBtn id="queue" glyph="queue" label="播放队列" tint="#A8AEB6" action={() => nav("queue")} />
          <DeckIconBtn id="back" glyph="down" label="收起播放页" tint={tone().hex} size={23} action={back} />
        </View>
      </View>

      {!!v().problem && (
        <View
          testID="player-retry"
          role="button"
          accessible={true}
          accessibilityLabel="播放失败，点此重试"
          focusable={true}
          onPress={() => action("retry-play", "")}
          style={{
            position: "absolute",
            top: Math.max(56, insets().top + 12),
            left: 22,
            right: 22,
            minHeight: 46,
            paddingHorizontal: 14,
            paddingVertical: 10,
            borderRadius: 16,
            borderWidth: 1,
            borderColor: "#63352F",
            justifyContent: "center",
            backgroundColor: "rgba(44,24,22,0.92)",
          }}
        >
          <Text role="alert" style={{ color: "#F6DDD6", fontSize: 13.5, fontWeight: "500", textAlign: "center" }}>
            无法播放 · 点此重试
          </Text>
        </View>
      )}
    </View>
  );
}
