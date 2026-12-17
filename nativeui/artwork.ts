import type { CanvasRenderingContext2D as Draw } from "nsgo";
import { clipNeighbor } from "./scene";
import { paintTheme } from "./themes";
export type ArtworkFrame = { theme:string; p:number; art:number; phase:number; amount:number; dir:number; pulse:number };
export function paintArtwork(c:Draw,box:{width:number;height:number},f:ArtworkFrame){
 const {theme,p,art,phase,amount,dir,pulse}=f;
 c.save();c.scale(box.width/360,box.height/740);
 paintTheme(c,theme,p,art,phase+pulse*.6);
 if(amount>0){
  c.save();
  if(theme==="sun")clipNeighbor(c,amount,dir);
  else if(theme==="orbit"||theme==="moon"){
   c.beginPath();c.arc(180,281,Math.max(1,amount*455),0,Math.PI*2);c.clip();
  }else{
   const w=amount*360;c.beginPath();c.rect(dir>0?360-w:0,0,w,740);c.clip();
  }
  paintTheme(c,theme,0,(art+dir+3)%3,0);
  c.restore();
 }
 if(pulse>0&&theme==="coast"){
  c.beginPath();c.ellipse(180,378,170*(1-pulse)+4,15*(1-pulse)+2,0,0,Math.PI*2);
  c.globalAlpha=pulse*.8;c.lineWidth=2;c.strokeStyle="#ffe19f";c.stroke();c.globalAlpha=1;
 }
 c.restore();
}
