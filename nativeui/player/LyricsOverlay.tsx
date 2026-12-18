import { Canvas, Scroll, Text, View, safeAreaInsets } from "nsgo";
import type { YNode } from "nsgo";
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
      onPress={() => p.onTap(p.index, p.time, p.activeIdx() === p.index)}
      pressedStyle={{ opacity: 0.7 }}
      style={{
        alignSelf: "center",
        paddingHorizontal: 12,
        paddingVertical: p.activeIdx() === p.index ? 6 : 4,
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      <Text
        style={{
          textAlign: "center",
          color:
            p.activeIdx() === p.index
              ? "#F6F4EC"
              : Math.abs(p.index - p.activeIdx()) === 1
                ? "rgba(232,230,223,0.48)"
                : "rgba(232,230,223,0.22)",
          fontSize: p.activeIdx() === p.index ? 22 : Math.abs(p.index - p.activeIdx()) === 1 ? 16 : 15,
          fontWeight: p.activeIdx() === p.index ? "700" : "500",
          lineHeight: p.activeIdx() === p.index ? 32 : 24,
        }}
      >
        {p.text}
      </Text>
    </View>
  );
}

export function LyricsOverlay(p: {
  open: boolean;
  progress: number;
  height: number;
  lyrics: LyricItem[];
  activeIdx: () => number;
  onRef: (node: YNode | undefined) => void;
  onHeight: (h: number) => void;
  onMeasure: (i: number, y: number, h: number) => void;
  onTap: (i: number, time: number, isActive: boolean) => void;
  onClose: () => void;
}) {
  const insets = safeAreaInsets();

  return (
    <View
      testID={p.open ? "player-lyrics-stage" : undefined}
      role="button"
      accessible={p.open}
      accessibilityLabel="隐藏歌词"
      onPress={p.onClose}
      style={{
        position: "absolute",
        top: Math.round((1 - p.progress) * 18),
        left: 0,
        right: 0,
        bottom: 268 + insets().bottom - Math.round((1 - p.progress) * 18),
        paddingTop: Math.max(44, insets().top + 8),
        opacity: p.progress,
        pointerEvents: p.open ? "auto" : "none",
      }}
    >
      <Canvas
        style={{ ...fill, pointerEvents: "none" }}
        draw={(c, b) => {
          const g = c.createLinearGradient(0, 0, 0, b.height);
          g.addColorStop(0, "rgba(11,13,15,0.88)");
          g.addColorStop(0.18, "rgba(11,13,15,0.74)");
          g.addColorStop(0.82, "rgba(11,13,15,0.78)");
          g.addColorStop(1, "rgba(11,13,15,0.97)");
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
          <Text style={{ color: "rgba(242,240,232,0.68)", fontSize: 16, fontWeight: "600" }}>暂无歌词</Text>
        </View>
      )}
    </View>
  );
}
