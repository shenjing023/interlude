import type { CanvasRenderingContext2D as Draw } from "nsgo";
import { clamp } from "./scene";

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

// Keep themeMeta & artTitle exports mapped to the single fixed theme for full compatibility
export const themeMeta: Record<string, { label: string; subtitle: string; bg: string; fg: string; accent: string }> = {
  sun: singleTheme,
  back: singleTheme,
  orbit: singleTheme,
  radio: singleTheme,
  coast: singleTheme,
  moon: singleTheme,
  catape: singleTheme,
};

export const artTitle: Record<string, string> = {
  sun: "雾窗地平",
  back: "雾窗地平",
  orbit: "雾窗地平",
  radio: "雾窗地平",
  coast: "雾窗地平",
  moon: "雾窗地平",
  catape: "雾窗地平",
};

const tau = Math.PI * 2;
const { sin, cos } = Math;

function rgba(rgb: [number, number, number], a: number) {
  return `rgba(${rgb[0]},${rgb[1]},${rgb[2]},${a.toFixed(3)})`;
}

export function paintHorizonMist(c: Draw, p: number, art: number, t: number, pulse = 0, playing = true) {
  const tone = mistToneFor(art);
  const breath = playing ? sin(t * 0.85) : 0;

  // 1. Deep architectural sky-to-night gradient
  const sky = c.createLinearGradient(0, 0, 0, 740);
  sky.addColorStop(0, rgba(tone.rgb, playing ? 0.25 + breath * 0.03 : 0.1));
  sky.addColorStop(0.56, "#0B0D0F");
  sky.addColorStop(1, "#08090B");
  c.fillStyle = sky;
  c.fillRect(0, 0, 360, 740);

  // 2. Soft drifting mist halo behind the central window
  const hx = 180 + (playing ? cos(t * 0.45) * 14 : 0);
  const hy = 250 + (playing ? sin(t * 0.55) * 10 : 0);
  const halo = c.createRadialGradient(hx, hy, 12, hx, hy, 175 + breath * 14);
  halo.addColorStop(0, rgba(tone.rgb, playing ? 0.34 : 0.14));
  halo.addColorStop(0.5, rgba(tone.rgb, playing ? 0.11 : 0.04));
  halo.addColorStop(1, "rgba(11,13,15,0)");
  c.fillStyle = halo;
  c.fillRect(0, 0, 360, 520);

  // 3. Minimalist floating frosted window tile in the upper sky
  const winSize = playing ? 112 + breath * 1.6 : 104;
  const wx = 180 - winSize / 2;
  const wy = 248 - winSize / 2;

  c.save();
  // Soft shadow under the floating window
  c.fillStyle = "rgba(0,0,0,0.42)";
  c.beginPath();
  c.roundRect(wx - 2, wy + 12, winSize + 4, winSize + 4, 16);
  c.fill();

  // Clip window interior
  c.beginPath();
  c.roundRect(wx, wy, winSize, winSize, 14);
  c.clip();

  // Window sky + sea reflection
  const wGrad = c.createLinearGradient(0, wy, 0, wy + winSize);
  wGrad.addColorStop(0, tone.deep);
  wGrad.addColorStop(0.52, rgba(tone.rgb, 0.72));
  wGrad.addColorStop(0.56, "#E8E6DF");
  wGrad.addColorStop(0.64, rgba(tone.rgb, 0.45));
  wGrad.addColorStop(1, "#0B0D0F");
  c.fillStyle = wGrad;
  c.fillRect(wx, wy, winSize, winSize);

  // Subtle moving light sun/beam inside window synced to playback progress
  const sunX = wx + 18 + clamp(p) * (winSize - 36);
  const sunY = wy + winSize * 0.52;
  const sunGlow = c.createRadialGradient(sunX, sunY, 2, sunX, sunY, 34);
  sunGlow.addColorStop(0, "rgba(255,248,236,0.92)");
  sunGlow.addColorStop(0.45, rgba(tone.rgb, 0.45));
  sunGlow.addColorStop(1, "rgba(255,255,255,0)");
  c.fillStyle = sunGlow;
  c.fillRect(wx, wy, winSize, winSize);

  // Water shimmer lines below horizon inside window
  c.fillStyle = "rgba(232,230,223,0.18)";
  for (let i = 0; i < 4; i++) {
    const ry = sunY + 10 + i * 9;
    const rw = (28 - i * 4) + sin(t * 1.6 + i) * 4;
    c.fillRect(sunX - rw / 2, ry, rw, 1.2);
  }
  c.restore();

  // Hairline glass border around the window
  c.beginPath();
  c.roundRect(wx, wy, winSize, winSize, 14);
  c.strokeStyle = playing ? "rgba(232,230,223,0.22)" : "rgba(232,230,223,0.1)";
  c.lineWidth = 1;
  c.stroke();

  // 4. Tap ripple feedback on sky tap
  if (pulse > 0.01) {
    const r = 64 + (1 - pulse) * 90;
    c.beginPath();
    c.arc(180, 248, r, 0, tau);
    c.strokeStyle = rgba(tone.rgb, pulse * 0.55);
    c.lineWidth = 1.4;
    c.stroke();
  }
}

export function paintTheme(c: Draw, _key: string, p: number, art: number, t: number) {
  paintHorizonMist(c, p, art, t, 0, true);
}

export type TouchMode = "seek" | "swipe" | "tap";

export function themeTouch(_key: string, _x: number, y: number, _p: number, _art: number): TouchMode {
  return y < 500 ? "tap" : "swipe";
}

export function themeSeek(_key: string, x: number, _y: number) {
  return clamp((x - 28) / 304);
}
