import type { CanvasRenderingContext2D as Draw } from "nsgo";

export function clamp(n: number) { return Math.min(1, Math.max(0, n)); }

export type MistTone = {
  rgb: [number, number, number];
  hex: string;
  deep: string;
};

// Track-adaptive subtle mist tones inside the single fixed Horizon Mist theme
export const mistTones: MistTone[] = [
  { rgb: [82, 150, 152], hex: "#6AA8AA", deep: "#112426" },  // 晚潮雾青
  { rgb: [217, 122, 66], hex: "#D98A5C", deep: "#261812" },  // 日落余温
  { rgb: [115, 154, 178], hex: "#7FA4BC", deep: "#131D26" }, // 细雨石蓝
  { rgb: [217, 168, 108], hex: "#D9B07A", deep: "#211C14" }, // 远处灯火
  { rgb: [78, 141, 209], hex: "#689FD6", deep: "#101D2B" },  // 蓝色航线
  { rgb: [196, 114, 92], hex: "#D1826C", deep: "#241614" },  // 橘色海面
];

export function mistToneFor(art: number): MistTone {
  const idx = Math.abs(Math.floor(art || 0)) % mistTones.length;
  return mistTones[idx];
}

export const singleTheme = {
  label: "雾窗地平",
  subtitle: "轻点天空暂停 · 横划切换曲目",
  bg: "#0B0D0F",
  fg: "#E8E6DF",
  accent: "#7BB5B7",
};

export const CENTER_VARIANT_COUNT = 5;
export const PROGRESS_VARIANT_COUNT = 5;

// True random index in [0, count), avoiding immediate repeat when count > 1
export function pickRandomVariant(count: number, prev = -1): number {
  if (count <= 1) return 0;
  if (prev >= 0 && prev < count) {
    const r = Math.floor(Math.random() * (count - 1));
    return r >= prev ? r + 1 : r;
  }
  return Math.floor(Math.random() * count);
}

const tau = Math.PI * 2;
const { sin, cos, pow, max } = Math;

function rgba(rgb: [number, number, number], a: number) {
  return `rgba(${rgb[0]},${rgb[1]},${rgb[2]},${Math.max(0, Math.min(1, a)).toFixed(3)})`;
}

// 0: 声波玻璃带 (Acoustic Glass Ribbon)
function drawRibbon(c: Draw, tone: MistTone, t: number, b: number, p: number) {
  const cy = 264;
  const barH = 144 + sin(t * 0.9) * 5 * b;
  const barW = 28;
  const gap = 36;

  for (const side of [-1, 1]) {
    const bx = 180 + side * (gap / 2 + barW / 2) - barW / 2;
    const by = cy - barH / 2;
    const bg = c.createLinearGradient(bx, by, bx, by + barH);
    bg.addColorStop(0, "rgba(242,240,232,0.16)");
    bg.addColorStop(0.5, "rgba(242,240,232,0.06)");
    bg.addColorStop(1, "rgba(242,240,232,0.12)");
    c.beginPath();
    c.roundRect(bx, by, barW, barH, 10);
    c.fillStyle = bg;
    c.fill();
    c.strokeStyle = "rgba(242,240,232,0.18)";
    c.lineWidth = 1;
    c.stroke();
  }

  // Floating glowing ivory pearl
  const pearlY = cy - 22 + sin(t * 1.4) * 7 * b;
  const pearlGlow = c.createRadialGradient(180, pearlY, 2, 180, pearlY, 44 + 8 * b);
  pearlGlow.addColorStop(0, "rgba(255,250,240,0.95)");
  pearlGlow.addColorStop(0.28, rgba(tone.rgb, 0.42 * b + 0.14));
  pearlGlow.addColorStop(1, "rgba(255,255,255,0)");
  c.fillStyle = pearlGlow;
  c.beginPath();
  c.arc(180, pearlY, 52, 0, tau);
  c.fill();

  c.beginPath();
  c.arc(180, pearlY, 13 + sin(t * 1.6) * 0.9 * b, 0, tau);
  const pFill = c.createRadialGradient(176, pearlY - 4, 2, 180, pearlY, 14);
  pFill.addColorStop(0, "#FFFDF7");
  pFill.addColorStop(0.75, "#E8E3D5");
  pFill.addColorStop(1, rgba(tone.rgb, 0.65));
  c.fillStyle = pFill;
  c.fill();

  // Three layered translucent sine-wave glass ribbons
  const layers = [
    { amp: 26, freq: 0.022, speed: 1.35, thick: 22, alpha: 0.22, phase: 0.0 },
    { amp: 19, freq: 0.028, speed: 1.85, thick: 15, alpha: 0.34, phase: 1.7 },
    { amp: 13, freq: 0.019, speed: 1.05, thick: 9, alpha: 0.48, phase: 3.1 },
  ];

  for (const L of layers) {
    const curAmp = 3 + L.amp * b;
    const steps = 44;
    const ptsTop: Array<[number, number]> = [];
    const ptsBot: Array<[number, number]> = [];
    for (let i = 0; i <= steps; i++) {
      const u = i / steps;
      const x = 22 + u * 316;
      const env = sin(u * Math.PI);
      const wave =
        sin(x * L.freq - t * L.speed + L.phase) * curAmp * env +
        cos(x * L.freq * 1.6 + t * L.speed * 0.7) * (curAmp * 0.28) * env;
      const y = cy + 16 + wave;
      const halfT = (L.thick * 0.5) * pow(env, 0.65) * (0.55 + 0.45 * b);
      ptsTop.push([x, y - halfT]);
      ptsBot.push([x, y + halfT]);
    }

    c.beginPath();
    c.moveTo(ptsTop[0][0], ptsTop[0][1]);
    for (let i = 1; i < ptsTop.length; i++) c.lineTo(ptsTop[i][0], ptsTop[i][1]);
    for (let i = ptsBot.length - 1; i >= 0; i--) c.lineTo(ptsBot[i][0], ptsBot[i][1]);
    c.closePath();

    const grad = c.createLinearGradient(22, cy - 30, 338, cy + 40);
    grad.addColorStop(0, rgba(tone.rgb, 0.02));
    grad.addColorStop(0.5, rgba(tone.rgb, L.alpha));
    grad.addColorStop(1, rgba(tone.rgb, 0.02));
    c.fillStyle = grad;
    c.fill();

    c.beginPath();
    c.moveTo(ptsTop[0][0], ptsTop[0][1]);
    for (let i = 1; i < ptsTop.length; i++) c.lineTo(ptsTop[i][0], ptsTop[i][1]);
    c.strokeStyle = `rgba(242,240,232,${(L.alpha * 0.85).toFixed(3)})`;
    c.lineWidth = 1.1;
    c.stroke();
  }

  // Horizon progress glimmer
  const gx = 48 + clamp(p) * 264;
  const gGrad = c.createRadialGradient(gx, cy + 16, 1, gx, cy + 16, 20);
  gGrad.addColorStop(0, "rgba(255,252,244,0.85)");
  gGrad.addColorStop(1, "rgba(255,252,244,0)");
  c.fillStyle = gGrad;
  c.beginPath();
  c.arc(gx, cy + 16, 20, 0, tau);
  c.fill();
}

// 1: 星轨黑胶 (Orbital Vinyl)
function drawVinyl(c: Draw, tone: MistTone, t: number, b: number, p: number) {
  const cx = 180;
  const cy = 262;
  const spin = t * 0.55;
  const orbitR = 112;

  c.beginPath();
  c.arc(cx, cy, orbitR, 0, tau);
  c.strokeStyle = "rgba(232,230,223,0.09)";
  c.lineWidth = 1;
  c.stroke();

  const startAng = -Math.PI / 2;
  const endAng = startAng + clamp(p) * tau;
  c.beginPath();
  c.arc(cx, cy, orbitR, startAng, endAng);
  c.strokeStyle = rgba(tone.rgb, 0.72);
  c.lineWidth = 1.8;
  c.stroke();

  // Orbiting satellite dot
  const sx = cx + cos(endAng) * orbitR;
  const sy = cy + sin(endAng) * orbitR;
  const sGlow = c.createRadialGradient(sx, sy, 1, sx, sy, 14);
  sGlow.addColorStop(0, "rgba(255,250,240,0.95)");
  sGlow.addColorStop(1, rgba(tone.rgb, 0));
  c.fillStyle = sGlow;
  c.beginPath();
  c.arc(sx, sy, 14, 0, tau);
  c.fill();
  c.beginPath();
  c.arc(sx, sy, 3.2, 0, tau);
  c.fillStyle = "#F5F3EB";
  c.fill();

  // Translucent glass disc
  const discR = 94;
  const discGrad = c.createRadialGradient(cx, cy, 18, cx, cy, discR);
  discGrad.addColorStop(0, rgba(tone.rgb, 0.24));
  discGrad.addColorStop(0.55, "rgba(18,22,26,0.88)");
  discGrad.addColorStop(1, "rgba(12,14,17,0.95)");
  c.beginPath();
  c.arc(cx, cy, discR, 0, tau);
  c.fillStyle = discGrad;
  c.fill();
  c.strokeStyle = "rgba(232,230,223,0.16)";
  c.lineWidth = 1;
  c.stroke();

  c.save();
  c.translate(cx, cy);
  c.rotate(spin);
  // Rotating specular light sheen
  for (let k = 0; k < 2; k++) {
    const ang = k * Math.PI;
    c.beginPath();
    c.moveTo(0, 0);
    c.arc(0, 0, discR - 2, ang - 0.34, ang + 0.34);
    c.closePath();
    const sg = c.createRadialGradient(0, 0, 20, 0, 0, discR);
    sg.addColorStop(0, "rgba(255,255,255,0)");
    sg.addColorStop(0.65, rgba(tone.rgb, 0.13 * b + 0.04));
    sg.addColorStop(1, "rgba(255,255,255,0.03)");
    c.fillStyle = sg;
    c.fill();
  }

  // Concentric hairline grooves
  for (let r = 34; r <= 86; r += 9) {
    c.beginPath();
    c.arc(0, 0, r, 0, tau);
    c.strokeStyle = `rgba(232,230,223,${r % 18 === 0 ? 0.13 : 0.06})`;
    c.lineWidth = 0.8;
    c.stroke();
  }

  for (let i = 0; i < 3; i++) {
    const a = i * (tau / 3) + 0.4;
    const mr = 50 + i * 16;
    c.beginPath();
    c.arc(cos(a) * mr, sin(a) * mr, 2, 0, tau);
    c.fillStyle = rgba(tone.rgb, 0.65);
    c.fill();
  }
  c.restore();

  // Frosted core
  const coreR = 26 + sin(t * 1.4) * 1.2 * b;
  const coreG = c.createRadialGradient(cx - 5, cy - 5, 2, cx, cy, coreR);
  coreG.addColorStop(0, rgba(tone.rgb, 0.85));
  coreG.addColorStop(1, tone.deep);
  c.beginPath();
  c.arc(cx, cy, coreR, 0, tau);
  c.fillStyle = coreG;
  c.fill();
  c.strokeStyle = "rgba(242,240,232,0.32)";
  c.lineWidth = 1;
  c.stroke();

  c.beginPath();
  c.arc(cx, cy, 4.5, 0, tau);
  c.fillStyle = "#0B0D0F";
  c.fill();
  c.strokeStyle = "rgba(242,240,232,0.5)";
  c.lineWidth = 1;
  c.stroke();

  // Minimal tonearm gliding inward when playing
  const armPivotX = cx + 102;
  const armPivotY = cy - 90;
  const armAngle = 0.56 + 0.24 * b;
  const armLen = 94;
  const tipX = armPivotX - sin(armAngle) * armLen;
  const tipY = armPivotY + cos(armAngle) * armLen;

  c.beginPath();
  c.moveTo(armPivotX, armPivotY);
  c.lineTo(tipX, tipY);
  c.strokeStyle = "rgba(242,240,232,0.36)";
  c.lineWidth = 1.6;
  c.lineCap = "round";
  c.stroke();

  c.beginPath();
  c.arc(armPivotX, armPivotY, 5, 0, tau);
  c.fillStyle = "rgba(242,240,232,0.28)";
  c.fill();

  c.beginPath();
  c.arc(tipX, tipY, 3, 0, tau);
  c.fillStyle = b > 0.5 ? tone.hex : "rgba(232,230,223,0.45)";
  c.fill();
}

// 2: 呼吸流体光球 (Liquid Aurora Sphere)
function drawAurora(c: Draw, tone: MistTone, t: number, b: number) {
  const cx = 180;
  const cy = 262;

  // 14 rising mist motes
  for (let i = 0; i < 14; i++) {
    const seed = i * 73.13;
    const mx = 60 + ((seed * 37) % 240) + sin(t * 0.6 + i) * 12 * b;
    const my = 415 - ((t * 14 * (0.4 + (i % 4) * 0.2) + seed * 11) % 300);
    const alpha = sin(((my - 115) / 300) * Math.PI) * (0.14 + 0.22 * b);
    c.beginPath();
    c.arc(mx, my, 1.2 + (i % 3) * 0.6, 0, tau);
    c.fillStyle = `rgba(242,240,232,${max(0, alpha).toFixed(3)})`;
    c.fill();
  }

  // Three layered harmonic polar-curve fluid blobs
  const blobs = [
    { baseR: 92, amp: 12, k1: 3, k2: 5, speed: 0.9, alpha: 0.22, rot: 0.3 },
    { baseR: 78, amp: 10, k1: 4, k2: 2, speed: -1.15, alpha: 0.34, rot: 1.5 },
    { baseR: 62, amp: 7, k1: 3, k2: 4, speed: 1.45, alpha: 0.52, rot: 2.6 },
  ];

  for (let idx = 0; idx < blobs.length; idx++) {
    const bl = blobs[idx];
    const pts = 64;
    c.beginPath();
    for (let i = 0; i <= pts; i++) {
      const ang = (i / pts) * tau;
      const deform =
        sin(ang * bl.k1 + t * bl.speed + bl.rot) * bl.amp * b +
        cos(ang * bl.k2 - t * bl.speed * 0.8) * (bl.amp * 0.55) * b;
      const r = bl.baseR + sin(t * 0.9 + idx) * 4 * b + deform;
      const x = cx + cos(ang) * r;
      const y = cy + sin(ang) * r;
      if (i === 0) c.moveTo(x, y);
      else c.lineTo(x, y);
    }
    c.closePath();

    const g = c.createRadialGradient(cx - 22, cy - 26, 8, cx, cy, bl.baseR + 24);
    if (idx === 2) {
      g.addColorStop(0, "rgba(255,250,242,0.82)");
      g.addColorStop(0.45, rgba(tone.rgb, 0.58));
      g.addColorStop(1, rgba(tone.rgb, 0.08));
    } else {
      g.addColorStop(0, rgba(tone.rgb, bl.alpha + 0.16));
      g.addColorStop(0.75, rgba(tone.rgb, bl.alpha * 0.65));
      g.addColorStop(1, rgba(tone.rgb, 0.02));
    }
    c.fillStyle = g;
    c.fill();

    c.strokeStyle = `rgba(242,240,232,${(0.1 + idx * 0.07).toFixed(2)})`;
    c.lineWidth = 0.9;
    c.stroke();
  }

  // Specular glass crescent highlight
  c.beginPath();
  c.arc(cx, cy, 50, -Math.PI * 0.82, -Math.PI * 0.28);
  c.strokeStyle = "rgba(255,252,245,0.45)";
  c.lineWidth = 2;
  c.lineCap = "round";
  c.stroke();
}

// 3: 潮汐涟漪 (Tidal Resonance)
function drawTidal(c: Draw, tone: MistTone, t: number, b: number, p: number) {
  const cx = 180;
  const horizonY = 268;
  const cp = clamp(p);

  // Drifting moon/sun orb synced to progress
  const orbX = 82 + cp * 196;
  const orbY = horizonY - 54 - sin(cp * Math.PI) * 18;
  const orbGlow = c.createRadialGradient(orbX, orbY, 2, orbX, orbY, 64);
  orbGlow.addColorStop(0, "rgba(255,248,236,0.92)");
  orbGlow.addColorStop(0.32, rgba(tone.rgb, 0.36));
  orbGlow.addColorStop(1, "rgba(255,255,255,0)");
  c.fillStyle = orbGlow;
  c.beginPath();
  c.arc(orbX, orbY, 64, 0, tau);
  c.fill();

  c.beginPath();
  c.arc(orbX, orbY, 12, 0, tau);
  c.fillStyle = "#F7F3E9";
  c.fill();

  // Delicate horizon line
  const hGrad = c.createLinearGradient(24, horizonY, 336, horizonY);
  hGrad.addColorStop(0, "rgba(232,230,223,0)");
  hGrad.addColorStop(0.5, rgba(tone.rgb, 0.52));
  hGrad.addColorStop(1, "rgba(232,230,223,0)");
  c.strokeStyle = hGrad;
  c.lineWidth = 1;
  c.beginPath();
  c.moveTo(24, horizonY);
  c.lineTo(336, horizonY);
  c.stroke();

  // 6 expanding elliptical water ripples
  const ringCount = 6;
  for (let i = 0; i < ringCount; i++) {
    const phase = (t * 0.28 + i / ringCount) % 1;
    const rx = 18 + phase * 145;
    const ry = rx * 0.34;
    const alpha = sin(phase * Math.PI) * (0.14 + 0.44 * b);

    c.beginPath();
    c.ellipse(cx, horizonY + 18 + phase * 24, rx, ry, 0, 0, tau);
    c.strokeStyle = rgba(tone.rgb, alpha);
    c.lineWidth = 1.3 - phase * 0.6;
    c.stroke();
  }

  // 9 shimmering water reflection strokes
  for (let i = 0; i < 9; i++) {
    const ry = horizonY + 12 + i * 11;
    const spread = (38 - i * 3.2) + sin(t * 2.0 + i * 0.9) * 8 * b;
    const drift = cos(t * 1.4 + i) * 4 * b;
    c.fillStyle = `rgba(242,240,232,${(0.28 - i * 0.025).toFixed(3)})`;
    c.beginPath();
    c.roundRect(orbX + drift - spread / 2, ry, max(4, spread), 1.5, 1);
    c.fill();
  }
}

// 4: 音律引力环 (Harmonic Pendulum Ring)
function drawPendulum(c: Draw, tone: MistTone, t: number, b: number) {
  const cx = 180;
  const cy = 262;
  const count = 40;
  const baseR = 74;

  // Inner ambient halo
  const inner = c.createRadialGradient(cx, cy, 4, cx, cy, 86);
  inner.addColorStop(0, rgba(tone.rgb, 0.22 * b + 0.08));
  inner.addColorStop(1, "rgba(11,13,15,0)");
  c.fillStyle = inner;
  c.beginPath();
  c.arc(cx, cy, 86, 0, tau);
  c.fill();

  c.beginPath();
  c.arc(cx, cy, baseR, 0, tau);
  c.strokeStyle = "rgba(232,230,223,0.08)";
  c.lineWidth = 1;
  c.stroke();

  // 40 radial kinetic filaments
  for (let i = 0; i < count; i++) {
    const ang = (i / count) * tau - Math.PI / 2;
    const w1 = sin(i * 0.45 - t * 2.4);
    const w2 = cos(i * 0.9 + t * 1.6) * 0.55;
    const mag = (0.5 + 0.5 * ((w1 + w2) / 1.55)) * b;

    const rIn = baseR - 6 - mag * 14;
    const rOut = baseR + 6 + mag * 34;

    const x1 = cx + cos(ang) * rIn;
    const y1 = cy + sin(ang) * rIn;
    const x2 = cx + cos(ang) * rOut;
    const y2 = cy + sin(ang) * rOut;

    c.beginPath();
    c.moveTo(x1, y1);
    c.lineTo(x2, y2);
    c.strokeStyle =
      i % 4 === 0
        ? `rgba(242,240,232,${(0.28 + mag * 0.62).toFixed(3)})`
        : rgba(tone.rgb, 0.25 + mag * 0.68);
    c.lineWidth = i % 4 === 0 ? 2.1 : 1.5;
    c.lineCap = "round";
    c.stroke();

    if (mag > 0.58) {
      c.beginPath();
      c.arc(x2, y2, 1.9, 0, tau);
      c.fillStyle = "rgba(255,250,242,0.88)";
      c.fill();
    }
  }

  // Center anchor dot
  c.beginPath();
  c.arc(cx, cy, 5 + sin(t * 1.4) * 1.2 * b, 0, tau);
  c.fillStyle = "#F2F0E8";
  c.fill();
}

export function paintHorizonMist(
  c: Draw,
  p: number,
  art: number,
  t: number,
  pulse = 0,
  playing = true,
  variant = 0
) {
  const tone = mistToneFor(art);
  const b = playing ? 1 : 0;
  const breath = playing ? sin(t * 0.85) : 0;

  // 1. Deep architectural sky-to-night gradient
  const sky = c.createLinearGradient(0, 0, 0, 740);
  sky.addColorStop(0, rgba(tone.rgb, playing ? 0.25 + breath * 0.03 : 0.1));
  sky.addColorStop(0.56, "#0B0D0F");
  sky.addColorStop(1, "#08090B");
  c.fillStyle = sky;
  c.fillRect(0, 0, 360, 740);

  // 2. Soft drifting mist halo behind the center visual
  const hx = 180 + (playing ? cos(t * 0.45) * 16 : 0);
  const hy = 262 + (playing ? sin(t * 0.55) * 12 : 0);
  const halo = c.createRadialGradient(hx, hy, 12, hx, hy, 185 + breath * 15);
  halo.addColorStop(0, rgba(tone.rgb, playing ? 0.34 : 0.14));
  halo.addColorStop(0.55, rgba(tone.rgb, playing ? 0.11 : 0.04));
  halo.addColorStop(1, "rgba(11,13,15,0)");
  c.fillStyle = halo;
  c.fillRect(0, 0, 360, 540);

  // 3. Center motion artwork (5 Horizon Mist variants)
  const v = ((Math.floor(variant || 0) % CENTER_VARIANT_COUNT) + CENTER_VARIANT_COUNT) % CENTER_VARIANT_COUNT;
  if (v === 1) {
    drawVinyl(c, tone, t, b, p);
  } else if (v === 2) {
    drawAurora(c, tone, t, b);
  } else if (v === 3) {
    drawTidal(c, tone, t, b, p);
  } else if (v === 4) {
    drawPendulum(c, tone, t, b);
  } else {
    drawRibbon(c, tone, t, b, p);
  }

  // 4. Tap ripple feedback on sky tap
  if (pulse > 0.01) {
    const r = 64 + (1 - pulse) * 90;
    c.beginPath();
    c.arc(180, 262, r, 0, tau);
    c.strokeStyle = rgba(tone.rgb, pulse * 0.55);
    c.lineWidth = 1.4;
    c.stroke();
  }
}

export function paintTheme(c: Draw, _key: string, p: number, art: number, t: number) {
  paintHorizonMist(c, p, art, t, 0, true, 0);
}

export type TouchMode = "seek" | "swipe" | "tap";

export function themeTouch(_key: string, _x: number, y: number, _p: number, _art: number): TouchMode {
  return y < 500 ? "tap" : "swipe";
}

export function themeSeek(_key: string, x: number, _y: number) {
  return clamp((x - 28) / 304);
}
