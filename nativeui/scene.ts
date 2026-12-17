import type { CanvasRenderingContext2D as Draw } from "nsgo";

export const skyWidth = 360;
export const skyHeight = 740;
const horizon = 294;
const TAU = 2 * Math.PI;

const palettes = [
  ["#192539", "#735575", "#df8275", "#ffbb77", "#ffc98d", "#ef9471", "#854d5c", "#2b3345", "#0d1926", "#0c1620", "#fffbd6", "#ffdb95"],
  ["#080e28", "#2b4487", "#4c7bc8", "#bfccfb", "#94bdef", "#5c8cb8", "#355884", "#203358", "#111931", "#10172d", "#fffee7", "#cde9ff"],
  ["#151e28", "#566b77", "#fcbc8f", "#ffd287", "#f7a576", "#d2764c", "#693e40", "#262a34", "#151a23", "#0c131d", "#fff5d5", "#ffdc9b"],
];
const stops = [0, .119, .243, .348, .395, .414, .49, .59, .79, 1];

export function clamp(n: number) { return Math.min(1, Math.max(0, n)); }
export function getSun(p: number, palette: number) {
  return { x: skyWidth * (.145 + .71 * p), y: 278 - 97 * Math.sin(p * Math.PI), r: palette === 1 ? 32 : 47 };
}
export function sunProgress(x: number) { return clamp((x / skyWidth - .145) / .71); }

function seeded(seed: number) {
  return () => (seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 4294967296;
}

const random = seeded(57);
const stars = Array.from({ length: 68 }, () => [random() * 360, random() * 173, .16 + random() * .52]);
const clouds = Array.from({ length: 44 }, () => [
  random() * 430 - 54, 100 + random() * 172, 9 + random() * 93, .26 + random() * .95, random(),
]);
const waves = Array.from({ length: 255 }, () => [
  random() * 380 - 10, Math.pow(random(), 1.65), 2 + random() * 13, random(), random(),
]);
const glints = Array.from({ length: 108 }, () => [
  Math.pow(random(), 2), random() + random() - 1, 1 + random() * 14, random(), random(),
]);
const ridges = [
  [295, 360, 171, 45, -1, 7, .43], [298, 0, 108, 28, 1, 7, .58],
  [304, 360, 124, 39, -1, 7, .84], [317, 0, 81, 35, 1, 7, 1],
  [338, 360, 80, 54, -1, 8, 1], [381, 0, 57, 51, 1, 9, 1],
];

function circle(c: Draw, x: number, y: number, r: number, fill: string) {
  c.beginPath(); c.arc(x, y, r, 0, TAU); c.fillStyle = fill; c.fill();
}

function ridge(c: Draw, shape: number[], color: string) {
  const [base, x, width, height, dir, layer, alpha] = shape;
  const r = seeded(Math.floor(base));
  c.beginPath();
  c.moveTo(x, base);
  for (let i = 0; i <= 36; i++) {
    const f = i / 36;
    const edge = .081 * Math.sin(f * 13.8) + .026 * Math.sin(f * 27) + .01 * Math.sin(f * 54);
    const y = height * ((1 - f) ** .7 * (1 + edge) + Math.sin(f * 5) * .064) + r() * (layer >= 8 ? 2 : 1);
    c.lineTo(x + i / 36 * width * dir, base - Math.max(0, y));
  }
  c.lineTo(x + width * dir, base);
  c.closePath();
  c.globalAlpha = alpha;
  c.fillStyle = color;
  c.fill();
  c.globalAlpha = 1;
}

// Draws the same sun path and three palettes as the approved design with
// bounded native drawing calls. There is no DOM, no HTML Canvas and no WebView.
export function paintSun(c: Draw, p: number, art: number, t: number) {
  const sky = palettes[art] || palettes[0];
  const { x, y, r } = getSun(p, art);
  const g = c.createLinearGradient(0, 0, 0, skyHeight);
  stops.forEach((offset, i) => g.addColorStop(offset, sky[i]));
  c.fillStyle = g;
  c.fillRect(0, 0, skyWidth, skyHeight);

  const halo = c.createRadialGradient(x, y, 0, x, y, 180);
  halo.addColorStop(0, sky[11] + "dc");
  halo.addColorStop(.38, sky[11] + "32");
  halo.addColorStop(1, sky[11] + "00");
  c.fillStyle = halo;
  c.fillRect(0, 0, skyWidth, horizon);
  c.fillStyle = "#061326";
  c.globalAlpha = .48 * (1 - Math.sin(Math.PI * p));
  c.fillRect(0, 0, skyWidth, skyHeight);
  c.globalAlpha = 1;

  c.beginPath();
  for (const [sx, sy, radius] of stars) {
    c.moveTo(sx + radius, sy); c.arc(sx, sy, radius, 0, TAU);
  }
  c.fillStyle = "#fffada72"; c.fill();

  c.save();
  c.beginPath(); c.rect(0, 0, skyWidth, horizon); c.clip();
  circle(c, x, y, r, sky[10]);
  for (const [cx, cy, width, height, kind] of clouds) {
    c.fillStyle = kind > .55 ? "#ffdcac34" : "#b4697c31";
    c.fillRect(cx + 4 * Math.sin(t * .17 + cy), cy, width, height);
  }
  c.restore();

  const bx = [248, 270, 262, 299, 214], by = [142, 128, 149, 123, 155];
  c.strokeStyle = "#352b3ad9";
  c.lineWidth = .85;
  c.lineCap = "round";
  c.beginPath();
  for (let i = 0; i < bx.length; i++) {
    const xx = (bx[i] + t * 1.65 + 56) % 416 - 56;
    const yy = by[i] + Math.sin(t * .8 + i) * 2;
    const w = i === 0 ? 4.7 : 2.8;
    c.moveTo(xx - w, yy - w * .32);
    c.quadraticCurveTo(xx - w * .5, yy - w * .36, xx, yy);
    c.quadraticCurveTo(xx + w * .39, yy - w * .83, xx + w, yy - w * .51);
  }
  c.stroke();

  c.fillStyle = sky[9] + "60"; c.fillRect(0, horizon, skyWidth, .8);
  for (const [wx, depth, width, light, tall] of waves) {
    c.globalAlpha = (.035 + light * .33) * (1 - depth);
    c.fillStyle = light > .48 ? sky[11] : sky[9];
    c.fillRect(wx + Math.sin(t * (.48 + depth) + wx) * 3, horizon + depth * 225, width * (depth * 2 + .3), .28 + tall * 1.18);
  }
  for (const [depth, offset, width, light, tall] of glints) {
    c.globalAlpha = (.09 + light * .70) * (1 - depth);
    c.fillStyle = sky[10];
    c.fillRect(x + offset * (18 + 64 * depth) + 6 * Math.sin(offset * 21 + t * 1.1), horizon + depth * 178, width, .3 + tall * 1.15);
  }
  c.globalAlpha = 1;

  for (const shape of ridges) ridge(c, shape, sky[shape[5]]);
  c.save();
  c.translate(204 + Math.sin(t * .2) * 2, 353 + Math.sin(t * 1.7) * .4);
  c.fillStyle = "#141c29";
  c.beginPath(); c.moveTo(-14, -3); c.lineTo(13, -3); c.lineTo(8, .4); c.lineTo(-8, .4); c.closePath(); c.fill();
  c.fillRect(0, -32, .9, 30);
  c.fillStyle = "#fff0c9";
  c.beginPath(); c.moveTo(-1, -30); c.quadraticCurveTo(-7, -17, -10, -6); c.lineTo(-1, -6); c.closePath(); c.fill();
  c.fillStyle = "#ffd2aa";
  c.beginPath(); c.moveTo(2, -28); c.lineTo(2, -6); c.lineTo(10, -6); c.closePath(); c.fill();
  c.restore();

  const veil = c.createLinearGradient(0, 0, 0, skyHeight);
  veil.addColorStop(0, "#10172636"); veil.addColorStop(.25, "#10172600");
  veil.addColorStop(.58, "#0b142000"); veil.addColorStop(1, "#0b15215b");
  c.fillStyle = veil; c.fillRect(0, 0, skyWidth, skyHeight);
}

// Port the original seven-strip wipe as a native Canvas clip.
export function clipNeighbor(c: Draw, q: number, direction: number) {
  const stripes = [.88, .50, 1.33, .81, 1.15, .62, 1.02];
  c.beginPath();
  stripes.forEach((bias, row) => {
    const width = skyWidth * clamp(q + (bias - 1) * Math.sin(Math.PI * q) * .42);
    c.rect(direction > 0 ? skyWidth - width : 0, row * skyHeight / stripes.length, width, skyHeight / stripes.length + .5);
  });
  c.clip();
}
