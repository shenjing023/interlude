import { Path2D } from "nsgo";
import type { CanvasRenderingContext2D as Draw } from "nsgo";

const TAU=Math.PI*2;

const dialMasks="asset:perf/dials-0.webp";
export function dial(c:Draw,key:"orbit"|"radio"|"moon",p:number,art=0){
 const cfg=key==="orbit"?[0,0,0,TAU,0]
  :key==="radio"?[180,312,-.375*TAU,.75*TAU,1]
  :[187,276,0,TAU,2];
 const [x,y,start,sweep,cell]=cfg;
 const image=(col:number)=>c.drawImage(dialMasks,col*328,cell*328,328,328,x-164,y-164,328,328);
 image(0);
 if(p<=0)return;
 c.save();c.beginPath();c.moveTo(x,y);
 c.arc(x,y,163,start-Math.PI/2,start-Math.PI/2+sweep*p);
 c.closePath();c.clip();image(art%3+1);c.restore();
}
const waveformCache=new Map<number,Path2D>();
export function waveform(c:Draw,w:number,h:number,q:number,fg:string,accent:string){
 const normalized=Math.round(w);
 let shape=waveformCache.get(normalized);
 if(!shape){
  shape=new Path2D();
  for(let i=0;i<62;i++){
   const size=3+9*Math.abs(Math.sin(.3+i*.21)*Math.sin(.7+i*1.6));
   shape.rect(i*w/62,-size,2,size*2);
  }
  if(waveformCache.size>=4)waveformCache.clear();
  waveformCache.set(normalized,shape);
 }
 const x=w*q;
 c.save();c.translate(0,h/2);
 c.globalAlpha=.27;c.fillStyle=fg;c.fill(shape);c.globalAlpha=1;
 c.save();c.beginPath();c.rect(0,-18,x,36);c.clip();c.fillStyle=accent;c.fill(shape);c.restore();
 c.fillStyle=fg;c.fillRect(x-1,-13,2,26);c.restore();
}
