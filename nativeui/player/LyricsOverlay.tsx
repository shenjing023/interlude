import { Canvas, Scroll, Text, View, cleanup, computed, createAnimatedValue, effect, safeAreaInsets, untracked } from "nsgo";
import type { AnimatedValue, CompositeAnimation, YNode } from "nsgo";
import { SPRINGS, springTo } from "../motion";
import { fill } from "../tokens";

export type LyricItem = { time: number; text: string } | string;

function LyricRow(p: {
  index: number;
  text: string;
  time: number;
  activeIdx: () => number;
  onMeasure: (i: number, y: number, h: number) => void;
  onTap: (i: number, time: number, isActive: boolean) => void;
}) {
  // Keep layout geometry constant and animate only GPU-composited scale + opacity
  // across 3 visual tiers so lyric transitions cause zero reflow and stay 60fps.
  const tier = computed(() => {
    const d = Math.abs(p.index - p.activeIdx());
    return d === 0 ? 0 : d === 1 ? 1 : 2;
  });
  const targetFor = (t: number) => (t === 0 ? 1 : t === 1 ? 0.42 : 0);
  const focus = createAnimatedValue(targetFor(untracked(tier)));
  const scale = focus.interpolate({ inputRange: [0, 0.42, 1], outputRange: [0.76, 0.84, 1], extrapolate: "clamp" });
  const opacity = focus.interpolate({ inputRange: [0, 0.42, 1], outputRange: [0.22, 0.48, 1], extrapolate: "clamp" });
  let run: CompositeAnimation | null = null;
  let lastTier = untracked(tier);

  effect(() => {
    const t = tier();
    if (t === lastTier) return;
    lastTier = t;
    run?.stop();
    run = springTo(focus, targetFor(t), SPRINGS.spatialPage);
  });

  cleanup(() => {
    run?.stop();
  });

  return (
    <View
      testID={"lyric-" + p.index}
      role="button"
      accessible={true}
      focusable={true}
      accessibilityLabel={p.text}
      onLayout={({ bounds }) => {
        const y = bounds?.origin?.y ?? 0;
        const h = bounds?.size?.height ?? 44;
        p.onMeasure(p.index, y, h);
      }}
      onPress={() => p.onTap(p.index, p.time, untracked(tier) === 0)}
      pressedStyle={{ opacity: 0.72 }}
      style={{
        alignSelf: "center",
        paddingHorizontal: 14,
        paddingVertical: 6,
        alignItems: "center",
        justifyContent: "center",
        opacity,
        transform: [{ scale }],
      }}
    >
      <Text
        style={{
          textAlign: "center",
          color: "#F6F4EC",
          fontSize: 21,
          fontWeight: "600",
          lineHeight: 30,
        }}
      >
        {p.text}
      </Text>
    </View>
  );
}

export function LyricsOverlay(p: {
  open: boolean;
  anim: AnimatedValue;
  height: number;
  lyrics: LyricItem[];
  loading?: boolean;
  activeIdx: () => number;
  onRef: (node: YNode | undefined) => void;
  onHeight: (h: number) => void;
  onMeasure: (i: number, y: number, h: number) => void;
  onTap: (i: number, time: number, isActive: boolean) => void;
  onClose: () => void;
}) {
  const insets = safeAreaInsets();
  const translateY = p.anim.interpolate({ inputRange: [0, 1], outputRange: [20, 0], extrapolate: "clamp" });
  const opacity = p.anim.interpolate({ inputRange: [0, 1], outputRange: [0, 1], extrapolate: "clamp" });

  return (
    <View
      testID={p.open ? "player-lyrics-stage" : undefined}
      role="button"
      accessible={p.open}
      accessibilityLabel="隐藏歌词"
      onPress={p.onClose}
      style={{
        position: "absolute",
        top: 0,
        left: 0,
        right: 0,
        bottom: 268 + insets().bottom,
        paddingTop: Math.max(44, insets().top + 8),
        opacity,
        transform: [{ translateY }],
        pointerEvents: p.open ? "auto" : "none",
      }}
    >
      <Canvas
        style={{ ...fill, pointerEvents: "none" }}
        draw={(c, b) => {
          const g = c.createLinearGradient(0, 0, 0, b.height);
          g.addColorStop(0, "rgba(11,13,15,0.78)");
          g.addColorStop(0.18, "rgba(11,13,15,0.58)");
          g.addColorStop(0.82, "rgba(11,13,15,0.64)");
          g.addColorStop(1, "rgba(11,13,15,0.94)");
          c.fillStyle = g;
          c.fillRect(0, 0, b.width, b.height);
        }}
      />
      {p.lyrics.length > 0 ? (
        <View
          style={{ flex: 1 }}
          onLayout={({ bounds }) => {
            if (bounds?.size?.height > 0) p.onHeight(bounds.size.height);
          }}
        >
          <Scroll ref={p.onRef} style={{ flex: 1 }}>
            <View
              onPress={p.onClose}
              style={{
                width: "100%",
                paddingHorizontal: 28,
                paddingVertical: Math.max(80, Math.floor(p.height * 0.42)),
                gap: 14,
                alignItems: "center",
              }}
            >
              {p.lyrics.map((line, i) => (
                <LyricRow
                  index={i}
                  text={typeof line === "string" ? line : line.text || ""}
                  time={typeof line === "string" ? -1 : line.time}
                  activeIdx={p.activeIdx}
                  onMeasure={p.onMeasure}
                  onTap={p.onTap}
                />
              ))}
            </View>
          </Scroll>
        </View>
      ) : (
        <View
          role="button"
          accessible={true}
          accessibilityLabel="隐藏歌词"
          onPress={p.onClose}
          style={{ flex: 1, justifyContent: "center", alignItems: "center", gap: 8 }}
        >
          <Text style={{ color: "rgba(242,240,232,0.68)", fontSize: 16, fontWeight: "600" }}>
            {p.loading ? "正在加载歌词…" : "暂无歌词"}
          </Text>
        </View>
      )}
    </View>
  );
}
