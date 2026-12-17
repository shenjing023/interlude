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
};

export function paintArtwork(c: Draw, box: { width: number; height: number }, f: ArtworkFrame) {
  const { p, art, phase, amount, dir, pulse, playing = true } = f;
  c.save();
  c.scale(box.width / 360, box.height / 740);
  paintHorizonMist(c, p, art, phase, pulse, playing);
  if (amount > 0) {
    c.save();
    const w = amount * 360;
    c.beginPath();
    c.rect(dir > 0 ? 360 - w : 0, 0, w, 740);
    c.clip();
    paintHorizonMist(c, 0, (art + dir + 6) % 6, 0, 0, playing);
    c.restore();
  }
  c.restore();
}
