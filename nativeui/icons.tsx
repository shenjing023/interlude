import { Canvas } from "nsgo";
import type { CanvasRenderingContext2D as Draw } from "nsgo";

export type Glyph = "down" | "up" | "heart" | "heartbeat" | "forward" | "backward" | "power" | "sound" | "headphone" | "left" | "right" | "close" | "more" | "plus" | "home" | "search" | "local" | "settings" | "queue" | "clock" | "today" | "album" | "cloud" | "account" | "connect" | "repeat" | "repeat-one" | "shuffle";

function triangle(c: Draw, a: number, y: number, b: number, yy: number, d: number, y3: number) {
  c.beginPath(); c.moveTo(a, y); c.lineTo(b, yy); c.lineTo(d, y3); c.closePath(); c.fill();
}

export function Icon(props: { glyph: Glyph; tint: string; size?: number; filled?: boolean; fold?: number }) {
  return <Canvas style={{ width: props.size ?? 24, height: props.size ?? 24, pointerEvents: "none" }} draw={(c, box) => {
    c.scale(box.width / 24, box.height / 24);
    c.strokeStyle = c.fillStyle = props.tint; c.lineWidth = 1.5; c.lineJoin = "round"; c.lineCap = "round";
    switch (props.glyph) {
    case "left":
    case "right":
      if(props.glyph==="left"){c.translate(24,0);c.scale(-1,1)}
      c.beginPath();c.moveTo(9,5);c.lineTo(16,12);c.lineTo(9,19);c.stroke();break;
    case "close":
      c.beginPath();c.moveTo(6,6);c.lineTo(18,18);c.moveTo(18,6);c.lineTo(6,18);c.stroke();break;
    case "more":
      [5,12,19].forEach(x=>{c.beginPath();c.arc(x,12,1.45,0,Math.PI*2);c.fill()});break;
    case "plus":
      c.beginPath();c.moveTo(4,12);c.lineTo(20,12);c.moveTo(12,4);c.lineTo(12,20);c.stroke();break;
    case "home":
      c.beginPath();c.moveTo(3,10);c.lineTo(12,2.8);c.lineTo(21,10);c.lineTo(21,20);c.lineTo(3,20);c.closePath();c.stroke();
      c.beginPath();c.moveTo(9,16);c.lineTo(15,16);c.stroke();break;
    case "search":
      c.beginPath();c.arc(10.5,10.5,7.2,0,Math.PI*2);c.stroke();
      c.beginPath();c.moveTo(16,16);c.lineTo(21,21);c.stroke();break;
    case "local":
      c.beginPath();c.moveTo(4,3);c.lineTo(4,21);c.moveTo(9,3);c.lineTo(9,21);c.moveTo(14,4);c.lineTo(20,20);c.stroke();break;
    case "settings":
    case "connect":
      [7,17].forEach((y,i)=>{const x=i?15:9;c.beginPath();c.moveTo(3,y);c.lineTo(x-3,y);c.moveTo(x+3,y);c.lineTo(21,y);c.stroke();
      c.beginPath();c.arc(x,y,2.8,0,Math.PI*2);c.stroke()});break;
    case "queue":
      [6,12,18].forEach((y,i)=>{c.beginPath();c.moveTo(3,y);c.lineTo(i?12:21,y);c.stroke()});
      triangle(c,16,11,16,19,22,15);break;
    case "clock":
    case "today":
      c.beginPath();c.arc(12,12,8.9,0,Math.PI*2);c.stroke();
      if(props.glyph==="clock"){c.beginPath();c.moveTo(12,7);c.lineTo(12,12);c.lineTo(16,14);c.stroke();}
      else{triangle(c,10,8,10,16,16,12);}break;
    case "album":
      c.beginPath();c.roundRect(3,3,18,18,3);c.stroke();
      c.beginPath();c.arc(12,12,5,0,Math.PI*2);c.stroke();
      c.beginPath();c.arc(12,12,1.3,0,Math.PI*2);c.fill();break;
    case "cloud":
      c.beginPath();c.moveTo(6,18);c.bezierCurveTo(.4,18,1,9,6,10);c.bezierCurveTo(7,2,18,3,18,10);
      c.bezierCurveTo(23,10,23,18,18,18);c.closePath();c.stroke();break;
    case "account":
      c.beginPath();c.arc(12,7,4,0,Math.PI*2);c.stroke();c.beginPath();c.moveTo(4,21);c.bezierCurveTo(4,12,20,12,20,21);c.stroke();break;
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
    case "heartbeat":
      c.beginPath(); c.moveTo(12, 20.25); c.lineTo(4.1, 12.1);
      c.bezierCurveTo(-.9, 6.7, 6.4, 2.8, 9.9, 6.2); c.lineTo(12, 8.3); c.lineTo(14.1, 6.2);
      c.bezierCurveTo(17.6, 2.8, 24.9, 6.7, 19.9, 12.1); c.closePath(); c.stroke();
      c.beginPath(); c.moveTo(7.2, 12.4); c.lineTo(9.8, 12.4); c.lineTo(11.1, 9.4); c.lineTo(12.9, 15.1); c.lineTo(14.3, 12.4); c.lineTo(16.8, 12.4); c.stroke();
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
    case "headphone":
      c.beginPath(); c.arc(12, 12.5, 7.5, Math.PI, 0); c.stroke();
      c.beginPath(); c.roundRect(3.2, 12.2, 3.6, 6.8, 1.8); c.stroke();
      c.beginPath(); c.roundRect(17.2, 12.2, 3.6, 6.8, 1.8); c.stroke();
      break;
    case "repeat":
    case "repeat-one":
      c.beginPath(); c.moveTo(4, 11); c.lineTo(4, 8); c.quadraticCurveTo(4, 6, 6, 6); c.lineTo(19, 6); c.stroke();
      c.beginPath(); c.moveTo(16.5, 3.5); c.lineTo(19.5, 6); c.lineTo(16.5, 8.5); c.stroke();
      c.beginPath(); c.moveTo(20, 13); c.lineTo(20, 16); c.quadraticCurveTo(20, 18, 18, 18); c.lineTo(5, 18); c.stroke();
      c.beginPath(); c.moveTo(7.5, 15.5); c.lineTo(4.5, 18); c.lineTo(7.5, 20.5); c.stroke();
      if (props.glyph === "repeat-one") {
        c.beginPath(); c.moveTo(11, 10.2); c.lineTo(12.4, 9); c.lineTo(12.4, 15); c.moveTo(11, 15); c.lineTo(13.8, 15); c.stroke();
      }
      break;
    case "shuffle":
      c.beginPath(); c.moveTo(3.5, 7); c.lineTo(7.5, 7); c.bezierCurveTo(11, 7, 12.5, 17, 16, 17); c.lineTo(20, 17); c.stroke();
      c.beginPath(); c.moveTo(17.5, 14.5); c.lineTo(20, 17); c.lineTo(17.5, 19.5); c.stroke();
      c.beginPath(); c.moveTo(3.5, 17); c.lineTo(7.5, 17); c.bezierCurveTo(11, 17, 12.5, 7, 16, 7); c.lineTo(20, 7); c.stroke();
      c.beginPath(); c.moveTo(17.5, 4.5); c.lineTo(20, 7); c.lineTo(17.5, 9.5); c.stroke();
      break;
    }
  }} />;
}
