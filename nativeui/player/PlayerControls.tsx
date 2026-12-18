import { Canvas, Text, View, safeAreaInsets } from "nsgo";
import type { GestureResponderEvent, KeyEvent } from "nsgo";
import { action, seek } from "interlude/full";
import type { nativePlayback } from "interlude/full";
import { Icon } from "../icons";
import type { Glyph } from "../icons";
import { clamp } from "../themes";
import { colors, fill, formatTime, row } from "../tokens";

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
        width: 44,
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

export function PlayerControls(p: {
  v: () => nativePlayback;
  family: string;
  leftHand?: boolean;
  width: () => number;
  slider: () => number;
  onSliderWidth: (w: number) => void;
  preview: () => number | null;
  elapsed: () => number;
  fraction: () => number;
  playing: () => boolean;
  phase: () => number;
  tone: () => { hex: string; rgb: [number, number, number] };
  canRespond: () => boolean;
  onSeekGrant: (e: GestureResponderEvent) => void;
  onSeekMove: (e: GestureResponderEvent) => void;
  onSeekEnd: (e: GestureResponderEvent, cancelled?: boolean) => void;
  onKeyDown: (e: KeyEvent) => boolean | void;
  onPrev: () => void;
  onNext: () => void;
  onTogglePlay: () => void;
}) {
  const insets = safeAreaInsets();

  return (
    <View style={{ position: "absolute", left: 22, right: 22, bottom: Math.max(24, insets().bottom + 14), gap: 18 }}>
      {/* 1. Track Info + Source Pill + Like Heart */}
      <View style={{ ...row, flexDirection: p.leftHand ? "row-reverse" : "row", alignItems: "center", gap: 12 }}>
        <View style={{ flex: 1, gap: 6 }}>
          <Text
            testID="player-title"
            role="header"
            style={{
              fontFamily: p.family,
              color: colors.paperBright,
              letterSpacing: 0.4,
              numberOfLines: 1,
              fontSize: Math.min(30, Math.max(24, p.width() * 0.072)),
            }}
          >
            {p.v().track.title || "暂无曲目"}
          </Text>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
            <Text testID="player-source-label" style={{ color: "#9AA0A8", fontSize: 13.5, numberOfLines: 1 }}>
              {p.v().track.artist || "未知歌手"}
            </Text>
            {!!p.v().track.vip && (
              <View
                style={{
                  paddingHorizontal: 6.5,
                  paddingVertical: 2,
                  borderRadius: 6,
                  backgroundColor: colors.vipBg,
                  borderWidth: 1,
                  borderColor: colors.vipBorder,
                }}
              >
                <Text style={{ color: colors.vipFg, fontSize: 10, fontWeight: "700", fontFamily: "monospace", letterSpacing: 0.6 }}>
                  VIP
                </Text>
              </View>
            )}
            {!!p.v().track.note && (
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
                <Text style={{ color: p.tone().hex, fontSize: 10.5, fontFamily: "monospace", letterSpacing: 0.4, numberOfLines: 1 }}>
                  {p.v().track.note}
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
          accessibilityLabel={p.v().track.liked ? "取消喜欢" : "喜欢此曲"}
          accessibilityState={{ pressed: !!p.v().track.liked }}
          onPress={() => action("now-like", "")}
          pressedStyle={{ opacity: 0.65 }}
          focusVisibleStyle={{ borderWidth: 1, borderColor: p.tone().hex }}
          style={{
            width: 44,
            height: 44,
            borderRadius: 22,
            backgroundColor: p.v().track.liked ? colors.accentTint : "rgba(255,255,255,0.05)",
            borderWidth: 1,
            borderColor: p.v().track.liked ? colors.accentBorder : colors.edge,
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <Icon glyph="heart" size={20} tint={p.v().track.liked ? p.tone().hex : "#C6C8CE"} filled={!!p.v().track.liked} />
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
          accessibilityValue={{ min: 0, max: Math.round(p.v().duration), now: Math.round(p.elapsed()), text: formatTime(p.elapsed()) }}
          accessibilityActions={[
            { name: "increment", label: "快进 5 秒" },
            { name: "decrement", label: "后退 5 秒" },
          ]}
          onAccessibilityAction={({ actionName }) => {
            if (p.v().duration > 0 && (actionName === "increment" || actionName === "decrement")) {
              seek(clamp((p.v().position + (actionName === "increment" ? 5 : -5)) / p.v().duration));
            }
          }}
          onKeyDown={p.onKeyDown}
          onLayout={({ bounds }) => p.onSliderWidth(bounds.size.width)}
          onStartShouldSetResponder={p.canRespond}
          onResponderGrant={p.onSeekGrant}
          onResponderMove={p.onSeekMove}
          onResponderRelease={(e) => p.onSeekEnd(e)}
          onResponderTerminate={(e) => p.onSeekEnd(e, true)}
          style={{ height: 40, justifyContent: "center", cursor: "ew-resize" }}
        >
          <Canvas
            style={{ ...fill, pointerEvents: "none" }}
            draw={(c, b) => {
              const w = b.width;
              const h = b.height;
              const mid = h / 2;
              const px = w * p.fraction();
              const t = p.playing() ? p.phase() * 2.2 : 0;
              const amp = p.playing() ? 6.2 : 0.6;
              const [r, g, bl] = p.tone().rgb;

              const glow = c.createLinearGradient(0, mid - 14, 0, mid + 14);
              glow.addColorStop(0, "rgba(0,0,0,0)");
              glow.addColorStop(0.5, `rgba(${r},${g},${bl},${p.playing() ? 0.3 : 0.1})`);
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
              c.strokeStyle = colors.paperBright;
              c.lineWidth = 2;
              c.stroke();

              c.fillStyle = p.tone().hex;
              c.beginPath();
              c.arc(px, mid, p.preview() !== null ? 6.4 : 4.4, 0, Math.PI * 2);
              c.fill();
              c.fillStyle = "#FFFFFF";
              c.beginPath();
              c.arc(px, mid, 1.9, 0, Math.PI * 2);
              c.fill();
            }}
          />
          {p.preview() !== null && (
            <View
              style={{
                position: "absolute",
                left: Math.max(0, Math.min(p.slider() - 52, p.fraction() * p.slider() - 26)),
                top: -18,
                pointerEvents: "none",
                width: 52,
                height: 24,
                borderRadius: 7,
                alignItems: "center",
                justifyContent: "center",
                backgroundColor: colors.paperBright,
              }}
            >
              <Text style={{ color: colors.bg, fontSize: 10.5, fontWeight: "700", fontFamily: "monospace" }}>
                {formatTime(p.elapsed())}
              </Text>
            </View>
          )}
        </View>
        <View style={row}>
          <Text testID="player-elapsed" style={{ color: "#9EA4AC", fontSize: 11, fontFamily: "monospace" }}>
            {formatTime(p.elapsed())}
          </Text>
          <Text testID="player-duration" style={{ color: "#686E78", fontSize: 11, fontFamily: "monospace" }}>
            {formatTime(p.v().duration)}
          </Text>
        </View>
      </View>

      {/* 3. Balanced 5-Button Transport (Mode / Prev / Play / Next / Queue) */}
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: 4 }}>
        <DeckIconBtn
          id="mode"
          glyph={p.v().playMode === "single" ? "repeat-one" : p.v().playMode === "shuffle" ? "shuffle" : "repeat"}
          label={p.v().playMode === "single" ? "单曲循环" : p.v().playMode === "shuffle" ? "随机播放" : "循环播放"}
          tint={p.v().playMode === "single" || p.v().playMode === "shuffle" ? p.tone().hex : "#A8AEB6"}
          size={21}
          action={() => action("play-mode", "")}
        />

        <View
          testID="player-prev"
          role="button"
          accessible={true}
          focusable={true}
          accessibilityLabel="上一首"
          onPress={p.onPrev}
          pressedStyle={{ opacity: 0.55 }}
          focusVisibleStyle={{ borderWidth: 1, borderColor: p.tone().hex }}
          style={{ width: 48, height: 48, borderRadius: 24, justifyContent: "center", alignItems: "center" }}
        >
          <Icon glyph="backward" tint="#EAE8E1" size={26} />
        </View>

        <View
          testID="player-play"
          role="button"
          accessible={true}
          focusable={true}
          accessibilityLabel={p.v().playing ? "暂停" : "播放"}
          onPress={p.onTogglePlay}
          pressedStyle={{ opacity: 0.78 }}
          focusVisibleStyle={{ borderWidth: 2, borderColor: p.tone().hex }}
          style={{
            width: 68,
            height: 68,
            borderRadius: 34,
            backgroundColor: colors.paperBright,
            justifyContent: "center",
            alignItems: "center",
          }}
        >
          <Icon glyph="power" size={28} tint={colors.bg} fold={p.playing() ? 1 : 0} />
        </View>

        <View
          testID="player-next"
          role="button"
          accessible={true}
          focusable={true}
          accessibilityLabel="下一首"
          onPress={p.onNext}
          pressedStyle={{ opacity: 0.55 }}
          focusVisibleStyle={{ borderWidth: 1, borderColor: p.tone().hex }}
          style={{ width: 48, height: 48, borderRadius: 24, justifyContent: "center", alignItems: "center" }}
        >
          <Icon glyph="forward" tint="#EAE8E1" size={26} />
        </View>

        <DeckIconBtn id="queue" glyph="queue" label="播放队列" tint="#A8AEB6" size={21} action={() => action("open-queue", "")} />
      </View>
    </View>
  );
}
