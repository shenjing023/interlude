import { bakeCoastCat,bakeCoastWater,bakeMoonFigure,bakeTapeShell,bakeTapeReel,bakeTapeStar } from "../../nativeui/cat-scenes";
import { bakeRewindShell,bakeRewindReel,bakeRadioShell } from "../../nativeui/themes";
// Offline compositor textures made from our original artwork's procedural settings.
const tau=Math.PI*2;
const {sin,cos}=Math;
function seeded(initial:number){let s=initial;return()=> (s=(Math.imul(s,1664525)+1013904223)>>>0)/4294967296;}
function disk(c:CanvasRenderingContext2D,x:number,y:number,r:number,color:string){c.fillStyle=color;c.beginPath();c.arc(x,y,r,0,tau);c.fill();}
const random=seeded(419);
const motes=Array.from({length:420},()=>[random()*tau,random(),random()]);
const orbitColors=[["#a7fee8","#3fddda","#5ea5ff","#b4c6ff","#81eeca"],["#ffbb7a","#ff8057","#fd5e95","#fbf7bf","#ffa06e"],["#b588ff","#8177ff","#b8efff","#f3acff","#a8a2ff"]];
const swatches=[["#0c1620","#ffdb95","#fffbd6"],["#10172d","#cde9ff","#fffee7"],["#0c131d","#ffdc9b","#fff5d5"]];
const rand=seeded(57);
const stars=Array.from({length:68},()=>[rand()*360,rand()*173,.16+rand()*.52]);
for(let j=0;j<44*5;j++)rand();
const waves=Array.from({length:255},()=>[rand()*380-10,Math.pow(rand(),1.65),2+rand()*13,rand(),rand()]);
const glints=Array.from({length:108},()=>[Math.pow(rand(),2),rand()+rand()-1,1+rand()*14,rand(),rand()]);
const hills=[
 [295,360,171,45,-1,0,.43],[298,0,108,28,1,0,.58],
 [304,360,124,39,-1,0,.84],[317,0,81,35,1,0,1],
 [338,360,80,54,-1,1,1],[381,0,57,51,1,2,1],
];
const cliffColors=[["#2b3345","#0d1926","#0c1620"],["#203358","#111931","#10172d"],["#262a34","#151a23","#0c131d"]];
function hillsAndStars(c:CanvasRenderingContext2D,n:number){
 c.save();c.translate(0,232);
 for(const [x,y,r] of stars)disk(c,x,y,r,"#fffada72");
 c.restore();
 c.save();c.translate(0,407-228);
 for(const [base,x,width,height,dir,layer,alpha] of hills){
   const rng=seeded(base);c.beginPath();c.moveTo(x,base);
   for(let i=0;i<=36;i++){
    const f=i/36,edge=.081*sin(f*13.8)+.026*sin(f*27)+.01*sin(f*54);
    const y=height*((1-f)**.7*(1+edge)+sin(f*5)*.064)+rng()*(layer>=1?2:1);
    c.lineTo(x+i/36*width*dir,base-Math.max(0,y));
   }
   c.lineTo(x+width*dir,base);c.closePath();c.globalAlpha=alpha;
   c.fillStyle=cliffColors[n][layer];c.fill();
 }
 c.restore();
}
const markConfigs=[
 [0,2*Math.PI,96,159,8,8,3.3,1],
 [-.375*tau,.75*tau,73,105,8,9,4,1.45],
 [0,2*Math.PI,60,156,5,5,2,1.15],
];
function dialMasks(c:CanvasRenderingContext2D){
 const palette=[["#94afc861","#a7fee8","#ffbb7a","#b588ff"],["#777e71","#daf978","#ffc980","#95f1dc"],["#beb1f441","#ffe9b987","#ffe9b987","#ffe9b987"]];
 for(let kind=0;kind<markConfigs.length;kind++){
  const [start,sweep,n,radius,step,major,minor,width]=markConfigs[kind];
  for(let col=0;col<4;col++){
   c.save();c.translate(col*328+164,kind*328+164);
   c.fillStyle=palette[kind][col];
   for(let i=0;i<n;i++){c.save();c.rotate(start+sweep*i/(n-(sweep===tau?0:1)));const len=i%step===0?major:minor,w=i%step===0?width:width*.75;c.fillRect(-w/2,-radius,w,len);c.restore();}
   c.restore();
  }
 }
}
function plasma(c:CanvasRenderingContext2D,palette:number,f:number){
 const colors=orbitColors[palette];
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
}
export function bake(c:CanvasRenderingContext2D,kind:string,palette:number){
 if(kind==="orbit"){
   // 12 padded cells; the runtime interpolates adjacent samples at display cadence.
   for(let i=0;i<12;i++){c.save();c.translate(i%4*328+164,Math.floor(i/4)*328+164);plasma(c,palette,.7+5*i/11);c.restore();}
 }else if(kind==="sun"){
   const [dark,light,reflect]=swatches[palette];
   c.save();c.beginPath();c.rect(0,0,384,228);c.clip();
   for(const [x,d,w,l,h] of waves){
     c.globalAlpha=(.035+l*.33)*(1-d);c.fillStyle=l>.48?light:dark;
     c.fillRect(x+12,d*225,w*(d*2+.3),.28+h*1.18);
   }
   c.restore();c.save();c.beginPath();c.rect(384,0,192,180);c.clip();
   for(const [d,x,w,l,h] of glints){
     c.globalAlpha=(.09+l*.70)*(1-d);c.fillStyle=reflect;
     c.fillRect(480+x*(18+64*d)+6*sin(x*21),d*178,w,.3+h*1.15);
   }
   c.restore();c.globalAlpha=1;
   hillsAndStars(c,palette);
 }else if(kind==="dials"){
   dialMasks(c);
 }else if(kind==="coast"){
   // Four water strata, distant foam and two faces (eyes open / blink).
   for(let i=0;i<5;i++){
    const x=i===4?800:i%2*400,y=i===4?0:Math.floor(i/2)*186;
    c.save();c.beginPath();c.rect(x,y,400,186);c.clip();c.translate(x+12,y-272);bakeCoastWater(c as any,i);c.restore();
   }
   for(let i=0;i<2;i++){
    c.save();c.beginPath();c.rect(i*400,382,400,270);c.clip();c.translate(i*400+12,382-162);
    bakeCoastCat(c as any,i===1);c.restore();
   }
 }else if(kind==="moon-figure"){
   c.save();c.translate(157,129);bakeMoonFigure(c as any);c.restore();
 }else if(kind==="catape"){
   for(let i=0;i<3;i++){c.save();c.translate(i*370+185,116);bakeTapeShell(c as any,i);c.restore();}
   c.save();c.translate(26,306);bakeTapeReel(c as any);c.restore();
   c.save();c.translate(88,306);bakeTapeStar(c as any,false);c.restore();
   c.save();c.translate(130,306);bakeTapeStar(c as any,true);c.restore();
 }else if(kind==="rewind"){
   for(let i=0;i<3;i++){c.save();c.translate(i*360+14,12);bakeRewindShell(c as any,i);c.restore();}
   c.save();c.translate(31,273);bakeRewindReel(c as any);c.restore();
 }else if(kind==="radio"){
   bakeRadioShell(c as any);
   for(let i=0;i<46;i++){
    const x=53+i*5.45;c.fillStyle="#78876163";c.fillRect(x,179,.8,3);
    for(let art=0;art<3;art++){c.fillStyle=["#daf978","#ffc980","#95f1dc"][art];c.fillRect(x,742+art*6,.8,3);}
   }
 }else if(kind==="moon"){
   const r=seeded(819);
   for(let i=0;i<169;i++){
    const x=r()*374,y=16+r()*503,z=r();if(y<90&&x<100)continue;
    c.globalAlpha=(.40+.38*cos(i))*(y>420?(550-y)/130:1);
    disk(c,x+(i%2)*374,y,z+.23,"#ffe7ce");
   }
   c.globalAlpha=1;
 }
}
