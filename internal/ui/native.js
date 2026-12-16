(() => {
'use strict';
const boot=window.__INTERLUDE__;
if(!boot||!window.full)return;
const key=boot.style;
let ready=false,confirmed=false,lastHello=-1000,sent=null,lastPrefs='',guardUntil=0,lastTouch=0;
const clock=()=>performance.now();
const clamp=x=>Math.max(0,Math.min(1,Number(x)||0));
const transmit=(type,x={})=>{
 const ns=window.nsgo;
 if(ns&&typeof ns.postMessage==='function')ns.postMessage(JSON.stringify({type,token:boot.token,...x}));
};
const info=()=>window.full.nativeRead();
const duration=i=>boot.durations[i]||180;
const snap=(s,now)=>({index:s.index,position:clamp(s.position),playing:s.playing,at:now,back:s.back,queue:JSON.stringify(s.queue)});
function capture(force=false) {
 if(!ready)return;
 const s=info(), now=clock(), q=JSON.stringify(s.queue);
 if(!confirmed){
   if(now-lastHello>=280){lastHello=now;transmit('ready',{canBack:s.back})}
   return
 }
 if(now>=guardUntil){
   const expected=sent?sent.position+(sent.playing?(now-sent.at)/1000/duration(sent.index):0):0;
   const different=!sent||s.index!==sent.index||s.playing!==sent.playing;
   const seek=!different&&Math.abs(clamp(s.position)-clamp(expected))>.009;
   if(force||different||seek||s.back!==sent?.back||q!==sent?.queue){
     transmit('transport',{index:s.index,position:clamp(s.position),playing:s.playing,seek,canBack:s.back,queue:s.queue});
     sent=snap(s,now);
   }
 }
 const prefs=JSON.stringify(s.preferences);
 if(prefs!==lastPrefs){lastPrefs=prefs;transmit('preferences',{preferences:s.preferences})}
}
document.addEventListener('pointerdown',()=>{lastTouch=clock()},true);
document.addEventListener('pointerup',()=>{lastTouch=clock();setTimeout(()=>capture(),0)},true);
window.addEventListener('message',e=>{
 if(typeof e.data!=='string')return;
 let m;try{m=JSON.parse(e.data)}catch{return}
 if(m.token!==boot.token||!ready)return;
 if(m.type==='back'){window.full.nativeBack();setTimeout(()=>capture(true),0);return}
 if(m.type!=='state'||!Number.isInteger(m.index)||m.index<0||m.index>=boot.durations.length)return;
 confirmed=true;
 const s=info(), now=clock();
 const critical=!!m.force||!!m.error;
 if(!critical&&(now-lastTouch<450||m.index!==s.index||m.playing!==s.playing||Math.abs(m.position-s.position)<.04))return;
 guardUntil=now+600;
 if(window.full.nativeApply(m))sent=snap(info(),now);
 if(m.error)window.full.notify('本地示例播放失败');
});
window.full.ready(key).then(()=>{
 if(ready)return;
 ready=true;
 guardUntil=clock()+350;
 lastPrefs=JSON.stringify(info().preferences);
 capture(true);
 setInterval(capture,160);
}).catch(()=>window.full.notify('无法加载播放界面'));
document.addEventListener('visibilitychange',()=>{if(!document.hidden)transmit('refresh')});
})();
