import { Canvas } from "nsgo";
import type { CanvasRenderingContext2D as Draw } from "nsgo";

export type Glyph = "down" | "up" | "heart" | "forward" | "backward" | "power" | "sound";

function triangle(c: Draw, a: number, y: number, b: number, yy: number, d: number, y3: number) {
  c.beginPath(); c.moveTo(a, y); c.lineTo(b, yy); c.lineTo(d, y3); c.closePath(); c.fill();
}

export function Icon(props: { glyph: Glyph; tint: string; size?: number; filled?: boolean; fold?: number }) {
  return <Canvas style={{ width: props.size ?? 24, height: props.size ?? 24, pointerEvents: "none" }} draw={(c, box) => {
    c.scale(box.width / 24, box.height / 24);
    c.strokeStyle = c.fillStyle = props.tint; c.lineWidth = 1.5; c.lineJoin = "round"; c.lineCap = "round";
    switch (props.glyph) {
    case "down":
      c.beginPath(); c.moveTo(5, 9); c.lineTo(12, 16); c.lineTo(19, 9); c.stroke(); break;
    case "up":
      c.beginPath(); c.moveTo(5, 15); c.lineTo(12, 8); c.lineTo(19, 15); c.stroke(); break;
    case "heart":
      c.beginPath(); c.moveTo(12, 20.25); c.lineTo(4.1, 12.1);
      c.bezierCurveTo(-.9, 6.7, 6.4, 2.8, 9.9, 6.2); c.lineTo(12, 8.3); c.lineTo(14.1, 6.2);
      c.bezierCurveTo(17.6, 2.8, 24.9, 6.7, 19.9, 12.1); c.closePath();
      if (props.filled) c.fill(); else c.stroke();
      break;
    case "backward":
      c.translate(24, 0); c.scale(-1, 1);
    case "forward":
      triangle(c, 4.6, 5, 4.6, 19, 16.4, 12); c.fillRect(18, 5, 1.65, 14); break;
    case "power": {
      const t = props.fold ?? 0;
      const from = [[7, 4, 20.5, 12, 15.5, 12, 7, 12], [7, 12, 15.5, 12, 20.5, 12, 7, 20]];
      const to = [[6.5, 4, 10.1, 4, 10.1, 20, 6.5, 20], [14, 4, 17.6, 4, 17.6, 20, 14, 20]];
      from.forEach((shape, k) => {
        const path = shape.map((v, i) => v + (to[k][i] - v) * t);
        c.beginPath(); c.moveTo(path[0], path[1]);
        for (let i = 2; i < path.length; i += 2) c.lineTo(path[i], path[i + 1]);
        c.closePath(); c.fill();
      });
      break;
    }
    case "sound":
      [12, 8, 16, 10].forEach((h, i) => c.fillRect(3 + 5.1 * i, 12 - h / 2, 2.4, h)); break;
    }
  }} />;
}
