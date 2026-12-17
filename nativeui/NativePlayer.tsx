import { Animated, Canvas, Text, View, cleanup, computed, effect, lifecycle, reduceMotion, signal, untracked } from "nsgo";
import type { GestureResponderEvent, KeyEvent, Size, ViewStyle } from "nsgo";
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

function Control(p: {
  id: string;
  label: string;
  glyph?: Glyph;
  word?: string;
  action: () => void;
  tint: string;
  selected?: boolean;
  pill?: boolean;
}) {
  return (
    <View
      testID={"player-" + p.id}
      role="button"
      accessible={true}
      focusable={true}
      accessibilityLabel={p.label}
      accessibilityState={p.glyph === "heart" ? { pressed: !!p.selected } : undefined}
      onPress={p.action}
      style={{
        flexDirection: "row",
        gap: 6,
        minWidth: p.word ? 52 : 42,
        height: p.pill ? 36 : 42,
        borderRadius: p.pill ? 18 : 21,
        justifyContent: "center",
        alignItems: "center",
        paddingHorizontal: p.pill ? 12 : p.word ? 8 : 0,
        backgroundColor: p.pill ? "rgba(19,22,26,0.72)" : "transparent",
        borderWidth: p.pill ? 1 : 0,
        borderColor: p.pill ? "#242A32" : "transparent",
      }}
      pressedStyle={{ opacity: 0.62 }}
      focusVisibleStyle={{ borderWidth: 1, borderColor: p.tint }}
    >
      {p.glyph && <Icon glyph={p.glyph} tint={p.tint} size={p.word ? 15 : 20} filled={p.selected} />}
      {!!p.word && <Text style={{ color: p.tint, fontSize: 12.5, fontWeight: "500", letterSpacing: 0.5 }}>{p.word}</Text>}
    </View>
  );
}

export function NativePlayer(p: { theme: string; family: string; hasFeedback?: boolean }) {
  const v = computed(() => readPlayback());
  const size = signal<Size>({ width: 390, height: 820 });
  const slider = signal(320);
  const preview = signal<number | null>(null);
  const reveal = signal({ amount: 0, dir: 1 });
  const phase = signal(0);
  const tapSpark = signal(0);

  const elapsed = () => (preview() === null ? v().position : (preview() ?? 0) * v().duration);
  const fraction = computed(() => (v().duration > 0 ? clamp(elapsed() / v().duration) : 0));
  const playing = computed(() => !!v().playing);
  const art = computed(() => v().track.art || 0);
  const tone = computed(() => mistToneFor(art()));
  const activeLyric = computed(() => {
    const parts = v().lyrics || [];
    if (!parts.length) return "轻点天空暂停 · 左右轻划切歌";
    const idx = Math.min(parts.length - 1, Math.floor(fraction() * parts.length));
    return parts[idx] || "";
  });

  let gesture: { id: number; track: string; mode: "swipe" | "tap" | "slider"; x: number; y: number; at: number } | null = null;
  let slide: ReturnType<typeof Animated.tween> | null = null;
  let pulse: ReturnType<typeof Animated.tween> | null = null;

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
      toggle();
      if (!reduceMotion()) {
        pulse?.stop();
        pulse = Animated.tween({ from: 1, toValue: 0, duration: 540, easing: "easeOut" }, tapSpark.set);
      }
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
        }}
      />

      {/* Full-sky tap (play/pause) & horizontal swipe (prev/next) zone */}
      <View
        testID="player-cover"
        style={{ position: "absolute", left: 0, right: 0, top: 0, height: "58%", cursor: "pointer" }}
        onStartShouldSetResponder={() => gesture === null && slide === null}
        onResponderGrant={(e) => down(e)}
        onResponderMove={move}
        onResponderRelease={(e) => end(e)}
        onResponderTerminate={(e) => end(e, true)}
      />

      {/* Top bar: aligned with bottom deck margins (24px), safe from status bar */}
      <View style={{ ...row, position: "absolute", top: 44, left: 24, right: 24 }}>
        <Control id="back" label="返回曲库" glyph="down" word="曲目" pill={true} action={back} tint="#D2CFC7" />
        <View style={{ ...row, gap: 6, opacity: p.hasFeedback ? 0 : 1 }}>
          <Control
            id="like"
            label={v().track.liked ? "取消喜欢" : "喜欢此曲"}
            glyph="heart"
            action={() => action("now-like", "")}
            selected={!!v().track.liked}
            tint={v().track.liked ? tone().hex : "#9EA4AC"}
          />
          <Control id="lyrics" label="歌词" word="歌词" pill={true} action={() => nav("lyrics")} tint="#D2CFC7" />
        </View>
      </View>

      {/* Whisper-quiet sky state hint below the mist window */}
      <View style={{ position: "absolute", top: "48.5%", left: 24, right: 24, alignItems: "center", pointerEvents: "none" }}>
        <Text style={{ color: "#E8E6DF", opacity: playing() ? 0.28 : 0.68, fontSize: 11.5, letterSpacing: 2.2 }}>
          {playing() ? "轻点天空暂停" : "已暂停 · 轻点天空继续"}
        </Text>
      </View>

      {/* Subtle left/right edge hit targets for one-tap track switching */}
      <View
        testID="player-prev"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel="上一首"
        onPress={() => turn(-1)}
        pressedStyle={{ opacity: 0.88 }}
        style={{ position: "absolute", left: 4, top: "30%", width: 44, height: 76, justifyContent: "center", alignItems: "center", opacity: 0.3 }}
      >
        <Icon glyph="left" tint="#E8E6DF" size={18} />
      </View>
      <View
        testID="player-next"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel="下一首"
        onPress={() => turn(1)}
        pressedStyle={{ opacity: 0.88 }}
        style={{ position: "absolute", right: 4, top: "30%", width: 44, height: 76, justifyContent: "center", alignItems: "center", opacity: 0.3 }}
      >
        <Icon glyph="right" tint="#E8E6DF" size={18} />
      </View>

      {/* Unified bottom flow deck: never overlaps across aspect ratios */}
      <View style={{ position: "absolute", left: 24, right: 24, bottom: 26, gap: 14 }}>
        {/* 1. Living Acoustic Horizon Progress Beam */}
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
          style={{ height: 46, justifyContent: "center", cursor: "ew-resize" }}
        >
          <Canvas
            style={{ ...fill, pointerEvents: "none" }}
            draw={(c, b) => {
              const w = b.width;
              const h = b.height;
              const mid = h / 2;
              const px = w * fraction();
              const t = playing() ? phase() * 2.2 : 0;
              const amp = playing() ? 6.8 : 0.7;
              const [r, g, bl] = tone().rgb;

              const glow = c.createLinearGradient(0, mid - 15, 0, mid + 15);
              glow.addColorStop(0, "rgba(0,0,0,0)");
              glow.addColorStop(0.5, `rgba(${r},${g},${bl},${playing() ? 0.28 : 0.1})`);
              glow.addColorStop(1, "rgba(0,0,0,0)");
              c.fillStyle = glow;
              c.fillRect(0, mid - 15, px, 30);

              c.beginPath();
              c.moveTo(px, mid);
              c.lineTo(w, mid);
              c.strokeStyle = "rgba(232,230,223,0.16)";
              c.lineWidth = 1.2;
              c.stroke();

              c.beginPath();
              for (let x = 0; x <= px; x += 2) {
                const env = Math.sin((x / Math.max(1, px)) * Math.PI);
                const y = mid + Math.sin(x * 0.08 + t) * amp * env + Math.cos(x * 0.17 - t * 1.3) * (amp * 0.38) * env;
                if (x === 0) c.moveTo(x, y);
                else c.lineTo(x, y);
              }
              c.strokeStyle = "#E8E6DF";
              c.lineWidth = 1.8;
              c.stroke();

              c.fillStyle = tone().hex;
              c.beginPath();
              c.arc(px, mid, preview() !== null ? 6.2 : 4.2, 0, Math.PI * 2);
              c.fill();
              c.fillStyle = "#FFFFFF";
              c.beginPath();
              c.arc(px, mid, 1.8, 0, Math.PI * 2);
              c.fill();
            }}
          />
          {preview() !== null && (
            <View
              style={{
                position: "absolute",
                left: Math.max(0, Math.min(slider() - 52, fraction() * slider() - 26)),
                top: -16,
                pointerEvents: "none",
                width: 52,
                height: 24,
                borderRadius: 7,
                alignItems: "center",
                justifyContent: "center",
                backgroundColor: "#E8E6DF",
              }}
            >
              <Text style={{ color: "#0B0D0F", fontSize: 10.5, fontWeight: "600", fontFamily: "monospace" }}>{time(elapsed())}</Text>
            </View>
          )}
        </View>

        {/* 2. Editorial Track Title + Artist/Source + Time */}
        <View style={{ ...row, alignItems: "flex-end", gap: 12, pointerEvents: "none" }}>
          <View style={{ flex: 1, gap: 5 }}>
            <Text
              testID="player-title"
              role="header"
              style={{
                fontFamily: p.family,
                color: "#E8E6DF",
                letterSpacing: 0.6,
                numberOfLines: 1,
                fontSize: Math.min(30, Math.max(23, size().width * 0.07)),
              }}
            >
              {v().track.title || "暂无曲目"}
            </Text>
            <Text testID="player-source-label" style={{ color: "#8A9099", fontSize: 12.5, numberOfLines: 1 }}>
              {[v().track.artist, v().track.note].filter(Boolean).join("  ·  ")}
            </Text>
          </View>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 4, paddingBottom: 2 }}>
            <Text testID="player-elapsed" style={{ color: "#B0B5BD", fontSize: 11.5, fontFamily: "monospace" }}>
              {time(elapsed())}
            </Text>
            <Text style={{ color: "#525861", fontSize: 11.5, fontFamily: "monospace" }}>/</Text>
            <Text testID="player-duration" style={{ color: "#6E747D", fontSize: 11.5, fontFamily: "monospace" }}>
              {time(v().duration)}
            </Text>
          </View>
        </View>

        {/* 3. Hairline Live Lyric Strip + Action Footer */}
        <View style={{ borderTopWidth: 1, borderTopColor: "#1B2026", paddingTop: 12, gap: 12 }}>
          <View
            role="button"
            accessible={true}
            focusable={true}
            accessibilityLabel="打开同步歌词"
            onPress={() => nav("lyrics")}
            pressedStyle={{ opacity: 0.65 }}
            style={{ minHeight: 28, justifyContent: "center" }}
          >
            <Text style={{ fontFamily: p.family, color: "#D6D2C7", fontSize: 14.5, lineHeight: 21, numberOfLines: 1 }}>{activeLyric()}</Text>
          </View>
          <View style={{ ...row, minHeight: 40 }}>
            <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
              <Control id="sources" glyph="connect" word="来源" label="播放来源" pill={true} tint="#9AA0A8" action={() => action("now-source", "")} />
              <Control id="queue" glyph="queue" word="队列" label="播放队列" pill={true} tint="#9AA0A8" action={() => nav("queue")} />
            </View>
            <View
              testID="player-play"
              role="button"
              accessible={true}
              focusable={true}
              accessibilityLabel={v().playing ? "暂停" : "播放"}
              onPress={toggle}
              pressedStyle={{ opacity: 0.68 }}
              focusVisibleStyle={{ borderWidth: 1, borderColor: tone().hex }}
              style={{
                flexDirection: "row",
                gap: 7,
                paddingHorizontal: 16,
                height: 38,
                borderRadius: 19,
                backgroundColor: playing() ? "#151A20" : tone().hex,
                borderWidth: 1,
                borderColor: playing() ? "#2A323B" : tone().hex,
                justifyContent: "center",
                alignItems: "center",
              }}
            >
              <Icon glyph="power" size={14} tint={playing() ? "#E8E6DF" : "#0B0D0F"} fold={playing() ? 1 : 0} />
              <Text style={{ color: playing() ? "#E8E6DF" : "#0B0D0F", fontSize: 12.5, fontWeight: "600", letterSpacing: 0.5 }}>
                {v().playing ? "暂停" : "播放"}
              </Text>
            </View>
          </View>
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
            top: 98,
            left: 24,
            right: 24,
            minHeight: 46,
            paddingHorizontal: 14,
            paddingVertical: 10,
            borderRadius: 14,
            borderWidth: 1,
            borderColor: "#63352F",
            justifyContent: "center",
            backgroundColor: "#2C1816",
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
