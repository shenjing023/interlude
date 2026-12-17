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
const random=(()=>{let s=419;return()=> (s=(Math.imul(s,1664525)+1013904223)>>>0)/4294967296})();
const motes=Array.from({length:420},()=>[random()*tau,random(),random()]);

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
function rewind(c:Draw,p:number,art:number,t:number){
 const col=["#ad4b31","#355b8a","#69976f"][art%3];
 c.fillStyle=grad(c,0,740,["#fbfaf4","#f6f3eb","#e7e5df"]);c.fillRect(0,0,360,740);
 type(c,"INTERLUDE SOUND EQUIPMENT",26,137,9,"#716a5e");
 type(c,"SIDE A / STEREO",26,157,12,"#4f4a42",700);
 c.save();c.translate(180,317);c.rotate(-.083+sin(t*.72)*.011);c.translate(-166,-101);
 round(c,4,8,325,204,13,"#683a2b3b");round(c,0,0,332,205,13,col);
 round(c,4,4,324,197,11,grad(c,0,205,["#ffffff72","#ffffff0a","#1b0c0a55"]));
 round(c,15,12,302,145,9,"#fff8e4");
 c.fillStyle=col;c.fillRect(15,61,302,70);c.fillStyle="#15161622";c.fillRect(15,66,302,65);
 round(c,23,22,32,28,3,"#252421");type(c,"A",32,43,20,"#fff5dc",700);
 type(c,["ORANGE POP","VELVET MOON","LATE SUMMER"][art%3],65,44,17,"#252421",700);
 type(c,"C60",267,41,17,"#252421",700);
 round(c,50,73,230,62,31,"#211c1b");round(c,125,86,82,35,3,"#b2a489");
 c.save();c.beginPath();c.rect(125,86,82,35);c.clip();disk(c,89,102,39+30*(1-p),"#4e3428");disk(c,243,102,39+30*p,"#4e3428");c.restore();
 for(let i=0;i<13;i++){c.fillStyle="#ffedd480";c.fillRect(130+i*6,86,1,i%3===0?8:4);}
 reel(c,92,104,28,-p*38-t*1.3,"#e9dfc4");reel(c,240,104,28,-p*54-t*1.5,"#e9dfc4");
 type(c,"TYPE I",27,146,7,"#232220");type(c,"STEREO",264,146,7,"#232220");
 c.beginPath();c.moveTo(50,201);c.lineTo(66,163);c.lineTo(265,163);c.lineTo(282,201);c.closePath();c.fillStyle="#60332552";c.fill();
 for(let i=0;i<38;i++){c.fillStyle="#fff0d12e";c.fillRect(68+5*i,170,.8,23);}
 for(const [x,y] of [[11,10],[321,10],[11,195],[321,195],[165,180]]){
  disk(c,x,y,5,"#392422");disk(c,x,y,3.8,"#c4bfb1");c.fillStyle="#66534a";c.fillRect(x-2,y-.5,4,1);
 }
 c.restore();
}
function orbit(c:Draw,p:number,art:number,t:number){
 const colors=[["#a7fee8","#3fddda","#5ea5ff","#b4c6ff","#81eeca"],["#ffbb7a","#ff8057","#fd5e95","#fbf7bf","#ffa06e"],["#b588ff","#8177ff","#b8efff","#f3acff","#a8a2ff"]][art%3];
 const halo=c.createRadialGradient(178,281,24,178,281,298);
 halo.addColorStop(0,"#153344");halo.addColorStop(.59,"#0b1720");halo.addColorStop(1,"#070b13");
 c.fillStyle=halo;c.fillRect(0,0,360,740);
 c.save();c.translate(180,280);const f=.7+t*.65+p*2.7;
 const g=c.createLinearGradient(-115,-100,130,110);colors.forEach((v,i)=>g.addColorStop(i/4,v));
 for(let j=0;j<motes.length;j++){const [v,u,z]=motes[j];const r=76+u*70+9*cos(v*3+f);disk(c,r*cos(v),r*sin(v),.15+z**4*.86,colors[j%4]+(j%3?"43":"84"));}
 for(let j=0;j<38;j++){
  const a=j/38*tau;c.beginPath();
  for(let k=0;k<=92;k++){const z=k/92*tau,r=103+15*sin(3*z+f)+23*sin(2*z+a-f*.85)+9*cos(5*z-a+.6)+7*sin(4*z+2*a+f*.7),v=z+.16*cos(a+3*z+f);
   const x=r*cos(v),y=r*sin(v);if(k)c.lineTo(x,y);else c.moveTo(x,y);
  }
  c.strokeStyle=g;c.lineWidth=.48+.16*sin(a+f);c.globalAlpha=.23+.09*sin(a+f);c.stroke();
 }
 c.globalAlpha=1;
 for(let i=0;i<96;i++)tick(c,0,0,i/96*tau,159,i%8===0?8:3.3,1,i/96<=p?colors[0]:"#94afc861");
 const a=(p-.25)*tau;const x=157*cos(a),y=157*sin(a);
 for(let i=11;i>=5;i-=2)disk(c,x,y,i,colors[0]+"29");
 disk(c,x,y,5.6,colors[0]);disk(c,x,y,2.1,"#0d151c");c.restore();
}
function radio(c:Draw,p:number,art:number,t:number){
 const colors=["#daf978","#ffc980","#95f1dc"],lcd=colors[art%3];
 c.fillStyle=grad(c,0,740,["#272c28","#1b201d","#111716"]);c.fillRect(0,0,360,740);
 round(c,21,116,318,339,23,grad(c,113,455,["#454743","#262a28","#343731"]));
 round(c,25,120,310,331,21,"#161a17");
 round(c,40,134,280,54,9,grad(c,130,187,["#1f3321","#263722","#192d1c"]));
 type(c,"FM  "+(87.5+20.5*p).toFixed(1),56,170,24,lcd,700);
 type(c,"STEREO",253,154,8,lcd,700);type(c,"TUNE",259,170,8,"#9bae73",700);
 for(let i=0;i<46;i++){c.fillStyle=i/46<p?lcd:"#78876163";c.fillRect(53+i*5.45,179,.8,3);}
 const x=180,y=312;
 disk(c,x,y,116,"#121511"); disk(c,x,y,112,"#52534a");disk(c,x,y,108,"#252825");
 for(let i=0;i<=72;i++)tick(c,x,y,(-.375+.75*i/72)*tau,105,i%8===0?9:4,i%8===0?1.6:.85,i/72<=p?lcd:"#777e71");
 disk(c,x,y,87,grad(c,y-87,y+87,["#98998b","#353934","#141716","#5b6255"]));
 disk(c,x,y,79,"#3d413b");
 for(let i=0;i<13;i++)ring(c,x,y,76-i*2.2,i%2===0?"#595e51":"#242a25",.7);
 disk(c,x,y,49,grad(c,y-50,y+50,["#444943","#191e1a"]));
 ring(c,x,y,49,"#777c6b",1);
 const a=(-.375+.75*p)*tau;
 tick(c,x,y,a,74,14,4,lcd);disk(c,x+98*sin(a),y-98*cos(a),2.5,lcd);
 c.fillStyle=lcd;c.beginPath();c.moveTo(x-6,y-9);c.lineTo(x+10,y);c.lineTo(x-6,y+9);c.closePath();c.fill();
 for(let i=0;i<8;i++){const h=2+5*abs(sin(t*4+i));c.fillStyle="#a5be7d95";c.fillRect(53+i*5,424-h,2,h);}
 type(c,"INTERLUDE / FM RECEIVER",204,428,7,"#8d9d83",700);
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
