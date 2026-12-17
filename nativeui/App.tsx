import {
  Animated, Canvas, Scroll, Text, View, cleanup, computed, effect, mount,
  lifecycle, reduceMotion, signal, untracked,
} from "nsgo";
import type { GestureResponderEvent, KeyEvent, Size, ViewStyle } from "nsgo";
import {
  like, next, openQueue, previous, readFrame, readSongs, seek, selectSong, toggle,
} from "interlude/player";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import { clamp, clipNeighbor, getSun, paintSun, skyHeight, skyWidth, sunProgress } from "./scene";

const paper = "#f6f1e7";
const cream = "#fff0d6";
const midnight = "#152332";
const ink = "#252c30";
const muted = "#685d50";
const rust = "#a44730";
const fill: ViewStyle = { position: "absolute", left: 0, right: 0, top: 0, bottom: 0 };
const row: ViewStyle = { flexDirection: "row", alignItems: "center", justifyContent: "space-between" };

function time(seconds: number) {
  const value = Math.max(0, Math.floor(seconds || 0));
  return String(Math.floor(value / 60)).padStart(2, "0") + ":" + String(value % 60).padStart(2, "0");
}

function IconButton(props: {
  id: string; label: string; glyph: Glyph; action: () => void;
  tint?: string; filled?: boolean; fold?: number; round?: boolean;
}) {
  const large = () => props.round === true;
  return <View testID={props.id} role="button" focusable={true} accessible={true}
    accessibilityLabel={props.label}
    accessibilityState={props.glyph === "heart" ? { pressed: !!props.filled } : undefined}
    onPress={props.action}
    style={{
      width: large() ? 66 : 48, height: large() ? 66 : 48,
      borderRadius: large() ? 33 : 24, backgroundColor: large() ? cream : "transparent",
      alignItems: "center", justifyContent: "center",
    }}
    pressedStyle={{ opacity: .73 }}
    focusVisibleStyle={{ borderWidth: 1, borderColor: "#cf9470" }}
  >
    <Icon glyph={props.glyph} tint={props.tint || cream} size={large() ? 29 : 23}
      filled={props.filled} fold={props.fold} />
  </View>;
}

function Player(props: { family: string }) {
  const frame = computed(() => readFrame());
  const playing = computed(() => !!frame().playing);
  const songs = readSongs();
  const song = () => songs.find(s => s.index === frame().index) || songs[0];
  const size = signal<Size>({ width: 390, height: 820 });
  const sliderWidth = signal(320);
  const preview = signal<number | null>(null);
  const sliding = signal({ amount: 0, direction: 1 });
  const phase = signal(0);
  const fold = signal(playing() ? 1 : 0);
  const elapsed = () => preview() === null ? frame().position : (preview() ?? 0) * frame().duration;
  const fraction = () => frame().duration > 0 ? clamp(elapsed() / frame().duration) : 0;
  let tween: ReturnType<typeof Animated.tween> | null = null;
  let transport: ReturnType<typeof Animated.tween> | null = null;
  let gesture: { id: number; index: number; mode: "sun" | "swipe" | "slider"; x: number; y: number; at: number } | null = null;

  // Audio position remains Go-owned; only visual wave motion uses this clock.
  effect(() => {
    if (!playing() || reduceMotion() || lifecycle() !== "active") return;
    const began = performance.now() - untracked(phase) * 1000;
    const tick = setInterval(() => phase.set((performance.now() - began) / 1000), 83);
    return () => clearInterval(tick);
  });
  effect(() => {
    const target = playing() ? 1 : 0;
    transport?.stop();
    transport = Animated.tween({ from: untracked(fold), toValue: target, duration: 250, easing: "easeInOut" }, fold.set);
    return () => transport?.stop();
  });
  cleanup(() => tween?.stop());

  function previewIndex(direction: number) {
    const at = songs.findIndex(s => s.index === frame().index);
    return songs[(at + direction + songs.length) % songs.length];
  }

  function switchTrack(direction: number, amount = 0, commit = true) {
    if (tween) return;
    if (reduceMotion()) {
      sliding.set({ amount: 0, direction });
      if (commit) (direction > 0 ? next : previous)();
      return;
    }
    const original = frame().index;
    const run = Animated.tween({
      from: amount, toValue: commit ? 1 : 0, duration: commit ? 280 : 220, easing: "easeOut",
    }, q => sliding.set({ amount: q, direction }));
    tween = run;
    run.finished.then(done => {
      if (!done || tween !== run) return;
      tween = null;
      if (commit && frame().index === original) (direction > 0 ? next : previous)();
      sliding.set({ amount: 0, direction });
    });
  }

  function coverDown(e: GestureResponderEvent) {
    if (tween || gesture) return;
    const s = size();
    const x = e.locationX / Math.max(1, s.width) * skyWidth;
    const y = e.locationY / Math.max(1, s.height) * skyHeight;
    const sun = getSun(fraction(), song().art);
    const hit = (x - sun.x) ** 2 + (y - sun.y) ** 2 <= (sun.r + 13) ** 2;
    gesture = { id: e.identifier, index: frame().index, mode: hit ? "sun" : "swipe", x: e.pageX, y: e.pageY, at: performance.now() };
    if (hit) preview.set(fraction());
  }

  function sliderDown(e: GestureResponderEvent) {
    if (tween || gesture) return;
    gesture = { id: e.identifier, index: frame().index, mode: "slider", x: e.pageX, y: e.pageY, at: performance.now() };
    gestureMove(e);
  }

  function gestureMove(e: GestureResponderEvent) {
    const g = gesture;
    if (!g || g.id !== e.identifier) return;
    switch (g.mode) {
    case "sun":
      preview.set(sunProgress(e.locationX / Math.max(1, size().width) * skyWidth)); break;
    case "slider":
      preview.set(clamp(e.locationX / Math.max(1, sliderWidth()))); break;
    case "swipe": {
      const dx = e.pageX - g.x;
      if (Math.abs(dx) < 6 || Math.abs(dx) <= Math.abs(e.pageY - g.y)) return;
      sliding.set({ amount: clamp(Math.abs(dx) / Math.min(275, size().width * .79)), direction: dx < 0 ? 1 : -1 });
    }
    }
  }

  function gestureEnd(e: GestureResponderEvent, cancelled: boolean) {
    const g = gesture;
    if (!g || g.id !== e.identifier) return;
    // Some platforms deliver their last coordinate first with the release.
    // Avoid snapping a simple tap on the edge of the sun to an unrelated time.
    if (!cancelled && (g.mode === "slider" || Math.abs(e.pageX - g.x) > 3)) gestureMove(e);
    gesture = null;
    const sameTrack = frame().index === g.index;
    if (g.mode !== "swipe") {
      const v = preview();
      if (!cancelled && sameTrack && v !== null) seek(v);
      preview.set(null);
    } else {
      const reveal = sliding();
      const flick = Math.abs(e.pageX - g.x) > 48 && performance.now() - g.at < 290;
      if (reveal.amount > 0) switchTrack(reveal.direction, reveal.amount, !cancelled && sameTrack && (reveal.amount > .43 || flick));
    }
  }

  function seekKey(e: KeyEvent) {
    const d = e.key === "ArrowRight" || e.key === "ArrowUp" ? 5 : e.key === "ArrowLeft" || e.key === "ArrowDown" ? -5 : 0;
    if (e.key === "Home" || e.key === "End") { seek(e.key === "Home" ? 0 : 1); return true; }
    if (d && frame().duration > 0) { seek(clamp((frame().position + d) / frame().duration)); return true; }
  }

  return <View testID="sun-player" style={{ flex: 1, backgroundColor: midnight }}
      onLayout={({ bounds }) => size.set(bounds.size)}>
    <Canvas testID="sun-landscape" style={{ ...fill, pointerEvents: "none" }} draw={(c, box) => {
      c.save(); c.scale(box.width / skyWidth, box.height / skyHeight);
      paintSun(c, fraction(), song().art, phase());
      const ease = sliding();
      if (ease.amount > 0) {
        c.save(); clipNeighbor(c, ease.amount, ease.direction);
        paintSun(c, 0, previewIndex(ease.direction).art, 0); c.restore();
      }
      c.restore();
    }} />
    <View testID="sun-scrub" style={{ position: "absolute", width: "100%", height: "58%", top: 0, cursor: "grab" }}
      onStartShouldSetResponder={() => gesture === null && tween === null}
      onResponderGrant={coverDown} onResponderMove={gestureMove}
      onResponderRelease={e => gestureEnd(e, false)} onResponderTerminate={e => gestureEnd(e, true)} />
    <View style={{ ...row, position: "absolute", top: "5%", left: "6%", right: "6%" }}>
      <IconButton id="sun-queue-open" label="收起播放器，打开歌单" glyph="down" action={() => openQueue(true)} />
      <View style={{ ...row, gap: 8, pointerEvents: "none" }}>
        <Icon glyph="sound" tint="#ffbc91" size={17} />
        <Text style={{ color: cream, letterSpacing: 1.8, fontSize: 13 }}>海岸来信</Text>
      </View>
      <IconButton id="sun-like" label={frame().liked ? "取消喜欢" : "喜欢此曲"} glyph="heart" action={like}
        filled={frame().liked} tint={frame().liked ? "#ffb58d" : cream} />
    </View>
    <View style={{ position: "absolute", left: "8.8%", right: "8.8%", bottom: "26.4%", gap: 7 }}>
      <Text testID="sun-title" role="header"
        style={{ fontFamily: props.family, color: cream, numberOfLines: 1, fontSize: Math.min(49, Math.max(27, size().width * .102)), letterSpacing: 1.2 }}>
        {song().title}
      </Text>
      <Text style={{ color: "#ede0cb", fontSize: 13 }}>{song().artist + "   ·   本地示例"}</Text>
    </View>
    <View style={{ position: "absolute", bottom: "16.2%", left: "8.8%", right: "8.8%" }}>
      <View testID="sun-seek" role="adjustable" focusable={true} accessible={true} accessibilityLabel="播放进度"
        accessibilityValue={{ min: 0, max: Math.round(frame().duration), now: Math.round(elapsed()), text: time(elapsed()) }}
        accessibilityActions={[{ name: "increment", label: "快进 5 秒" }, { name: "decrement", label: "后退 5 秒" }]}
        onAccessibilityAction={({ actionName }) => {
          if (actionName === "increment" || actionName === "decrement") seekKey({ key: actionName === "increment" ? "ArrowRight" : "ArrowLeft", code: "", repeat: false, modifiers: { control: false, alt: false, shift: false, platform: false } });
        }}
        onKeyDown={seekKey}
        onLayout={({ bounds }) => sliderWidth.set(bounds.size.width)}
        onStartShouldSetResponder={() => gesture === null && tween === null}
        onResponderGrant={sliderDown} onResponderMove={gestureMove}
        onResponderRelease={e => gestureEnd(e, false)} onResponderTerminate={e => gestureEnd(e, true)}
        style={{ height: 44, justifyContent: "center", cursor: "ew-resize" }}>
        <Canvas style={{ ...fill, pointerEvents: "none" }} draw={(c, box) => {
          const y = box.height / 2, px = fraction() * box.width;
          c.lineWidth = 2; c.lineCap = "round";
          c.strokeStyle = "#ffeed978"; c.beginPath(); c.moveTo(0, y); c.lineTo(box.width, y); c.stroke();
          c.strokeStyle = cream; c.beginPath(); c.moveTo(0, y); c.lineTo(px, y); c.stroke();
          c.fillStyle = cream; c.beginPath(); c.arc(px, y, preview() !== null ? 6.5 : 4.5, 0, Math.PI * 2); c.fill();
        }} />
        {preview() !== null && <View style={{
          position: "absolute", left: Math.max(0, Math.min(sliderWidth() - 48, fraction() * sliderWidth() - 24)),
          top: -13, width: 48, height: 24, justifyContent: "center", alignItems: "center", backgroundColor: cream,
          borderRadius: 4, pointerEvents: "none",
        }}><Text style={{ color: ink, fontFamily: "monospace", fontSize: 11 }}>{time(elapsed())}</Text></View>}
      </View>
      <View style={row}>
        <Text testID="sun-elapsed" style={{ color: cream, fontFamily: "monospace", fontSize: 12 }}>{time(elapsed())}</Text>
        <Text testID="sun-duration" style={{ color: cream, fontFamily: "monospace", fontSize: 12 }}>{time(frame().duration)}</Text>
      </View>
    </View>
    <View style={{ ...row, position: "absolute", left: "18%", right: "18%", bottom: "5.5%" }}>
      <IconButton id="sun-prev" label="上一首" glyph="backward" action={() => switchTrack(-1)} />
      <IconButton id="sun-play" label={frame().playing ? "暂停" : "播放"} glyph="power" fold={fold()} action={toggle} round={true} tint={midnight} />
      <IconButton id="sun-next" label="下一首" glyph="forward" action={() => switchTrack(1)} />
    </View>
    {!!frame().problem && <View style={{
      position: "absolute", top: "13%", alignSelf: "center", backgroundColor: "#243540", borderRadius: 5, padding: 8,
    }}>
      <Text testID="sun-error" role="alert" style={{ color: cream, fontSize: 12 }}>暂时无法播放这首示例</Text>
    </View>}
  </View>;
}

function Queue(props: { family: string }) {
  const songs = readSongs();
  const frame = computed(() => readFrame());
  const active = () => songs.find(s => s.index === frame().index) || songs[0];
  return <View testID="sun-queue" style={{ flex: 1, backgroundColor: paper, paddingHorizontal: "7.7%", paddingTop: 16, paddingBottom: 16 }}>
    <View style={{ ...row, minHeight: 48 }}>
      <Text style={{ color: rust, fontFamily: "monospace", letterSpacing: 1.1, fontSize: 10 }}>INTERLUDE / 01</Text>
      <IconButton id="sun-player-open" glyph="up" label="返回正在播放" action={() => openQueue(false)} tint={midnight} />
    </View>
    <Text role="header" style={{ fontFamily: props.family, color: ink, fontSize: 37, marginTop: 5, marginBottom: 13 }}>海岸来信</Text>
    <View style={{ width: "100%", height: 154, overflow: "hidden", borderRadius: 5, backgroundColor: midnight }}>
      <Canvas style={{ ...fill, pointerEvents: "none" }} draw={(c, box) => {
        const scale = Math.max(box.width / skyWidth, box.height / 395);
        const top = Math.max(0, 231 - box.height / (2 * scale));
        c.translate((box.width - skyWidth * scale) / 2, -top * scale);
        c.scale(scale, scale);
        paintSun(c, .36, 0, 0);
      }} />
      <View style={{ position: "absolute", left: 12, bottom: 10, paddingHorizontal: 7, paddingVertical: 4, borderRadius: 3, backgroundColor: "#132330d0" }}>
        <Text style={{ color: cream, fontSize: 10, fontFamily: "monospace", letterSpacing: .5 }}>COASTAL LETTERS / 08</Text>
      </View>
    </View>
    <View style={{ ...row, marginTop: 11, paddingVertical: 7, borderBottomWidth: 1, borderBottomColor: "#d8cfc0" }}>
      <Text style={{ color: muted, fontSize: 11 }}>逐日 · 内置原创试听</Text>
      <Text style={{ color: muted, fontSize: 11 }}>时长</Text>
    </View>
    <Scroll style={{ flex: 1 }}>
      {songs.map((s, i) => <View testID={"sun-track-" + s.index} role="button" focusable={true}
          accessibilityLabel={s.title + "，" + s.artist}
          onPress={() => selectSong(s.index)}
          pressedStyle={{ backgroundColor: "#e9e1d3" }}
          style={{ ...row, minHeight: 50, gap: 9, borderBottomWidth: 1, borderBottomColor: "#e0d7c8" }}>
        <Text style={{ color: muted, fontSize: 10, fontFamily: "monospace", width: 22 }}>{String(i + 1).padStart(2, "0")}</Text>
        <View style={{ flex: 1 }}>
          <Text style={{ color: s.index === frame().index ? rust : ink, fontSize: 14 }}>{s.title}</Text>
          <Text style={{ color: muted, fontSize: 10 }}>{s.artist}</Text>
        </View>
        <Text style={{ color: muted, fontSize: 10, fontFamily: "monospace" }}>{time(s.seconds)}</Text>
      </View>)}
    </Scroll>
    <View testID="sun-mini" role="button" focusable={true} onPress={() => openQueue(false)}
      accessibilityLabel={"打开正在播放：" + active().title}
      style={{ ...row, minHeight: 51, backgroundColor: midnight, borderRadius: 6, marginTop: 11, paddingHorizontal: 14 }}>
      <Text style={{ color: cream, fontSize: 13 }}>{active().title}</Text>
      <Text style={{ color: "#ead4ba", fontSize: 10 }}>{frame().playing ? "正在播放" : "已暂停"}</Text>
    </View>
  </View>;
}

function App() {
  const frame = computed(() => readFrame());
  return <View style={{ flex: 1, backgroundColor: midnight, alignItems: "center" }}>
    <View style={{ flex: 1, width: "100%", maxWidth: 520 }}>
      {frame().queue ? <Queue family={inkFamily} /> : <Player family={inkFamily} />}
    </View>
  </View>;
}
mount(App);
