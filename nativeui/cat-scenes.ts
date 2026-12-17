import { Path2D } from "nsgo";
import type { CanvasPaint as Paint, CanvasRenderingContext2D as Draw } from "nsgo";

// Direct native Canvas port of the three approved black-cat artworks.
// Paths are cached; numeric ripple and orbit state come from the Go playback clock.
type Scene = { q:number; pos:number; idx:number; scrub:boolean };
let ctx:Draw;
let seed=43;
const TAU=Math.PI*2;
const {sin,cos,abs}=Math;
const R=()=> (seed=(Math.imul(seed,1664525)+1013904223)>>>0)/4294967296;
const paths=new Map<string,Path2D>();
function path(d:string){const old=paths.get(d);if(old)return old;const next=new Path2D(d);if(paths.size<220)paths.set(d,next);return next}
function rect(x:number,y:number,w:number,h:number,c:Paint,r=0){ctx.fillStyle=c;ctx.beginPath();if(r)ctx.roundRect(x,y,w,h,r);else ctx.rect(x,y,w,h);ctx.fill()}
function e(x:number,y:number,rx:number,ry:number,c:Paint,r=0){ctx.beginPath();ctx.ellipse(x,y,rx,ry,r,0,TAU);ctx.fillStyle=c;ctx.fill()}
function circ(x:number,y:number,r:number,c:Paint){e(x,y,r,r,c)}
function p(d:string,c:Paint,s=0){const a=path(d);if(s){ctx.lineCap=ctx.lineJoin='round';ctx.lineWidth=s;ctx.strokeStyle=c;ctx.stroke(a)}else{ctx.fillStyle=c;ctx.fill(a)}}
function line(x:number,y:number,a:number,b:number,c:Paint,s=1){ctx.beginPath();ctx.moveTo(x,y);ctx.lineTo(a,b);ctx.strokeStyle=c;ctx.lineWidth=s;ctx.stroke()}
function arc(x:number,y:number,r:number,a:number,b:number,c:Paint,s=1){ctx.beginPath();ctx.arc(x,y,r,a,b);ctx.lineWidth=s;ctx.lineCap='round';ctx.strokeStyle=c;ctx.stroke()}
function gt(y:number,h:number,cols:string[]){let g=ctx.createLinearGradient(0,y,0,y+h);cols.forEach((v,i)=>g.addColorStop(i/(cols.length-1),v));return g}
function glow(x:number,y:number,r:number,c:string){let g=ctx.createRadialGradient(x,y,0,x,y,r);g.addColorStop(0,c);g.addColorStop(1,c.slice(0,7)+'00');circ(x,y,r,g)}
function t(s:string,x:number,y:number,size:number,c:Paint,align:CanvasTextAlign='left',weight=500,f='Arial, sans-serif'){ctx.font=weight+' '+size+'px '+f;ctx.fillStyle=c;ctx.textAlign=align;ctx.fillText(s,x,y)}
function span(x:number,y:number,a:number,k:number,fn:()=>void){ctx.save();ctx.translate(x,y);ctx.rotate(a);ctx.scale(k,k);fn();ctx.restore()}
function star(x:number,y:number,r:number,c:Paint){span(x,y,0,r,()=>p('M0 -1Q.08 -.08 .8 0 Q.08 .08 0 1 Q-.08 .08 -.8 0 Q-.08 -.08 0 -1',c))}
const dark='#102535';
function gull(x:number,y:number,s:number,a:number){span(x,y,a,s,()=>p('M-10 -2 Q-4 -1 0 4 Q3 -3 11 -4 Q4 -3 .4 1 Q-5 -3 -10 -2',dark,1.55))}
function waves(y:number,z:number,col:Paint,shade:Paint,phase:number){ctx.beginPath();ctx.moveTo(-2,800);const curve=(x:number)=>y+z*(.6*cos(x*.021+phase)+.35*sin(x*.047-phase*.2)+.18*cos(x*.092+phase));for(let x=-3;x<=380;x+=2)ctx.lineTo(x,curve(x));ctx.lineTo(380,801);ctx.closePath();ctx.fillStyle=col;ctx.fill();if(shade){for(let i=0;i<36;i++){let x=R()*410-28,d=curve(x)+3+R()*14;line(x,d,x+R()*12,d+R(),shade,.5+R()*1.7)}}}
function coast(f:Scene){
let q=f.q,K=dark,cream='#fff0c8';seed=43;rect(0,0,374,800,gt(0,334,['#fceccb','#f7dda7','#fdaa74']));let sunx=177.3+130*f.pos;
circ(sunx,229+90*(f.pos-.37)**2,118,'#fc653f');gull(67+sin(.4*q)*22,142+5*cos(q),.9,-.21);gull(96+sin(.6*q)*12,129+5*cos(1.3*q),.54,.18);gull(300+cos(.4*q)*16,102+6*cos(.7*q),.78,.16);
p('M-5 283L17 272 49 266 81 252 96 255 118 251 144 262 162 261 229 283 243 287H-4Z','#ce7e57');p('M99 293L191 278 230 274 265 255 275 256 298 238 313 242 336 232 357 237 384 215V300Z','#677f75');p('M-5 291V249L17 256 29 251 53 260 65 270 87 275 117 290Z','#36616a');
rect(0,283,375,140,'#73ada0');for(let i=0;i<172;i++){let x=R()*390-15,y=283+R()*50;line(x+cos(q+i)*3,y,x+8+R()*22,y,'#ffeeb673',.5+R()*1.6)}
waves(307,9,'#409292','#e6ce93aa',q*.8+(f.pos-.37)*6);waves(335,14,'#14626c','#95c6b1',q*.6+(f.pos-.37)*4);
span(171,384,0,1,()=>{
p('M-65 30 C-79 -35 -52 -116 -18 -130 C5 -140 39 -134 56 -98 Q79 -44 76 41Z',K);
span(0,-95,.047*sin(2.4*q)-.05,1,()=>{
p('M-55 0 Q-81 -17 -80 -49 L-75 -112 Q-74 -120 -68 -117 L-32 -93 Q-9 -101 23 -96 L61 -117 Q68 -120 69 -109 L71 -58 Q86 -13 50 0 Q2 15 -55 0',K);
p('M-58 -85 C-37 -121 39 -123 64 -69',K,13);p('M-58 -85 C-37 -121 39 -123 64 -69','#f8c04f',7);
p('M-67 -105 L-48 -92 -65 -79Z','#f5804e');p('M59 -105 L47 -94 60 -83Z','#f5804e');
span(-77,-41,-.18,1,()=>{rect(-12,-25,33,57,K,13);rect(-9,-25,32,51,'#f99339',13);rect(-14,-18,24,39,'#ffcb58',12);line(-3,-9,-3,9,'#f08a2b',3)});
span(72,-43,.14,1,()=>{rect(-8,-27,23,48,K,9);rect(-8,-27,20,45,'#fcbf42',9)});
for(let a of [-20,37]){if(q%4.5>4.34)p('M'+(a-7)+' -45 q7 5 14 0',cream,2.5);else{e(a,-47,10,13,cream);e(a+2,-47.5,5,8,K);circ(a+4,-50,1.6,cream)}}
p('M3 -34 q6 -3 12 0 l-6 5Z','#ff8664');p('M9 -29 q-5 8 -11 2 M9 -29 q4 7 11 2',cream,1.4);
for(let i=0;i<3;i++){line(49,-32+i*5,86,-42+i*9,K,1.5);line(-46,-32+i*5,-94,-44+i*9,K,1.65)}
e(42,-30,6,2.7,'#ff7955');e(-25,-30,6,2.7,'#ff7955')});
p('M-47 -96Q0 -72 48 -99L55 -84Q12 -59 -49 -79Z','#ff6034');span(43,-83,.08*cos(q*2),1,()=>{p('M-11 0 Q21 -30 62 -13 Q100 6 121 -22 L115 -4 L132 1 Q102 26 69 11 Q36 -8 18 2 L-9 10Z','#fb6035');p('M-7 6 Q23 0 49 17 Q70 34 104 21 L96 37 L109 46 Q76 56 50 40 Q19 16 -14 15Z','#da462b')});circ(40,-83,9,'#ff7848')
});
waves(365,19,'#094456','#65a5a2',-q*.88-1);waves(399,19,K,'#408693',q*.68+1);
for(let i=0;i<34;i++){let x=R()*390-8,y=406+R()*31;line(x,y,x+R()*16,y,'#4e8d9355',1)}
}
function moon(f:Scene){let q=f.q;seed=819;let slate='#121431',ink='#110e2a',ice='#eeeaff';rect(0,0,374,800,gt(0,600,['#15132d','#2d295f','#191939','#12122c']));glow(189,283,185,'#a898ff43');
for(let i=0;i<169;i++){let x=R()*374,y=16+R()*503,z=R();if(y<90&&x<100) continue;ctx.globalAlpha=(.45+.4*cos(q+i))*(y>420?(550-y)/130:1);circ(x,y,z+.23,'#ffe7ce');ctx.globalAlpha=1}
const center=276,r=145;
span(187,center,-Math.PI/2,1,()=>{arc(0,0,r,0,TAU,'#cec3ff4a',1.8);arc(0,0,r,0,f.pos*TAU,'#ffe1a1',3);for(let i=0;i<60;i++){let a=TAU*i/60;line((r+6)*cos(a),(r+6)*sin(a),(r+(i%5==0?11:8))*cos(a),(r+(i%5==0?11:8))*sin(a),i/60<f.pos?'#ffe9b987':'#beb1f441',1.15)}
let a=f.pos*TAU,x=r*cos(a),y=r*sin(a);glow(x,y,24,'#ffb54588');circ(x,y,f.scrub?10:7.5,'#ffdfa2');circ(x-1,y-1,4,'#fff6df')});
span(187,center+sin(q)*3,-.12+sin(.54*q)*.04,1,()=>{
glow(-13,15,139,'#f8b96933');p('M-54 -96 C-141 -45 -119 74 -37 100 Q51 129 101 44 Q51 77 -15 31 Q-68 -12 -54 -96Z',gt(-93,217,['#fff3cd','#ffe3ad','#eab484']));
for(let i=0;i<18;i++){let a=2.40+R()*1.1;circ(97*cos(a),97*sin(a),1.2+R()*2.9,'#e197613b')}
p('M-52 17 C-44 -52 70 -62 66 8 Q65 48 28 57 Q-22 51 -52 17',ink);
p('M-54 21 Q-55 2 -51 -22 Q-50 -26 -45 -24 L-24 -15 Q-10 -23 5 -19 L21 -28 Q26 -31 26 -24 L26 -3 C52 42 -35 58 -54 21',ink);
p('M-44 -16L-34 -11 -43 -6 M19 -18 L11 -13 19 -8','#b47984');
for(let x of [-36,-8])p('M'+x+' 7 q5 6 11 0','#ffecca',1.6);p('M-23 13h7l-4 3Z','#ffa692');
p('M-53 20Q-41 47 -4 47 Q12 45 15 50 Q15 59 -5 58 Q-43 55 -55 30',ink);p('M58 -6 Q89 34 49 58 C26 76 9 44 31 44',ink,15);p('M80 27 Q76 46 58 54','#564b8f',1.9);p('M4 27 Q13 22 17 26 Q21 33 12 35','#474371',1.2);
star(41,-64,10,'#ffe7a7');star(58,-77,4,'#ffe7a7')});
for(let [x,y,z] of [[43,142,8],[301,191,9],[275,109,5],[81,393,7],[306,396,4],[177,213,3],[52,333,5]])star(x,y,z*(.84+.25*sin(q*2+x)),'#ffdfa9');
}
function tape(f:Scene){let z=f.q,ink='#22221d',cream='#fff4d8',orange='#f94b24';seed=43;rect(0,0,374,800,'#f7e9c9');
let a=.045*sin(.75*z)-.08;span(187,355,a,1,()=>{
ctx.shadowColor='#50230234';ctx.shadowBlur=38;ctx.shadowOffsetY=25;rect(-157,-102,314,210,ink,16);ctx.shadowColor='transparent';rect(-157,-102,314,206,ink,15);rect(-154,-100,308,200,'#ad2c13',13);rect(-154,-100,308,196,orange,13);rect(-148,-95,296,189,'#e74524',11);rect(-147,-94,294,186,'#fc5c30',10);
rect(-135,-84,270,141,ink,11);rect(-132.5,-81.5,265,136,cream,9);
for(let i=0;i<3;i++)rect(-132,13+i*11,264,9,['#ffa124','#f54d2c','#ed5633'][i]);
rect(-121,-69,28,28,ink,4);t(String.fromCharCode(65+f.idx),-107,-47,21,cream,'center',700);
t(['SEA SIDE','MOON CAT','ORANGE POP'][f.idx],-82,-48,19,ink,'left',900,'Arial,sans-serif');t('C90',118,-48,15,ink,'right',700,'monospace');line(-121,-34,121,-34,ink,1.6);
rect(-104,-24,208,64,ink,32);rect(-94,-16,188,48,'#32342c',24);rect(-38,-12,76,39,'#bab49d',4);
ctx.save();ctx.beginPath();ctx.rect(-38,-12,76,39);ctx.clip();circ(-71,7,40+29*(1-f.pos),'#171b18');circ(71,7,40+29*f.pos,'#171b18');ctx.restore();
for(let i=-2;i<=2;i++){let x=i*8;line(x,i==0?0:4,x,i==0?15:11,cream,1.5)}
for(let j of [-1,1]){span(72*j,8,(z+3.3+19*(f.pos-.55))*(1+j*(f.pos-.5)*.8),1,()=>{
circ(0,0,23,ink);circ(0,0,20,cream);circ(0,0,14,ink);
for(let i=0;i<6;i++)span(0,0,i*TAU/6,1,()=>rect(-2,-18,4,8,cream,.8))})}
p('M-104 98L-94 65 Q-92 60 -87 60 H87 Q92 60 94 65 L104 98','#af301b');p('M-101 98 L-91 65H91L101 98','#f24923');for(let x of [-76,-45,45,76]){let y=abs(x)==76?84:77;circ(x,y,6,ink);circ(x,y,3,'#f4b65d')}
for(let [x,y] of [[-144,-87],[144,-87],[-144,82],[144,82],[0,77]]){circ(x,y,5.6,'#a6311d');circ(x,y,4.2,'#f7bd83');line(x-2,y,x+2,y,ink,1.1);line(x,y-2,x,y+2,ink,1.1)}
});
star(313,220,15,ink);star(336,206,6,ink);star(43,493,9,orange);
}
export function paintCat(c:Draw,key:string,progress:number,index:number,phase:number){
 ctx=c;
 c.save();c.scale(360/374,740/800);
 const f={q:phase,pos:progress,idx:index%3,scrub:false};
 if(key==="coast")coast(f);else if(key==="moon")moon(f);else tape(f);
 c.restore();
}
