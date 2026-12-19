import type { CanvasRenderingContext2D as Draw } from "nsgo";
import { paintHorizonMist } from "./themes";

export type ArtworkFrame = {
  theme: string;
  p: number;
  art: number;
  phase: number;
  amount: number;
  dir: number;
  pulse: number;
  playing?: boolean;
  variant?: number;
};

export function paintArtwork(c: Draw, box: { width: number; height: number }, f: ArtworkFrame) {
  const { p, art, phase, amount, dir, pulse, playing = true, variant = 0 } = f;
  c.save();
  c.scale(box.width / 360, box.height / 740);
  if (amount > 0.001) {
    // Tactile horizontal drift + gentle veil during swipe gesture (no fake mismatched next-track peek)
    c.translate(-dir * amount * 34, 0);
  }
  paintHorizonMist(c, p, art, phase, pulse, playing, variant);
  if (amount > 0.001) {
    c.fillStyle = `rgba(11,13,15,${(amount * 0.45).toFixed(3)})`;
    c.fillRect(-40, 0, 440, 740);
  }
  c.restore();
}
