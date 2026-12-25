import { Animated, Canvas, Text, View, cleanup, computed, createAnimatedValue, effect, lifecycle, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import type { CompositeAnimation, GestureResponderEvent, KeyEvent, Size, YNode } from "nsgo";
import { action, next, previous, readPlayback, seek, toggle } from "interlude/full";
import { paintArtwork } from "./artwork";
import { CENTER_VARIANT_COUNT, PROGRESS_VARIANT_COUNT, clamp, mistToneFor, pickRandomVariant, singleTheme } from "./themes";
import { LyricsOverlay } from "./player/LyricsOverlay";
import { PlayerControls } from "./player/PlayerControls";
import { EFFECTS, SPRINGS, springTo, timingTo } from "./motion";
import { fill } from "./tokens";

export function NativePlayer(p: {
  theme: string;
  hasFeedback?: boolean;
  leftHand?: boolean;
  open?: boolean;
  onDragStart?: () => void;
  onDragMove?: (progress: number) => void;
  onDragEnd?: (dismiss: boolean) => void;
}) {
  const v = computed(() => readPlayback());
  const insets = safeAreaInsets();
  const size = signal<Size>({ width: 390, height: 820 });
  const slider = signal(320);
  const preview = signal<number | null>(null);
  const reveal = signal({ amount: 0, dir: 1 });
  const phase = signal(0);
  const tapSpark = signal(0);
  const centerVariant = signal(pickRandomVariant(CENTER_VARIANT_COUNT));
  const progressVariant = signal(pickRandomVariant(PROGRESS_VARIANT_COUNT));
  const showLyrics = signal(false);
  const lyricsMounted = signal(false);
  const lyricsAnim = createAnimatedValue(0);
  const lyricsHeight = signal(340);
  const externalOverlay = !!p.onDragMove;
  const enterAnim = createAnimatedValue(externalOverlay || reduceMotion() ? 1 : 0);
  const enterRun = externalOverlay ? null : springTo(enterAnim, 1, SPRINGS.spatialSheet);
  const enterY = enterAnim.interpolate({ inputRange: [0, 1], outputRange: [32, 0], extrapolate: "clamp" });
  const enterScale = enterAnim.interpolate({ inputRange: [0, 1], outputRange: [0.975, 1], extrapolate: "clamp" });
  const lyricsList = signal<Array<{ time: number; text: string }>>([]);
  const lineFrames = new Map<number, { y: number; h: number }>();

  const elapsed = () => (preview() === null ? v().position : (preview() ?? 0) * v().duration);
  const fraction = computed(() => (v().duration > 0 ? clamp(elapsed() / v().duration) : 0));
  const playing = computed(() => !!v().playing);
  const problem = computed(() => !!v().problem);
  const lyricsLoading = computed(() => !!v().lyricsLoading);
  const art = computed(() => v().track.art || 0);
  const tone = computed(() => mistToneFor(art()));
  const activeLyricIdx = computed(() => {
    const parts = lyricsList();
    if (!parts.length) return -1;
    const firstTime = parts[0]?.time;
    if (typeof firstTime !== "number" || firstTime < 0) {
      return Math.min(parts.length - 1, Math.floor(fraction() * parts.length));
    }
    const now = elapsed() + 0.12;
    let lo = 0;
    let hi = parts.length - 1;
    let idx = 0;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (parts[mid].time <= now) {
        idx = mid;
        lo = mid + 1;
      } else {
        hi = mid - 1;
      }
    }
    return idx;
  });

  let lyricPane: YNode | undefined;
  let lyricsSig = "";
  let lastMotionTrackId = untracked(v).track.id || "";
  let centeredOnOpen = false;
  let prevLyricsVisible = false;
  let gesture: { id: number; track: string; mode: "swipe" | "tap" | "slider" | "dismiss"; x: number; y: number; at: number } | null = null;
  let slide: ReturnType<typeof Animated.tween> | null = null;
  let pulse: ReturnType<typeof Animated.tween> | null = null;
  let lyricsRun: CompositeAnimation | null = null;
  let lyricsSeq = 0;

  // Re-roll center + progress motion independently on every new track (true random, anti-repeat)
  effect(() => {
    const id = v().track.id || "";
    if (!id || id === lastMotionTrackId) return;
    lastMotionTrackId = id;
    centerVariant.set(pickRandomVariant(CENTER_VARIANT_COUNT, untracked(centerVariant)));
    progressVariant.set(pickRandomVariant(PROGRESS_VARIANT_COUNT, untracked(progressVariant)));
  });

  function openLyricsView() {
    if (!showLyrics()) {
      showLyrics.set(true);
      if (untracked(lyricsList).length === 0 && !untracked(v).lyricsLoading) {
        action("load-lyrics", "");
      }
    }
  }

  function closeLyricsView() {
    if (showLyrics()) showLyrics.set(false);
  }

  function scrollToLyric(i: number, animated: boolean) {
    if (i < 0 || !lyricPane) return;
    const vh = Math.max(120, lyricsHeight());
    const f = lineFrames.get(i);
    const pad = Math.max(80, Math.floor(vh * 0.42));
    const target = f ? Math.max(0, f.y + f.h / 2 - vh / 2) : Math.max(0, pad + i * 48 - vh / 2);
    lyricPane.scrollTo({ y: target, animated });
  }

  function onMeasureLyric(i: number, y: number, h: number) {
    lineFrames.set(i, { y, h });
    if (untracked(showLyrics) && !centeredOnOpen && i === untracked(activeLyricIdx)) {
      centeredOnOpen = true;
      scrollToLyric(i, false);
    }
  }

  function onTapLyric(i: number, lineTime: number, isActive: boolean) {
    if (isActive) {
      closeLyricsView();
      return;
    }
    const dur = v().duration;
    const total = lyricsList().length;
    if (lineTime >= 0 && dur > 0) {
      seek(clamp(lineTime / dur));
    } else if (total > 0) {
      seek(i / total);
    }
  }

  effect(() => {
    const cur = v();
    const raw = cur.lyrics || [];
    const first = raw[0];
    const last = raw[raw.length - 1];
    const sig =
      (cur.track.id || "") +
      "|" +
      raw.length +
      "|" +
      (typeof first === "string" ? first : first?.text || "") +
      "|" +
      (typeof last === "string" ? last : last?.text || "");
    if (sig === lyricsSig) return;
    lyricsSig = sig;
    lineFrames.clear();
    centeredOnOpen = false;
    lyricsList.set(raw);
  });

  effect(() => {
    const open = showLyrics();
    const seq = ++lyricsSeq;
    lyricsRun?.stop();
    lyricsRun = null;
    if (reduceMotion()) {
      lyricsMounted.set(open);
      lyricsAnim.set(open ? 1 : 0);
      return;
    }
    if (open) {
      lyricsMounted.set(true);
      lyricsRun = springTo(lyricsAnim, 1, SPRINGS.spatialSheet);
      return;
    }
    if (!untracked(lyricsMounted)) return;
    lyricsRun = timingTo(lyricsAnim, 0, EFFECTS.default, (ok) => {
      if (ok && lyricsSeq === seq && !untracked(showLyrics)) {
        lyricsMounted.set(false);
      }
    });
  });

  effect(() => {
    const open = showLyrics();
    const i = activeLyricIdx();
    const justOpened = open && !prevLyricsVisible;
    prevLyricsVisible = open;
    if (!open || i < 0) {
      centeredOnOpen = false;
      return;
    }
    if (justOpened) {
      centeredOnOpen = false;
      if (lineFrames.has(i) && lyricPane) {
        scrollToLyric(i, false);
        centeredOnOpen = true;
        return;
      }
      const t = setTimeout(() => {
        scrollToLyric(untracked(activeLyricIdx), false);
        centeredOnOpen = true;
      }, 16);
      return () => clearTimeout(t);
    }
    scrollToLyric(i, true);
  });

  effect(() => {
    if (!playing() || reduceMotion() || lifecycle() !== "active") return;
    const start = performance.now() - untracked(phase) * 1000;
    const tick = setInterval(() => phase.set((performance.now() - start) / 1000), 33);
    return () => clearInterval(tick);
  });

  cleanup(() => {
    enterRun?.stop();
    slide?.stop();
    pulse?.stop();
    lyricsRun?.stop();
  });

  function turn(dir: number, from = 0, commit = true) {
    if (slide) return;
    const switchNow = () => (dir > 0 ? next : previous)();
    if (commit) {
      reveal.set({ amount: 0, dir });
      switchNow();
      return;
    }
    if (reduceMotion() || from <= 0.001) {
      reveal.set({ amount: 0, dir });
      return;
    }
    const a = Animated.tween({ from, toValue: 0, duration: 170, easing: "easeOut" }, (amount) =>
      reveal.set({ amount, dir })
    );
    slide = a;
    a.finished.then((ok) => {
      if (!ok || slide !== a) return;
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
    const dy = e.pageY - g.y;
    if (g.mode === "dismiss") {
      const h = Math.max(320, size().height);
      p.onDragMove?.(clamp(1 - Math.max(0, dy) / h));
      return;
    }
    if (g.mode === "tap" && !showLyrics() && p.onDragMove && dy > 10 && dy > Math.abs(dx) * 1.15) {
      g.mode = "dismiss";
      p.onDragStart?.();
      const h = Math.max(320, size().height);
      p.onDragMove(clamp(1 - Math.max(0, dy) / h));
      return;
    }
    if (Math.abs(dx) > 8 && Math.abs(dx) > Math.abs(dy)) {
      g.mode = "swipe";
      reveal.set({ amount: clamp(Math.abs(dx) / Math.min(255, size().width * 0.78)), dir: dx < 0 ? 1 : -1 });
    }
  }

  function end(e: GestureResponderEvent, cancelled = false) {
    const g = gesture;
    if (!g || g.id !== e.identifier) return;
    if (!cancelled && (g.mode === "slider" || Math.abs(e.pageX - g.x) > 3 || Math.abs(e.pageY - g.y) > 3)) move(e);
    gesture = null;
    if (g.mode === "dismiss") {
      const dy = Math.max(0, e.pageY - g.y);
      const dt = Math.max(1, performance.now() - g.at);
      const dismiss = !cancelled && (dy > size().height * 0.22 || (dy > 52 && dt < 280));
      p.onDragEnd?.(dismiss);
      return;
    }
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
      openLyricsView();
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

  function togglePlay() {
    toggle();
    if (!reduceMotion()) {
      pulse?.stop();
      pulse = Animated.tween({ from: 1, toValue: 0, duration: 540, easing: "easeOut" }, tapSpark.set);
    }
  }

  return (
    <View
      testID={p.open === false ? undefined : "native-player"}
      style={{
        flex: 1,
        backgroundColor: singleTheme.bg,
        opacity: enterAnim,
        transform: [{ translateY: enterY }, { scale: enterScale }],
      }}
      onLayout={({ bounds }) => size.set(bounds.size)}
    >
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
            variant: centerVariant(),
          });
          const fade = c.createLinearGradient(0, b.height * 0.42, 0, b.height * 0.78);
          fade.addColorStop(0, "rgba(11,13,15,0)");
          fade.addColorStop(0.55, "rgba(11,13,15,0.68)");
          fade.addColorStop(1, "rgba(11,13,15,0.97)");
          c.fillStyle = fade;
          c.fillRect(0, b.height * 0.42, b.width, b.height * 0.58);
        }}
      />

      {/* Upper sky gesture zone: tap opens inline lyrics, swipe horizontally changes track */}
      <View
        testID="player-cover"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel="显示歌词"
        onPress={openLyricsView}
        style={{ position: "absolute", left: 0, right: 0, top: 0, height: "54%", cursor: "pointer" }}
        onStartShouldSetResponder={() => gesture === null && slide === null}
        onResponderGrant={(e) => down(e)}
        onResponderMove={move}
        onResponderRelease={(e) => end(e)}
        onResponderTerminate={(e) => end(e, true)}
      />

      {/* Inline synchronized lyrics stage */}
      {lyricsMounted() && (
        <LyricsOverlay
          open={showLyrics()}
          anim={lyricsAnim}
          height={lyricsHeight()}
          lyrics={lyricsList()}
          loading={lyricsLoading()}
          activeIdx={activeLyricIdx}
          onRef={(node) => {
            lyricPane = node;
          }}
          onHeight={(h) => lyricsHeight.set(h)}
          onMeasure={onMeasureLyric}
          onTap={onTapLyric}
          onClose={closeLyricsView}
        />
      )}

      {/* Lower One-Handed Control Deck */}
      <PlayerControls
        v={v}
        leftHand={p.leftHand}
        width={() => size().width}
        onSliderWidth={(w) => slider.set(w)}
        preview={preview}
        elapsed={elapsed}
        fraction={fraction}
        playing={playing}
        phase={phase}
        tone={tone}
        art={art}
        progressVariant={progressVariant}
        lyricsOpen={showLyrics}
        canRespond={() => gesture === null && slide === null}
        onSeekGrant={(e) => down(e, true)}
        onSeekMove={move}
        onSeekEnd={end}
        onKeyDown={key}
        onPrev={() => turn(-1)}
        onNext={() => turn(1)}
        onTogglePlay={togglePlay}
      />

      {problem() && (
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
            {v().problem ? v().problem + " · 点此重试" : "无法播放 · 点此重试"}
          </Text>
        </View>
      )}
    </View>
  );
}
