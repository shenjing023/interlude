import { Canvas, Text, View, cleanup, computed, createAnimatedValue, effect, lifecycle, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import type { CompositeAnimation, GestureResponderEvent, KeyEvent } from "nsgo";
import { action, seek } from "interlude/full";
import type { nativePlayback } from "interlude/full";
import { Icon } from "../icons";
import type { Glyph } from "../icons";
import { springPop } from "../motion";
import { PROGRESS_VARIANT_COUNT, clamp } from "../themes";
import { colors, fill, formatTime, row } from "../tokens";

type Spark = { x: number; y: number; vx: number; vy: number; r: number; age: number; life: number };

const TAU = Math.PI * 2;

function rgba(rgb: [number, number, number], a: number) {
  return `rgba(${rgb[0]},${rgb[1]},${rgb[2]},${Math.max(0, Math.min(1, a)).toFixed(3)})`;
}

function buildWaveEnvelope(seed: number): number[] {
  const bars: number[] = [];
  for (let i = 0; i < 48; i++) {
    const u = i / 47;
    const env = 0.25 + 0.75 * Math.sin(u * Math.PI);
    const h =
      0.28 +
      0.34 * Math.abs(Math.sin(i * 0.52 + seed * 1.9)) +
      0.26 * Math.abs(Math.cos(i * 1.13 + seed * 0.7)) +
      0.12 * Math.sin(i * 2.3 + seed);
    bars.push(Math.max(0.18, Math.min(1.0, h * (0.45 + 0.55 * env))));
  }
  return bars;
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

  function scheduleBeam() {
    if (rafId || reduceMotion() || lifecycle() !== "active") return;
    lastFrameAt = performance.now();
    const step = (ts: number) => {
      rafId = 0;
      if (reduceMotion() || lifecycle() !== "active") return;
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
    if (!active || reduced) {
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
              const w = b.width;
              const h = b.height;
              canvasW = w;
              const pad = 7;
              const trackW = Math.max(1, w - pad * 2);
              const cy = h / 2;
              const frac = reduced ? p.fraction() : displayFrac;
              const curX = pad + frac * trackW;
              const pb = reduced ? 0 : playBlend;
              const db = reduced ? (p.preview() !== null ? 1 : 0) : dragBlend;
              const t = simTime;
              const tone = p.tone();
              const buffering = loading() && !reduced;
              const variant = activeVariant();

              const drawBufferPulse = (thickness: number) => {
                const sweep = ((t * 0.85) % 1.4) - 0.2;
                const bx1 = pad + Math.max(0, sweep - 0.18) * trackW;
                const bx2 = pad + Math.min(1, sweep + 0.18) * trackW;
                if (bx2 > bx1 + 1) {
                  const bg = c.createLinearGradient(bx1, 0, bx2, 0);
                  bg.addColorStop(0, "rgba(255,255,255,0)");
                  bg.addColorStop(0.5, "rgba(242,240,232,0.58)");
                  bg.addColorStop(1, "rgba(255,255,255,0)");
                  c.strokeStyle = bg;
                  c.lineWidth = thickness;
                  c.lineCap = "round";
                  c.beginPath();
                  c.moveTo(bx1, cy);
                  c.lineTo(bx2, cy);
                  c.stroke();
                }
              };

              c.lineCap = "round";
              c.lineJoin = "round";

              // 0: 流光波浪线 (Squiggly Wave)
              if (variant === 0) {
                c.beginPath();
                c.moveTo(curX, cy);
                c.lineTo(pad + trackW, cy);
                c.strokeStyle = "rgba(232,230,223,0.16)";
                c.lineWidth = 2;
                c.stroke();

                const amp = 3.4 * pb * (1 - db * 0.9);
                const span = Math.max(0, curX - pad);
                const steps = Math.max(8, Math.ceil(span / 2.4));
                c.beginPath();
                if (amp < 0.08 || span <= 2) {
                  c.moveTo(pad, cy);
                  c.lineTo(curX, cy);
                } else {
                  for (let i = 0; i <= steps; i++) {
                    const u = i / steps;
                    const x = pad + u * span;
                    const taper = Math.min(1, u * 6) * Math.min(1, (1 - u) * 7);
                    const y = cy + Math.sin(x * 0.24 - t * 3.4) * amp * taper;
                    if (i === 0) c.moveTo(x, y);
                    else c.lineTo(x, y);
                  }
                }
                c.strokeStyle = tone.hex;
                c.lineWidth = 2.4 + db * 1.1;
                c.stroke();

                if (buffering) drawBufferPulse(2.4);

                const glowR = 9 + db * 5;
                const g = c.createRadialGradient(curX, cy, 1, curX, cy, glowR);
                g.addColorStop(0, rgba(tone.rgb, 0.65 + db * 0.25));
                g.addColorStop(1, rgba(tone.rgb, 0));
                c.fillStyle = g;
                c.beginPath();
                c.arc(curX, cy, glowR, 0, TAU);
                c.fill();

                c.beginPath();
                c.arc(curX, cy, 3.8 + db * 2.1, 0, TAU);
                c.fillStyle = "#F5F3EB";
                c.fill();
                return;
              }

              // 1: 彗星流光束 (Comet Shimmer)
              if (variant === 1) {
                c.beginPath();
                c.moveTo(pad, cy);
                c.lineTo(pad + trackW, cy);
                c.strokeStyle = "rgba(232,230,223,0.14)";
                c.lineWidth = 2.4;
                c.stroke();

                const grad = c.createLinearGradient(pad, 0, Math.max(pad + 1, curX), 0);
                grad.addColorStop(0, rgba(tone.rgb, 0.35));
                grad.addColorStop(0.75, rgba(tone.rgb, 0.88));
                grad.addColorStop(1, "#F4F1E8");
                c.beginPath();
                c.moveTo(pad, cy);
                c.lineTo(curX, cy);
                c.strokeStyle = grad;
                c.lineWidth = 2.8 + db * 1.6;
                c.stroke();

                if (pb > 0.05 && curX > pad + 18) {
                  const pulseU = (t * 0.65) % 1;
                  const px = pad + pulseU * (curX - pad);
                  const x1 = Math.max(pad, px - 28);
                  const x2 = Math.min(curX, px + 8);
                  if (x2 > x1 + 1) {
                    const pGrad = c.createLinearGradient(x1, 0, x2, 0);
                    pGrad.addColorStop(0, "rgba(255,252,245,0)");
                    pGrad.addColorStop(0.7, `rgba(255,252,245,${(0.75 * pb).toFixed(3)})`);
                    pGrad.addColorStop(1, "rgba(255,252,245,0)");
                    c.beginPath();
                    c.moveTo(x1, cy);
                    c.lineTo(x2, cy);
                    c.strokeStyle = pGrad;
                    c.lineWidth = 3.2;
                    c.stroke();
                  }
                }

                if (buffering) drawBufferPulse(3);

                const haloR = 12 + Math.sin(t * 3.2) * 2 * pb + db * 4;
                const cg = c.createRadialGradient(curX, cy, 1, curX, cy, haloR);
                cg.addColorStop(0, "rgba(255,252,245,0.95)");
                cg.addColorStop(0.4, rgba(tone.rgb, 0.55));
                cg.addColorStop(1, rgba(tone.rgb, 0));
                c.fillStyle = cg;
                c.beginPath();
                c.arc(curX, cy, haloR, 0, TAU);
                c.fill();

                c.beginPath();
                c.arc(curX, cy, 3.2 + db * 1.8, 0, TAU);
                c.fillStyle = "#FFFDF7";
                c.fill();
                return;
              }

              // 2: 音律微波形 (Micro Waveform Bars)
              if (variant === 2) {
                const seed = (p.art ? p.art() : 0) + trackId().length * 7;
                if (seed !== waveSeed) {
                  waveSeed = seed;
                  waveBars = buildWaveEnvelope(seed);
                }
                const n = waveBars.length;
                const step = trackW / n;
                const barW = Math.max(1.8, step * 0.46);
                const curIdx = frac * (n - 1);

                for (let i = 0; i < n; i++) {
                  const bx = pad + i * step + (step - barW) / 2;
                  const dist = Math.abs(i - curIdx);
                  const played = i <= curIdx;
                  const near = Math.max(0, 1 - dist / 4.5);
                  const breathe = near * (0.28 * Math.sin(t * 5.2 - dist * 0.9) + 0.16) * pb;
                  const dragLift = db * Math.max(0, 1 - dist / 3) * 0.35;
                  const normH = Math.max(0.16, Math.min(1.1, waveBars[i] + breathe + dragLift));
                  const bh = 4 + normH * 17;

                  c.fillStyle = played
                    ? near > 0.55
                      ? "#F2F0E8"
                      : rgba(tone.rgb, 0.86)
                    : "rgba(232,230,223,0.17)";
                  c.beginPath();
                  c.roundRect(bx, cy - bh / 2, barW, bh, barW / 2);
                  c.fill();
                }

                if (buffering) drawBufferPulse(2.2);

                if (db > 0.04) {
                  c.beginPath();
                  c.moveTo(curX, cy - 14);
                  c.lineTo(curX, cy + 14);
                  c.strokeStyle = `rgba(255,252,245,${(db * 0.85).toFixed(3)})`;
                  c.lineWidth = 1.4;
                  c.stroke();
                }
                return;
              }

              // 3: 磁吸呼吸胶囊 (Elastic Breathing Pill)
              if (variant === 3) {
                const pillH = 4 + db * 8.5 + Math.sin(t * 2.1) * 0.45 * pb;
                const r = pillH / 2;

                c.beginPath();
                c.roundRect(pad, cy - r, trackW, pillH, r);
                c.fillStyle = `rgba(255,255,255,${(0.11 + db * 0.07).toFixed(3)})`;
                c.fill();
                if (db > 0.05) {
                  c.strokeStyle = `rgba(255,255,255,${(db * 0.18).toFixed(3)})`;
                  c.lineWidth = 1;
                  c.stroke();
                }

                const fillW = Math.min(trackW, Math.max(pillH, frac * trackW));
                const fg = c.createLinearGradient(pad, 0, pad + Math.max(1, fillW), 0);
                fg.addColorStop(0, rgba(tone.rgb, 0.72));
                fg.addColorStop(1, db > 0.2 ? "#F5F3EB" : tone.hex);
                c.beginPath();
                c.roundRect(pad, cy - r, fillW, pillH, r);
                c.fillStyle = fg;
                c.fill();

                if (db > 0.1) {
                  c.beginPath();
                  c.roundRect(pad + 2, cy - r + 1.2, Math.max(2, fillW - 4), Math.max(1, pillH * 0.28), r);
                  c.fillStyle = `rgba(255,255,255,${(db * 0.35).toFixed(3)})`;
                  c.fill();
                }

                if (buffering) drawBufferPulse(pillH * 0.65);
                return;
              }

              // 4: 星尘微粒轨 (Stardust Trail)
              c.beginPath();
              c.moveTo(pad, cy);
              c.lineTo(pad + trackW, cy);
              c.strokeStyle = "rgba(232,230,223,0.14)";
              c.lineWidth = 2;
              c.stroke();

              c.beginPath();
              c.moveTo(pad, cy);
              c.lineTo(curX, cy);
              c.strokeStyle = tone.hex;
              c.lineWidth = 2.4 + db * 1.2;
              c.stroke();

              if (buffering) drawBufferPulse(2.5);

              for (let i = 0; i < sparks.length; i++) {
                const sp = sparks[i];
                const lifeFrac = 1 - sp.age / sp.life;
                if (lifeFrac <= 0) continue;
                c.beginPath();
                c.arc(sp.x, sp.y, sp.r * (0.5 + 0.5 * lifeFrac), 0, TAU);
                c.fillStyle =
                  sp.r > 1.8
                    ? `rgba(255,252,244,${(lifeFrac * 0.85).toFixed(3)})`
                    : rgba(tone.rgb, lifeFrac * 0.85);
                c.fill();
              }

              const sg = c.createRadialGradient(curX, cy, 1, curX, cy, 10 + db * 4);
              sg.addColorStop(0, "rgba(255,252,245,0.95)");
              sg.addColorStop(0.45, rgba(tone.rgb, 0.5));
              sg.addColorStop(1, rgba(tone.rgb, 0));
              c.fillStyle = sg;
              c.beginPath();
              c.arc(curX, cy, 10 + db * 4, 0, TAU);
              c.fill();

              c.beginPath();
              c.arc(curX, cy, 3.4 + db * 1.8, 0, TAU);
              c.fillStyle = "#FFFDF7";
              c.fill();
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
