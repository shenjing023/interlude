import { Path2D } from "nsgo";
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

const cloudRandom=(()=>{let seed=57;const r=()=> (seed=(Math.imul(seed,1664525)+1013904223)>>>0)/4294967296;
 for(let i=0;i<68*3;i++)r();return r;})();
const clouds=Array.from({length:44},()=>[cloudRandom()*430-54,100+cloudRandom()*172,9+cloudRandom()*93,.26+cloudRandom()*.95,cloudRandom()]);
let cloudPaths:Path2D[]|undefined;
function sheets(){
 if(!cloudPaths){
  cloudPaths=[new Path2D(),new Path2D()];
  for(const [x,y,w,h,k] of clouds)cloudPaths[k>.55?0:1].rect(x,y,w,h);
 }
 return cloudPaths;
}

function circle(c: Draw, x: number, y: number, r: number, fill: string) {
  c.beginPath(); c.arc(x, y, r, 0, TAU); c.fillStyle = fill; c.fill();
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

  const masks=sheets();
  const texture="asset:perf/sun-"+(art%3)+".webp";
  c.drawImage(texture,0,232,360,174,0,0,360,174);
  c.save();
  c.beginPath();c.rect(0,0,skyWidth,horizon);c.clip();
  circle(c,x,y,r,sky[10]);
  c.save();c.translate(4*Math.sin(t*.17),0);c.fillStyle="#ffdcac34";c.fill(masks[0]);c.restore();
  c.save();c.translate(4*Math.sin(t*.17+1),0);c.fillStyle="#b4697c31";c.fill(masks[1]);c.restore();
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

  c.fillStyle=sky[9]+"60";c.fillRect(0,horizon,skyWidth,.8);
  // Three independently drifting water layers and a sun-aligned reflection.
  for(let band=0;band<3;band++)c.drawImage(texture,0,band*76,384,76,-12+2.5*Math.sin(t*(.5+band*.23)+band),horizon+band*76,384,76);
  c.drawImage(texture,384,0,192,180,x-96+4*Math.sin(t*1.1),horizon,192,180);

  c.drawImage(texture,0,407,360,157,0,228,360,157);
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
