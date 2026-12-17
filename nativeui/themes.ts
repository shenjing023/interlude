import { Path2D } from "nsgo";
import { dial } from "./draw-fast";
import type { CanvasRenderingContext2D as Draw, CanvasPaint as Paint } from "nsgo";
import { clamp, getSun, paintSun, sunProgress } from "./scene";
import { paintCat } from "./cat-scenes";

export const themeMeta: Record<string,{label:string,subtitle:string,bg:string,fg:string,accent:string}> = {
  sun:{label:"逐日",subtitle:"拖动太阳，或横划换曲",bg:"#152332",fg:"#fff0d6",accent:"#f8a676"},
  back:{label:"倒带",subtitle:"横划磁带换曲 · 声波快进",bg:"#f4f1e7",fg:"#242423",accent:"#b14729"},
  orbit:{label:"星环",subtitle:"沿着粒子环拖动定位",bg:"#080e17",fg:"#e1fbff",accent:"#81edd9"},
  radio:{label:"调频",subtitle:"转动外圈 · 轻点圆心播放",bg:"#1b211e",fg:"#f9f2d9",accent:"#dcf280"},
  coast:{label:"海风",subtitle:"触摸浪面 · 横划换曲",bg:"#102535",fg:"#fff0d6",accent:"#ffc459"},
  moon:{label:"月轨",subtitle:"拖动月亮沿轨道行进",bg:"#191738",fg:"#eeeaff",accent:"#ffdfa7"},
  catape:{label:"磁带",subtitle:"拖动录音带，改变卷盘方向",bg:"#f7e9c9",fg:"#22221d",accent:"#be361f"},
};
export const artTitle:Record<string,string>={sun:"海岸来信",back:"磁带 A 面",orbit:"余辉环线",radio:"夜间频段",coast:"海边耳机",moon:"月亮慢慢走",catape:"橘色录音带"};
const tau=2*Math.PI;
const {sin,cos,abs,hypot}=Math;
function disk(c:Draw,x:number,y:number,r:number,fill:Paint){
 c.beginPath();c.arc(x,y,r,0,tau);c.fillStyle=fill;c.fill();
}
function ring(c:Draw,x:number,y:number,r:number,col:Paint,width=1,first=0,last=tau){
 c.beginPath();c.arc(x,y,r,first,last);c.strokeStyle=col;c.lineWidth=width;c.stroke();
}
function round(c:Draw,x:number,y:number,w:number,h:number,r:number,fill:Paint){
 c.fillStyle=fill;c.beginPath(); c.roundRect(x,y,w,h,r);c.fill();
}
function grad(c:Draw,start:number,end:number,colors:string[]){
 const g=c.createLinearGradient(0,start,0,end);colors.forEach((v,i)=>g.addColorStop(i/(colors.length-1),v));return g;
}
function type(c:Draw,s:string,x:number,y:number,fontsize:number,col:string,weight=500){
 c.font=weight+" "+fontsize+"px monospace";c.textAlign="left";c.fillStyle=col;c.fillText(s,x,y);
}
function tick(c:Draw,x:number,y:number,a:number,r:number,len:number,width:number,color:string){
 c.save();c.translate(x,y);c.rotate(a);c.fillStyle=color;c.fillRect(-width/2,-r,width,len);c.restore();
}
function reel(c:Draw,x:number,y:number,r:number,a:number,light:string){
 c.save();c.translate(x,y);c.rotate(a);
 disk(c,0,0,r,"#241c1b");disk(c,0,0,r*.86,light);disk(c,0,0,r*.66,"#27221f");
 for(let j=0;j<6;j++){c.save();c.rotate(j*tau/6);round(c,-2.8,-r*.77,5.6,r*.35,1,light);c.restore();}
 disk(c,0,0,r*.37,"#181717");c.restore();
}
export function bakeRewindShell(c:Draw,art:number){
 const col=["#ad4b31","#355b8a","#69976f"][art%3];
 round(c,4,8,325,204,13,"#683a2b3b");round(c,0,0,332,205,13,col);
 round(c,4,4,324,197,11,grad(c,0,205,["#ffffff72","#ffffff0a","#1b0c0a55"]));
 round(c,15,12,302,145,9,"#fff8e4");
 c.fillStyle=col;c.fillRect(15,61,302,70);c.fillStyle="#15161622";c.fillRect(15,66,302,65);
 round(c,23,22,32,28,3,"#252421");type(c,"A",32,43,20,"#fff5dc",700);
 type(c,["ORANGE POP","VELVET MOON","LATE SUMMER"][art%3],65,44,17,"#252421",700);
 type(c,"C60",267,41,17,"#252421",700);
 round(c,50,73,230,62,31,"#211c1b");round(c,125,86,82,35,3,"#b2a489");
 type(c,"TYPE I",27,146,7,"#232220");type(c,"STEREO",264,146,7,"#232220");
 c.beginPath();c.moveTo(50,201);c.lineTo(66,163);c.lineTo(265,163);c.lineTo(282,201);c.closePath();c.fillStyle="#60332552";c.fill();
 c.fillStyle="#fff0d12e";c.fill(cassetteGrooves());
 for(const [x,y] of [[11,10],[321,10],[11,195],[321,195],[165,180]]){
  disk(c,x,y,5,"#392422");disk(c,x,y,3.8,"#c4bfb1");c.fillStyle="#66534a";c.fillRect(x-2,y-.5,4,1);
 }

}
export function bakeRewindReel(c:Draw){reel(c,0,0,28,0,"#e9dfc4");}
let measureMarks:Path2D|undefined;
function rewind(c:Draw,p:number,art:number,t:number){
 c.fillStyle=grad(c,0,740,["#fbfaf4","#f6f3eb","#e7e5df"]);c.fillRect(0,0,360,740);
 type(c,"INTERLUDE SOUND EQUIPMENT",26,137,9,"#716a5e");
 type(c,"SIDE A / STEREO",26,157,12,"#4f4a42",700);
 c.save();c.translate(180,317);c.rotate(-.083+sin(t*.72)*.011);c.translate(-166,-101);
 const plate="asset:perf/rewind-0.webp";
 c.drawImage(plate,art%3*360,0,360,242,-14,-12,360,242);
 c.save();c.beginPath();c.rect(125,86,82,35);c.clip();
 disk(c,89,102,39+30*(1-p),"#4e3428");disk(c,243,102,39+30*p,"#4e3428");c.restore();
 if(!measureMarks){measureMarks=new Path2D();for(let i=0;i<13;i++)measureMarks.rect(130+i*6,86,1,i%3===0?8:4);}
 c.fillStyle="#ffedd480";c.fill(measureMarks);
 for(const [x,angle] of [[92,-p*38-t*1.3],[240,-p*54-t*1.5]]){
  c.save();c.translate(x,104);c.rotate(angle);c.drawImage(plate,0,242,62,62,-31,-31,62,62);c.restore();
 }
 c.restore();
}
function orbit(c:Draw,p:number,art:number,t:number){
 const bright=["#a7fee8","#ffbb7a","#b588ff"][art%3];
 const halo=c.createRadialGradient(178,281,24,178,281,298);
 halo.addColorStop(0,"#153344");halo.addColorStop(.59,"#0b1720");halo.addColorStop(1,"#070b13");
 c.fillStyle=halo;c.fillRect(0,0,360,740);
 c.save();c.translate(180,280);
 const src="asset:perf/orbit-"+(art%3)+".webp";
 // Twelve original-art samples; interpolate at the UI clock, not at the sample rate.
 const q=(.5-.5*cos(t*1.28+p*2.7))*11;
 const one=Math.floor(q),two=Math.min(11,one+1),mix=q-one;
 const blit=(i:number,a:number)=>{
  if(a<=.004)return;
  c.globalAlpha=a;
  c.drawImage(src,i%4*328,Math.floor(i/4)*328,328,328,-164,-164,328,328);
 };
 blit(one,1-mix);blit(two,mix);
 c.globalAlpha=1;
 dial(c,"orbit",p,art);
 const a=(p-.25)*tau;const x=157*cos(a),y=157*sin(a);
 const bloom=c.createRadialGradient(x,y,2,x,y,12);
 bloom.addColorStop(0,bright+"84");bloom.addColorStop(1,bright+"00");
 disk(c,x,y,12,bloom);disk(c,x,y,5.6,bright);disk(c,x,y,2.1,"#0d151c");c.restore();
}
let grooves:Path2D|undefined;
function aperture(c:Draw,p:number,art:number){
 const width=251*p;
 if(width>0)c.drawImage("asset:perf/radio-0.webp",53,742+(art%3)*6,width,4,53,178.9,width,4);
}
function cassetteGrooves(){
 if(!grooves){grooves=new Path2D();for(let i=0;i<38;i++)grooves.rect(68+5*i,170,.8,23);}
 return grooves;
}
export function bakeRadioShell(c:Draw){
 c.fillStyle=grad(c,0,740,["#272c28","#1b201d","#111716"]);c.fillRect(0,0,360,740);
 round(c,21,116,318,339,23,grad(c,113,455,["#454743","#262a28","#343731"]));
 round(c,25,120,310,331,21,"#161a17");
 round(c,40,134,280,54,9,grad(c,130,187,["#1f3321","#263722","#192d1c"]));
 const lcd="#caf5a1";
 type(c,"STEREO",253,154,8,lcd,700);type(c,"TUNE",259,170,8,"#9bae73",700);
 const x=180,y=312;
 disk(c,x,y,116,"#121511"); disk(c,x,y,112,"#52534a");disk(c,x,y,108,"#252825");
 disk(c,x,y,87,grad(c,y-87,y+87,["#98998b","#353934","#141716","#5b6255"]));
 disk(c,x,y,79,"#3d413b");
 for(let i=0;i<13;i++)ring(c,x,y,76-i*2.2,i%2===0?"#595e51":"#242a25",.7);
 disk(c,x,y,49,grad(c,y-50,y+50,["#444943","#191e1a"]));
 ring(c,x,y,49,"#777c6b",1);
 type(c,"INTERLUDE / FM RECEIVER",204,428,7,"#8d9d83",700);

}
function radio(c:Draw,p:number,art:number,t:number){
 const colors=["#daf978","#ffc980","#95f1dc"],lcd=colors[art%3];
 c.drawImage("asset:perf/radio-0.webp",0,0,360,740,0,0,360,740);
 aperture(c,p,art);dial(c,"radio",p,art);
 type(c,"FM  "+(87.5+20.5*p).toFixed(1),56,170,24,lcd,700);
 const x=180,y=312;
 const a=(-.375+.75*p)*tau;
 tick(c,x,y,a,74,14,4,lcd);disk(c,x+98*sin(a),y-98*cos(a),2.5,lcd);
 c.fillStyle=lcd;c.beginPath();c.moveTo(x-6,y-9);c.lineTo(x+10,y);c.lineTo(x-6,y+9);c.closePath();c.fill();
 for(let i=0;i<8;i++){const h=2+5*abs(sin(t*4+i));c.fillStyle="#a5be7d95";c.fillRect(53+i*5,424-h,2,h);}
}
export function paintTheme(c:Draw,key:string,p:number,art:number,t:number){
 switch(key){
  case "back":rewind(c,p,art,t);break;
  case "orbit":orbit(c,p,art,t);break;
  case "radio":radio(c,p,art,t);break;
  case "coast":case "moon":case "catape":paintCat(c,key,p,art,t);break;
  default:paintSun(c,p,art,t);
 }
}
export type TouchMode="seek"|"swipe"|"tap";
export function themeTouch(key:string,x:number,y:number,p:number,art:number):TouchMode{
 if(key==="sun"){const s=getSun(p,art);return hypot(x-s.x,y-s.y)<=s.r+13?"seek":"swipe";}
 if(key==="orbit"||key==="moon"){
  const cy=key==="orbit"?280:255, r=key==="orbit"?157:140;
  return abs(hypot(x-180,y-cy)-r)<32?"seek":"swipe";
 }
 if(key==="radio"){
  const r=hypot(x-180,y-312);
  return r<48?"tap":r<=116?"seek":"swipe";
 }
 if(key==="catape"){return y>235&&y<428?"seek":"swipe";}
 if(key==="coast"){return y>340&&y<420?"tap":"swipe";}
 return "swipe";
}
export function themeSeek(key:string,x:number,y:number){
 if(key==="sun")return sunProgress(x);
 if(key==="catape")return clamp((x-38)/284);
 const cy=key==="radio"?312:key==="orbit"?280:255;
 const angle=Math.atan2(x-180,cy-y)/tau;
 if(key==="radio")return clamp((angle+.375)/.75);
 return (angle+1)%1;
}
