import type { CanvasRenderingContext2D as Draw } from "nsgo";

export type Spark = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  r: number;
  age: number;
  life: number;
};

export type ProgressPaintOptions = {
  variant: number;
  frac: number;
  playBlend: number;
  dragBlend: number;
  simTime: number;
  tone: { hex: string; rgb: [number, number, number] };
  buffering: boolean;
  waveBars: number[];
  sparks: Spark[];
};

const TAU = Math.PI * 2;

function rgba(rgb: [number, number, number], a: number) {
  return `rgba(${rgb[0]},${rgb[1]},${rgb[2]},${Math.max(0, Math.min(1, a)).toFixed(3)})`;
}

export function buildWaveEnvelope(seed: number): number[] {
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

export function paintProgressBeam(c: Draw, w: number, h: number, opts: ProgressPaintOptions) {
  const pad = 7;
  const trackW = Math.max(1, w - pad * 2);
  const cy = h / 2;
  const { variant, frac, playBlend: pb, dragBlend: db, simTime: t, tone, buffering, waveBars, sparks } = opts;
  const curX = pad + frac * trackW;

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
}
