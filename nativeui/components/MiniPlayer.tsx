import { Canvas, Image, Text, View, cleanup, computed, createAnimatedValue, reduceMotion } from "nsgo";
import type { CompositeAnimation } from "nsgo";
import { action, nav, readPlayback, toggle } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import { Icon } from "../icons";
import { SPRINGS, springPop, springTo } from "../motion";
import { ash, colors, row } from "../tokens";

export function MiniPlayer(p: { s: nativeScreen; accent: string }) {
  const v = computed(() => readPlayback());
  const fraction = computed(() => (v().duration > 0 ? Math.min(1, Math.max(0, v().position / v().duration)) : 0));
  const cover = computed(() => v().track.cover || "");
  const playing = computed(() => !!v().playing);
  const loading = computed(() => !!v().loading);
  const title = computed(() => v().track.title || "暂无曲目");
  const subtitle = computed(() =>
    v().problem
      ? "播放失败 · 点开重试"
      : [loading() ? "正在加载" : v().playing ? "播放中" : "已暂停", v().track.artist].filter(Boolean).join(" · ")
  );
  const left = () => !!p.s.leftHand;
  const appear = createAnimatedValue(reduceMotion() ? 1 : 0);
  const appearRun = springTo(appear, 1, SPRINGS.card);
  const appearY = appear.interpolate({ inputRange: [0, 1], outputRange: [10, 0], extrapolate: "clamp" });
  const playScale = createAnimatedValue(1);
  let playAnim: CompositeAnimation | null = null;
  cleanup(() => {
    appearRun?.stop();
    playAnim?.stop();
  });

  return (
    <View
      style={{
        ...row,
        flexDirection: left() ? "row-reverse" : "row",
        marginHorizontal: 16,
        marginBottom: 8,
        paddingLeft: left() ? 8 : 12,
        paddingRight: left() ? 12 : 8,
        minHeight: 62,
        backgroundColor: "rgba(20,25,31,0.94)",
        borderWidth: 1,
        borderColor: "rgba(255,255,255,0.10)",
        borderRadius: 22,
        overflow: "hidden",
        gap: 2,
        opacity: appear,
        transform: [{ translateY: appearY }],
      }}
    >
      <View
        testID="mini-open"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel={"打开播放器：" + title()}
        onPress={() => nav("player")}
        style={{
          ...row,
          flexDirection: left() ? "row-reverse" : "row",
          justifyContent: "flex-start",
          flex: 1,
          minHeight: 54,
          gap: 12,
        }}
        pressedStyle={{ opacity: 0.78, transform: [{ scale: 0.985 }] }}
        focusVisibleStyle={{ borderWidth: 1, borderColor: p.accent }}
      >
        <View
          style={{
            backgroundColor: "rgba(123,181,183,0.12)",
            borderWidth: 1,
            borderColor: "rgba(123,181,183,0.22)",
            width: 42,
            height: 42,
            borderRadius: 13,
            overflow: "hidden",
            justifyContent: "center",
            alignItems: "center",
          }}
        >
          {cover() ? (
            <Image
              src={cover()}
              fadeDuration={180}
              style={{ position: "absolute", top: 0, left: 0, right: 0, bottom: 0, objectFit: "cover" }}
            />
          ) : (
            <Icon glyph={playing() ? "sound" : "album"} tint={p.accent} size={20} />
          )}
        </View>
        <View style={{ flex: 1, gap: 3 }}>
          <Text style={{ color: colors.paperBright, fontSize: 14.5, fontWeight: "600", numberOfLines: 1 }}>
            {title()}
          </Text>
          <Text style={{ color: ash, fontSize: 11.5, numberOfLines: 1 }}>{subtitle()}</Text>
        </View>
      </View>

      <View
        testID="mini-toggle"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel={playing() ? "暂停" : "播放"}
        onPress={() => {
          playAnim?.stop();
          playAnim = springPop(playScale, 0.86);
          toggle();
        }}
        style={{
          width: 42,
          height: 42,
          borderRadius: 21,
          backgroundColor: "rgba(255,255,255,0.06)",
          alignItems: "center",
          justifyContent: "center",
          transform: [{ scale: playScale }],
        }}
        pressedStyle={{ opacity: 0.76, transform: [{ scale: 0.9 }] }}
        focusVisibleStyle={{ borderWidth: 1, borderColor: p.accent }}
      >
        <Icon glyph="power" tint={colors.paperBright} size={18} fold={playing() ? 1 : 0} />
      </View>

      <View
        testID="mini-queue"
        role="button"
        accessible={true}
        focusable={true}
        accessibilityLabel={"播放队列，" + p.s.queueSize + " 首"}
        onPress={() => action("open-queue", "")}
        style={{ width: 42, height: 42, borderRadius: 21, alignItems: "center", justifyContent: "center" }}
        pressedStyle={{ opacity: 0.76, transform: [{ scale: 0.9 }] }}
        focusVisibleStyle={{ borderWidth: 1, borderColor: p.accent }}
      >
        <Icon glyph="queue" tint="#AEB4BC" size={19} />
      </View>

      <Canvas
        testID="mini-progress"
        style={{ position: "absolute", left: 18, right: 18, bottom: 0, height: 2, pointerEvents: "none" }}
        draw={(c, b) => {
          c.fillStyle = "rgba(255,255,255,0.08)";
          c.fillRect(0, 0, b.width, b.height);
          c.fillStyle = p.accent;
          c.fillRect(0, 0, b.width * fraction(), b.height);
        }}
      />
    </View>
  );
}
