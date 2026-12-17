// The same original renderers receive new texts/durations while the flow demo
// uses their screens. Do not restyle or replace a visual edition.
(() => {
'use strict';
window.interludeFlowFrame=(theme,source)=>{
 if(theme==='sun')source=source.replaceAll('vip:true','vip:false').replaceAll('网易云音乐','本地示例');
 const head='window.shiyinHost={id:'+JSON.stringify(theme);
 const start=source.indexOf(head);
 if(start<0)return source;
 const end=source.indexOf('};',start);
 if(end<0)return source;
 let array='songs',put='a[i][0]=t.title;a[i][1]=t.artist;a[i][2]=t.seconds;';
 if(theme==='sun'){array='tracks';put='a[i].title=t.title;a[i].artist=t.artist;a[i].duration=t.seconds;a[i].vip=false;'}
 if(theme==='radio'){array='data';put='a[i].name=t.title;a[i].artist=t.artist;a[i].duration=t.seconds;'}
 if(theme==='back'||theme==='orbit')array='shiyinSt.list';
 const refresh=theme==='coast'||theme==='moon'||theme==='catape'?'draw(shiyinCat);':'';
 return source.slice(0,end+2)+
  '\n(()=>{const a='+array+',copy=x=>Array.isArray(x)?x.slice():({...x}),seed=a.map(copy);'+
  'window.shiyinHost.demoSlot=(i,t)=>{if(!Number.isInteger(i)||!seed[i])return;a[i]=copy(seed[i]);if(t){'+put+'}'+refresh+'};})();\n'+
  source.slice(end+2);
};
})();
