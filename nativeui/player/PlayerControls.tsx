import { Canvas, Text, View, cleanup, computed, createAnimatedValue, effect, lifecycle, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import type { CompositeAnimation, GestureResponderEvent, KeyEvent } from "nsgo";
import { action, seek } from "interlude/full";
import type { nativePlayback } from "interlude/full";
import { Icon } from "../icons";
import type { Glyph } from "../icons";
import { springPop } from "../motion";
import { PROGRESS_VARIANT_COUNT, clamp } from "../themes";
import { colors, fill, formatTime, row } from "../tokens";
import { buildWaveEnvelope, paintProgressBeam } from "./progressPainters";
import type { Spark } from "./progressPainters";

const TAU = Math.PI * 2;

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
      pressedStyle={{ opacity: 0.65, backgroundColor: "rgba(255,255,255,0.08)", transform: [{ scale: 0.88 }] }}
      focusVisibleStyle={{ borderWidth: 1, borderColor: p.tint }}
    >
      <Icon glyph={p.glyph} tint={p.tint} size={p.size ?? 21} />
    </View>
  );
}

export function PlayerControls(p: {
  v: () => nativePlayback;
  leftHand?: boolean;
  width: () => number;
  onSliderWidth: (w: number) => void;
  preview: () => number | null;
  elapsed: () => number;
  fraction: () => number;
  playing: () => boolean;
  phase: () => number;
  tone: () => { hex: string; rgb: [number, number, number] };
  art?: () => number;
  progressVariant?: () => number;
  lyricsOpen?: () => boolean;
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
  const title = computed(() => p.v().track.title || "暂无曲目");
  const artist = computed(() => p.v().track.artist || "未知歌手");
  const vip = computed(() => !!p.v().track.vip);
  const note = computed(() => p.v().track.note || "");
  const liked = computed(() => !!p.v().track.liked);
  const loading = computed(() => !!p.v().loading);
  const duration = computed(() => p.v().duration);
  const playMode = computed(() => p.v().playMode || "");
  const trackId = computed(() => p.v().track.id || "");
  const position = computed(() => p.v().position);
  const likeScale = createAnimatedValue(1);
  const playScale = createAnimatedValue(1);
  let likeAnim: CompositeAnimation | null = null;
  let playAnim: CompositeAnimation | null = null;
  let prevLiked = liked();
  effect(() => {
    const now = liked();
    if (now && !prevLiked) {
      likeAnim?.stop();
      likeAnim = springPop(likeScale, 1.26);
    }
    prevLiked = now;
  });

  // 60/120fps display-link physics isolated to the 40px progress Canvas
  const beamTick = signal(0);
  let anchorPos = position();
  let anchorAt = performance.now();
  let lastTrackId = trackId();
  let clockAdvancing = anchorPos > 0.05;
  let lastPreview: number | null = null;
  let displayFrac = p.fraction();
  let playBlend = p.playing() && clockAdvancing && !reduceMotion() ? 1 : 0;
  let dragBlend = 0;
  let simTime = 0;
  let spinAngle = 0;
  let canvasW = 320;
  let sparkAcc = 0;
  const sparks: Spark[] = [];
  let waveSeed = -1;
  let waveBars: number[] = buildWaveEnvelope(0);
  let rafId = 0;
  let lastFrameAt = 0;

  function activeVariant(): number {
    const raw = p.progressVariant ? p.progressVariant() : 0;
    return ((Math.floor(raw || 0) % PROGRESS_VARIANT_COUNT) + PROGRESS_VARIANT_COUNT) % PROGRESS_VARIANT_COUNT;
  }

  function spawnSparks(px: number, count: number) {
    for (let i = 0; i < count; i++) {
      sparks.push({
        x: px + (Math.random() - 0.5) * 4,
        y: 20 + (Math.random() - 0.5) * 4,
        vx: -(8 + Math.random() * 22),
        vy: -(6 + Math.random() * 16) * (Math.random() > 0.35 ? 1 : -0.6),
        r: 1.0 + Math.random() * 1.4,
        age: 0,
        life: 0.6 + Math.random() * 0.55,
      });
    }
    if (sparks.length > 40) {
      sparks.splice(0, sparks.length - 40);
    }
  }

  const lyricsCovered = () => !!p.lyricsOpen?.();

  function scheduleBeam() {
    if (rafId || reduceMotion() || lifecycle() !== "active" || lyricsCovered()) return;
    lastFrameAt = performance.now();
    const step = (ts: number) => {
      rafId = 0;
      if (reduceMotion() || lifecycle() !== "active" || lyricsCovered()) return;
      const now = ts > 0 ? ts : performance.now();
      const dt = Math.min(0.05, Math.max(0.001, (now - lastFrameAt) / 1000));
      lastFrameAt = now;

      const playingNow = untracked(p.playing);
      const loadingNow = untracked(loading);
      const previewVal = untracked(p.preview);
      const dur = untracked(duration);
      const dragging = previewVal !== null;
      const sinceAnchor = Math.max(0, (now - anchorAt) / 1000);
      // Only extrapolate up to 0.35s between 200ms Go OnProgress ticks; stop advancing while buffering.
      const activeAudio = playingNow && !loadingNow && clockAdvancing && sinceAnchor < 0.6;

      let targetFrac = 0;
      if (dragging) {
        targetFrac = previewVal!;
      } else if (dur > 0) {
        const extra = activeAudio ? Math.min(0.35, sinceAnchor) : 0;
        targetFrac = clamp(Math.min(dur, anchorPos + extra) / dur);
      }

      const fracSpeed = dragging ? 38 : activeAudio ? 16 : 20;
      displayFrac += (targetFrac - displayFrac) * (1 - Math.exp(-fracSpeed * dt));
      if (Math.abs(targetFrac - displayFrac) < 0.0002) displayFrac = targetFrac;

      const targetPlay = activeAudio ? 1 : playingNow || loadingNow ? 0.25 : 0;
      playBlend += (targetPlay - playBlend) * (1 - Math.exp(-8.5 * dt));
      if (Math.abs(targetPlay - playBlend) < 0.005) playBlend = targetPlay;

      const targetDrag = dragging ? 1 : 0;
      dragBlend += (targetDrag - dragBlend) * (1 - Math.exp(-14 * dt));
      if (Math.abs(targetDrag - dragBlend) < 0.005) dragBlend = targetDrag;

      if (playBlend > 0.01 || loadingNow) {
        simTime += dt * (loadingNow ? 1.0 : 0.2 + 0.8 * playBlend);
      }
      if (loadingNow) {
        spinAngle = (spinAngle + dt * 4.8) % TAU;
      }

      // Stardust particles for variant 4
      const variant = untracked(activeVariant);
      if (variant === 4) {
        const pad = 7;
        const trackW = Math.max(1, canvasW - pad * 2);
        const curX = pad + displayFrac * trackW;
        if (dragging) {
          sparkAcc += dt * 24;
          if (sparkAcc >= 1) {
            sparkAcc -= 1;
            spawnSparks(curX, 2);
          }
        } else if (activeAudio) {
          sparkAcc += dt * 11;
          if (sparkAcc >= 1) {
            sparkAcc -= 1;
            spawnSparks(curX, 1);
          }
        }
        for (let i = sparks.length - 1; i >= 0; i--) {
          const sp = sparks[i];
          sp.age += dt;
          if (sp.age >= sp.life) {
            sparks.splice(i, 1);
          } else {
            sp.x += sp.vx * dt;
            sp.y += sp.vy * dt;
          }
        }
      } else if (sparks.length > 0) {
        sparks.length = 0;
      }

      beamTick.set(untracked(beamTick) + 1);

      const settled =
        !playingNow &&
        !loadingNow &&
        !dragging &&
        sparks.length === 0 &&
        Math.abs(targetFrac - displayFrac) < 0.0005 &&
        Math.abs(targetPlay - playBlend) < 0.01 &&
        Math.abs(targetDrag - dragBlend) < 0.01;
      if (!settled) {
        rafId = requestAnimationFrame(step);
      }
    };
    rafId = requestAnimationFrame(step);
  }

  effect(() => {
    const id = trackId();
    const pos = position();
    const dur = duration();
    const prevPos = anchorPos;
    anchorPos = pos;
    anchorAt = performance.now();
    if (id !== lastTrackId) {
      lastTrackId = id;
      clockAdvancing = pos > 0.05;
      displayFrac = dur > 0 ? clamp(pos / dur) : 0;
      sparks.length = 0;
      sparkAcc = 0;
    } else if (pos <= 0.01) {
      clockAdvancing = false;
      displayFrac = 0;
    } else if (pos > prevPos + 0.01) {
      clockAdvancing = true;
    }
    if (reduceMotion()) {
      displayFrac = dur > 0 ? clamp(pos / dur) : 0;
      beamTick.set(untracked(beamTick) + 1);
      return;
    }
    scheduleBeam();
  });

  effect(() => {
    const active = lifecycle() === "active";
    const reduced = reduceMotion();
    const covered = lyricsCovered();
    const isPlaying = p.playing();
    loading();
    activeVariant();
    if (!isPlaying) {
      clockAdvancing = false;
    }
    const prevVal = p.preview();
    if (prevVal === null && lastPreview !== null) {
      const dur = untracked(duration);
      if (dur > 0) {
        anchorPos = lastPreview * dur;
        anchorAt = performance.now();
      }
    }
    lastPreview = prevVal;
    if (!active || reduced || covered) {
      if (rafId) {
        cancelAnimationFrame(rafId);
        rafId = 0;
      }
      if (reduced) {
        displayFrac = untracked(p.fraction);
        playBlend = 0;
        dragBlend = prevVal !== null ? 1 : 0;
        sparks.length = 0;
        beamTick.set(untracked(beamTick) + 1);
      }
      return;
    }
    scheduleBeam();
  });

  cleanup(() => {
    likeAnim?.stop();
    playAnim?.stop();
    if (rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
  });

  return (
    <View style={{ position: "absolute", left: 22, right: 22, bottom: Math.max(24, insets().bottom + 14), gap: 18 }}>
      {/* 1. Track Info + Source Pill + Like Heart */}
      <View style={{ ...row, flexDirection: p.leftHand ? "row-reverse" : "row", alignItems: "center", gap: 12 }}>
        <View style={{ flex: 1, gap: 6 }}>
          <Text
            testID="player-title"
            role="header"
            style={{
              color: colors.paperBright,
              fontWeight: "600",
              letterSpacing: 0.4,
              numberOfLines: 1,
              fontSize: Math.min(30, Math.max(24, p.width() * 0.072)),
            }}
          >
            {title()}
          </Text>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
            <Text testID="player-source-label" style={{ color: "#9AA0A8", fontSize: 13.5, numberOfLines: 1 }}>
              {artist()}
            </Text>
            {vip() && (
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
            {!!note() && (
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
                  {note()}
                </Text>
              </View>
            )}
            {loading() && (
              <View
                testID="player-loading"
                style={{
                  paddingHorizontal: 8,
                  paddingVertical: 2.5,
                  borderRadius: 999,
                  backgroundColor: colors.accentTint,
                  borderWidth: 1,
                  borderColor: colors.accentBorder,
                }}
              >
                <Text style={{ color: p.tone().hex, fontSize: 10.5, fontWeight: "600", letterSpacing: 0.4 }}>
                  正在加载…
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
          accessibilityLabel={liked() ? "取消喜欢" : "喜欢此曲"}
          accessibilityState={{ pressed: liked() }}
          onPress={() => action("now-like", "")}
          pressedStyle={{ opacity: 0.72, transform: [{ scale: 0.88 }] }}
          focusVisibleStyle={{ borderWidth: 1, borderColor: p.tone().hex }}
          style={{
            width: 44,
            height: 44,
            borderRadius: 22,
            backgroundColor: liked() ? colors.accentTint : "rgba(255,255,255,0.05)",
            borderWidth: 1,
            borderColor: liked() ? colors.accentBorder : colors.edge,
            alignItems: "center",
            justifyContent: "center",
            transform: [{ scale: likeScale }],
          }}
        >
          <Icon glyph="heart" size={20} tint={liked() ? p.tone().hex : "#C6C8CE"} filled={liked()} />
        </View>
      </View>

      {/* 2. Living Acoustic Horizon Progress Beam (5 randomized variants) + Monospace Time Row */}
      <View style={{ gap: 2 }}>
        <View
          testID="player-seek"
          role="adjustable"
          focusable={true}
          accessible={true}
          accessibilityLabel="播放进度"
          accessibilityValue={{ min: 0, max: Math.round(duration()), now: Math.round(p.elapsed()), text: formatTime(p.elapsed()) }}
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
          onLayout={({ bounds }) => {
            canvasW = bounds.size.width;
            p.onSliderWidth(bounds.size.width);
          }}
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
              beamTick();
              const reduced = reduceMotion();
              canvasW = b.width;
              const variant = activeVariant();
              if (variant === 2) {
                const seed = (p.art ? p.art() : 0) + trackId().length * 7;
                if (seed !== waveSeed) {
                  waveSeed = seed;
                  waveBars = buildWaveEnvelope(seed);
                }
              }
              paintProgressBeam(c, b.width, b.height, {
                variant,
                frac: reduced ? p.fraction() : displayFrac,
                playBlend: reduced ? 0 : playBlend,
                dragBlend: reduced ? (p.preview() !== null ? 1 : 0) : dragBlend,
                simTime,
                tone: p.tone(),
                buffering: loading() && !reduced,
                waveBars,
                sparks,
              });
            }}
          />
        </View>
        <View style={row}>
          <Text testID="player-elapsed" style={{ color: "#9EA4AC", fontSize: 11, fontFamily: "monospace" }}>
            {formatTime(p.elapsed())}
          </Text>
          <Text testID="player-duration" style={{ color: "#686E78", fontSize: 11, fontFamily: "monospace" }}>
            {formatTime(duration())}
          </Text>
        </View>
      </View>

      {/* 3. Balanced 5-Button Transport (Mode / Prev / Play / Next / Queue) */}
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: 4 }}>
        <DeckIconBtn
          id="mode"
          glyph={playMode() === "single" ? "repeat-one" : playMode() === "shuffle" ? "shuffle" : "repeat"}
          label={playMode() === "single" ? "单曲循环" : playMode() === "shuffle" ? "随机播放" : "循环播放"}
          tint={playMode() === "single" || playMode() === "shuffle" ? p.tone().hex : "#A8AEB6"}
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
          pressedStyle={{ opacity: 0.65, transform: [{ scale: 0.88 }] }}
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
          accessibilityLabel={loading() ? "正在加载" : p.playing() ? "暂停" : "播放"}
          onPress={() => {
            playAnim?.stop();
            playAnim = springPop(playScale, 0.88);
            p.onTogglePlay();
          }}
          pressedStyle={{ opacity: 0.84, transform: [{ scale: 0.92 }] }}
          focusVisibleStyle={{ borderWidth: 2, borderColor: p.tone().hex }}
          style={{
            width: 68,
            height: 68,
            borderRadius: 34,
            backgroundColor: colors.paperBright,
            justifyContent: "center",
            alignItems: "center",
            transform: [{ scale: playScale }],
          }}
        >
          {loading() ? (
            <Canvas
              testID="player-play-spinner"
              style={{ width: 28, height: 28, pointerEvents: "none" }}
              draw={(c, b) => {
                beamTick();
                const cx = b.width / 2;
                const cy = b.height / 2;
                const r = Math.min(cx, cy) - 3;
                c.lineCap = "round";
                c.lineWidth = 2.6;
                c.strokeStyle = "rgba(11,13,15,0.16)";
                c.beginPath();
                c.arc(cx, cy, r, 0, Math.PI * 2);
                c.stroke();
                const start = reduceMotion() ? -Math.PI / 2 : spinAngle - Math.PI / 2;
                c.strokeStyle = colors.bg;
                c.beginPath();
                c.arc(cx, cy, r, start, start + Math.PI * 1.35);
                c.stroke();
              }}
            />
          ) : (
            <Icon glyph="power" size={28} tint={colors.bg} fold={p.playing() ? 1 : 0} />
          )}
        </View>

        <View
          testID="player-next"
          role="button"
          accessible={true}
          focusable={true}
          accessibilityLabel="下一首"
          onPress={p.onNext}
          pressedStyle={{ opacity: 0.65, transform: [{ scale: 0.88 }] }}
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
