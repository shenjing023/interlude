(() => {
'use strict';
const boot=window.__INTERLUDE__;
const api=window.full?.providers;
if(!boot?.flow||!api)return;
const {btn,row,icon,header,safe,top,subhead,small,fill,thumb}=api;
const C=boot.flow;
const songs=new Map(C.songs.map(x=>[x.id,x]));
const sources=Object.fromEntries(boot.sources.filter(p=>C.songs.some(s=>p.id in s.from)).map(p=>[p.id,p.label]));
const orders=Object.keys(sources);
const routes=new Set(['flow-start','flow-login','flow-mine','flow-playlist','flow-recommend','flow-daily','flow-search','flow-source','flow-player','flow-lyrics','flow-queue','flow-likes','flow-plugins']);
const prefs=window.full.fakePrefs();
const browserKey='interlude-demo-flow-0.3';
let persisted={};
if(boot.browser)try{persisted=JSON.parse(localStorage.getItem(browserKey)||'{}')}catch{}
const F={...persisted,...(prefs.demoFlow||{})};
F.auth=F.auth===true;F.likes=Array.isArray(F.likes)?F.likes.filter(x=>songs.has(x)):[];
F.recent=Array.isArray(F.recent)?F.recent.filter(x=>songs.has(x)):[];
F.queue=Array.isArray(F.queue)?F.queue.filter(q=>songs.get(q?.id)?.from[q.source]==='play'):[];
F.enabled=Object.fromEntries(orders.map(k=>[k,F.enabled?.[k]!==false]));
prefs.demoFlow=F;
let nav=['flow-start'], selected=null, chooseFor='play', chosenMix=null, searchText='', searchScope='all', submitted=false, searchError=false, chargeError=false;
let authStage=F.auth?'connected':'idle', authUntil=0, authTimeout=0;
let active=null, sound=null, playing=false, seconds=0, lastMediaError='';
let deferred=null, controls=null, visualBackup=null, visualSlot=0, visualGuard=0, appliedUntil=0, lastVisual=null;
const save=()=>{prefs.demoFlow=F;if(boot.browser)try{localStorage.setItem(browserKey,JSON.stringify(F))}catch{}};
const text=s=>String(s??'');
const ui=()=>api.which();
const actual=()=>active?songs.get(active.id):null;
const track=id=>songs.get(id);
const available=(t,p)=>Boolean(F.enabled[p]&&t?.from[p]==='play');
const best=t=>orders.find(p=>available(t,p));
const pick=(t,p)=>({id:t.id,source:p});
const tell=s=>api.toast(s);
const now=()=>performance.now();
const clock=s=>Math.floor(s/60)+':'+String(Math.floor(s%60)).padStart(2,'0');
const act=(a,label,extra='')=>btn('flow-'+a,safe(label),'class="p-secondary flow-action" '+extra);
const major=(a,label,extra='')=>btn('flow-'+a,safe(label),'class="bigbutton p-primary flow-action" '+extra);
const heading=(title,subtitle)=>top('INTERLUDE / 流程演示')+header(title,subtitle)+
 '<div class="flow-marker" role="note"><span>演示</span> 只用虚构数据和内置原创音频</div>';
const message=(title,note='')=>'<div class="placeholder" role="status">'+icon('note-f')+'<strong>'+safe(title)+'</strong><p>'+safe(note)+'</p></div>';
const body=(title,sub,html)=>fill(heading(title,sub)+html,'flow');
function refresh(){if(routes.has(ui()))api.redraw()}
function go(n,reset=false){
 if(reset)nav=[n];
 else if(nav.at(-1)!==n)nav.push(n);
 if(nav.length>12)nav.splice(0,nav.length-12);
 api.open(n,{back:nav.at(-2)||'hub'});
}
function back(n){
 if(!routes.has(n))return false;
 if(nav.at(-1)===n)nav.pop();
 const prev=nav.at(-1)||'hub';
 api.open(prev);
 return true;
}
function enter(n){if(routes.has(n)&&!nav.length)nav=[n]}
function needAuth(n){
 if(F.auth)return false;
 deferred=n;
 go('flow-login');
 return true;
}
function nameFor(t,p){
 const provider=p==='netease'?'网易云':sources[p];
 const state=!F.enabled[p]?'已停用':t.from[p]==='play'?'样例':t.from[p]==='vip'?'需会员':'未收录';
 return provider+(p==='netease'?'':' · ')+state;
}
function songRow(id,p='netease'){
 const s=songs.get(id);
 if(!s)return '';
 return '<div class="flow-song">'+btn('flow-song','<div><strong>'+safe(s.title)+'</strong>'+small(s.artist+' · '+clock(s.seconds))+'</div><span>'+safe(nameFor(s,p))+'</span>',
   'data-song="'+s.id+'" class="flow-song-main" aria-label="'+safe(s.title)+'，'+safe(nameFor(s,p))+'"')+
   btn('flow-like',icon('heart'),'data-song="'+s.id+'" class="p-icon'+(F.likes.includes(s.id)?' is-liked':'')+'" aria-label="'+(F.likes.includes(s.id)?'取消喜欢':'喜欢')+'：'+safe(s.title)+'"')+
   btn('flow-enqueue',icon('plus-f'),'data-song="'+s.id+'" class="p-icon" aria-label="加入队列：'+safe(s.title)+'"')+'</div>';
}
function mixRow(m){
 return row('note-f',m.title,m.note+' · '+m.songs.length+' 首',null,'flow-open-mix','data-mix="'+m.id+'"');
}
function flowStart(){
 body('流程演示',F.auth?'演示账号「海边来客」已授权':'先模拟扫码，或先试一次公开搜索。',
  '<div class="stack-block">'+subhead('演示账号','ACCOUNT')+
  row('person-f',F.auth?'海边来客':'模拟网易云扫码',F.auth?'演示授权已开，不会读取真实数据':'无需网易云账号或另一台手机',null,F.auth?'flow-logout':'flow-login')+
  row('note-f','我的歌单','已创建、收藏和空歌单',null,'flow-mine')+
  row('note-f','推荐歌单','雷达歌单 · 模拟结果',null,'flow-recommend')+
  row('clock-f','每日推荐','模拟日推单曲',null,'flow-daily')+'</div>'+
  '<div class="stack-block">'+subhead('搜索与播放','PLAYBACK')+
  row('searchi','跨来源找歌','试搜「晚潮来信」：网易云 VIP，两个备用来源',null,'flow-search')+
  row('queue-f','播放队列',F.queue.length+' 首',null,'flow-queue')+
  row('heart','我喜欢的演示歌曲',F.likes.length+' 首',null,'flow-likes')+
  row('links-f','来源开关','仅影响演示，可模拟无可用来源',null,'flow-plugins')+
  (active?row('note-f','回到正在播放',actual().title,null,'flow-player'):'')+'</div>');
}
function flowLogin(){
 const active=authStage==='waiting'||authStage==='scanned';
 const remainder=Math.max(0,Math.ceil((authUntil-Date.now())/1000));
 const expired=authStage==='expired';
 if(F.auth){
  body('演示授权','海边来客 · 已授权',major('mine','查看我的歌单')+act('logout','退出演示账号'));return;
 }
 const doc=active?(C.qr?'<img class="p-qr" alt="仅演示的离线扫码图" src="'+safe(C.qr)+'">':'')+
  '<p class="p-note" role="status">'+(authStage==='scanned'?'已模拟扫码，等待确认。':'请在此页点击模拟扫码。')+' 剩余约 <b id="flow-auth-count">'+remainder+'</b> 秒。</p>'+
  (authStage==='scanned'?major('grant','确认演示授权')+act('deny','拒绝授权'):major('scan','模拟扫码')+act('expire','模拟二维码过期'))+
  act('cancel-auth','取消授权'):(expired?message('二维码已过期','可以重新领取离线二维码。'):'')+
  (authStage==='denied'?message('未授予权限','没有读取账号数据，可以重新尝试。'):'')+
  (authStage==='cancelled'?message('已取消授权','仍可以使用公开演示搜索。'):'')+major('get-qr',expired?'重新获取二维码':'获取演示二维码');
 body('演示扫码授权','二维码只作演示，不会打开或登录网易云。',doc);
}
function qrTick(){
 clearTimeout(authTimeout);
 if(authStage!=='waiting'&&authStage!=='scanned')return;
 if(Date.now()>=authUntil){authStage='expired';refresh();return}
 const clock=document.getElementById('flow-auth-count');
 if(clock)clock.textContent=Math.ceil((authUntil-Date.now())/1000);
 authTimeout=setTimeout(qrTick,250);
}
function flowList(n){
 const locked=!F.auth&&n!=='flow-likes';
 const titles={'flow-mine':'我的歌单','flow-recommend':'推荐歌单','flow-daily':'每日推荐','flow-likes':'我喜欢的演示歌曲','flow-playlist':chosenMix?.title||'歌单详情'};
 let contents='';
 if(locked){contents=message('还没有授权演示账号','模拟扫码确认后，再查看此演示数据。')+major('login','去模拟授权')}
 else if(n==='flow-mine')contents=C.mine.map(mixRow).join('');
 else if(n==='flow-recommend')contents=C.recommendations.map(mixRow).join('');
 else{
  const ids=n==='flow-likes'?F.likes:n==='flow-daily'?C.daily.songs:chosenMix?.songs||[];
  if(ids.length){
   contents=(n!=='flow-likes'?major('play-mix','播放这张歌单'):'')+ids.map(id=>songRow(id)).join('');
  }else contents=message('这里还没有歌',n==='flow-likes'?'搜索后点歌曲旁的爱心。':'可以去搜索其他演示歌曲。')+major('search','去找歌');
 }
 body(titles[n],n==='flow-daily'?'演示日推单曲，不是线上个性化结果。':n==='flow-recommend'?'演示雷达歌单，与每日推荐不同。':'虚构数据，不访问真实账号。',contents);
}
function searchPage(){
 const all=C.songs.filter(s=>!searchText|| (s.title+' '+s.artist).toLowerCase().includes(searchText.toLowerCase()));
 const result=searchScope==='all'?all:all.filter(s=>s.from[searchScope]!=='missing');
 const tabs='<div class="p-tabs">'+[['all','全部'],...Object.entries(sources)].map(([k,v])=>btn('flow-search-filter',safe(v),'data-src="'+k+'" aria-pressed="'+String(k===searchScope)+'"')).join('')+'</div>';
 const form='<form id="flow-search-form" class="searchbox">'+icon('searchi')+'<input name="q" aria-label="歌曲或歌手" maxlength="100" type="search" autocomplete="off" placeholder="例如：晚潮来信" value="'+safe(searchText)+'"><button type="submit">搜索</button></form>';
 let rows='';
 if(searchError)rows=message('暂时没拿到搜索结果','这是预设的网络错误，用来验证重试流程。')+major('search-retry','重试搜索');
 else if(!submitted)rows=subhead('推荐试一下','SUGGESTED')+
  '<div class="suggestions">'+['晚潮来信','小岛失眠','远处的灯'].map(q=>act('quick-search',q,'data-q="'+q+'"')).join('')+'</div>'+
  '<p class="p-note">晚潮来信：VIP 可换源。小岛失眠：网易云缺失。远处的灯：三来源都不可播。</p>';
 else if(!result.length)rows=message('没有找到这首歌','换个歌名或歌手，或者搜索全部来源。')+act('search-clear','清除搜索');
 else rows=subhead('匹配歌曲',result.length+' 首')+result.map(s=>songRow(s.id,searchScope==='all'?'netease':searchScope)).join('');
 body('跨来源演示搜索','同一首歌聚合模拟网易云、B 站、YouTube 三路结果。',form+tabs+rows+
  '<div class="flow-test">'+act('network-error','演示一次搜索错误')+'</div>');
}
function search(q,scope=searchScope){
 searchText=text(q).trim().slice(0,100);searchScope=scope;submitted=Boolean(searchText);searchError=chargeError;chargeError=false;
 refresh();
}
function sourcePage(){
 const t=track(selected);
 if(!t){body('切换来源','请先选择一首演示歌曲。',major('search','去找歌'));return}
 const opts=orders.map(p=>{
  const state=!F.enabled[p]?'已停用':t.from[p]==='vip'?'当前演示账号需会员':t.from[p]==='missing'?'未收录这个版本':active?.id===t.id&&active.source===p?'正在使用 · 原创样例':'可播 · 原创样例';
  const trailing=available(t,p)?'':' disabled';
  return '<button class="settings-row flow-source-row" data-full="flow-pick" data-src="'+p+'"'+trailing+
   '>'+icon(p==='netease'?'note-f':'links-f')+'<span><strong>'+safe(sources[p])+'</strong>'+small(state)+'</span><span class="meta">'+(available(t,p)?'›':'')+'</span></button>';
 }).join('');
 const ready=Boolean(best(t));
 body(t.title,(chooseFor==='queue'?'选择来源后加入队列，不打断当前播放':'选择同一首歌的演示来源')+' · '+t.artist,opts+
  (!ready?message('没有可用来源','已停用、未收录或需会员都不会自动播放。')+major('skip','跳过这首')+act('plugins','检查来源开关'):'')+
  '<p class="p-note">B 站和 YouTube 是模拟来源。播放的是包内原创样例，不打开平台，也不获取线上音轨。</p>');
}
function plugins(){
 body('演示来源管理','关闭后不会作为演示备用；不会更改真实来源设置。',orders.map(p=>row('links-f',sources[p],F.enabled[p]?'参与演示':'已停用',
  '<span class="pill-switch'+(F.enabled[p]?' on':'')+'"></span>','flow-enable','data-src="'+p+'" aria-pressed="'+F.enabled[p]+'"')).join(''));
}
function queuePage(){
 const rows=F.queue.map(q=>{
  const s=track(q.id);
  if(!s)return '';
  return '<div class="flow-song">'+btn('flow-queue-play','<div><strong>'+safe(s.title)+'</strong>'+small(sources[q.source]+' · 原创样例')+'</div><span>'+(active?.id===q.id?'当前':'')+'</span>',
    'data-song="'+q.id+'" data-src="'+q.source+'" class="flow-song-main"')+
   btn('flow-remove',icon('closei'),'data-song="'+q.id+'" class="p-icon" aria-label="移出队列：'+safe(s.title)+'"')+'</div>';
 }).join('');
 body('演示播放队列',F.queue.length+' 首 · 不会自动播放未经选择的备用来源。',rows||message('队列还空着','从搜索或歌单放一首歌。')+(rows?'':major('search','去找歌')));
}
function lyricsPage(){
 const t=actual();
 if(!t){body('演示歌词','请先在演示队列播放一首歌。',major('search','去找歌'));return}
 body(t.title,'虚构同步歌词 · '+t.artist,'<div class="songlines flow-lines">'+t.lyrics.map((l,i)=>btn('flow-lyric-line',safe(l),'data-n="'+i+'" '+(Math.floor(seconds/t.seconds*t.lyrics.length)===i?'class="nowline"':''))).join('')+'</div>'+
  act('player','回到播放页')+act('toggle',playing?'暂停':'播放'));
}
function softPlayer(){
 const t=actual();
 if(!t){body('演示播放','还没有选择歌曲。',major('search','去找歌'));return}
 body(t.title,t.artist+' · '+sources[active.source]+'演示',
  '<img class="flow-cover" alt="" src="'+thumb()+'"><div class="p-position"><label class="p-sr" for="flow-seek">播放进度</label><input id="flow-seek" type="range" min="0" max="1000" value="'+Math.round(seconds/t.seconds*1000)+'"><div id="flow-times">'+clock(seconds)+' / '+clock(t.seconds)+'</div></div>'+
  '<div class="p-control">'+act('previous','上一首')+act('toggle',playing?'暂停':'播放')+act('next','下一首')+'</div>'+
  '<div class="flow-tools">'+act('current-source','切换来源')+act('queue','队列')+act('lyrics','歌词')+act('like','喜欢','data-song="'+t.id+'"')+'</div>');
}
function screen(n){
 if(!routes.has(n))return false;
 switch(n){
 case 'flow-start':flowStart();break;
 case 'flow-login':flowLogin();break;
 case 'flow-search':searchPage();break;
 case 'flow-source':sourcePage();break;
 case 'flow-player':playerScreen();break;
 case 'flow-queue':queuePage();break;
 case 'flow-lyrics':lyricsPage();break;
 case 'flow-plugins':plugins();break;
 default:flowList(n);
 }
 return true;
}
function audioForBrowser(){
 if(sound)return sound;
 sound=new Audio();sound.preload='auto';sound.hidden=true;document.body.append(sound);
 for(const v of ['playing','pause','seeking','timeupdate','loadedmetadata']){
  sound.addEventListener(v,()=>{
   if(!active)return;
   if(v==='playing')playing=true;else if(v==='pause'||sound.ended)playing=false;
   seconds=sound.currentTime||0;
   syncVisual(v==='playing'||v==='pause'||v==='seeking');updateProgress();
  });
 }
 sound.addEventListener('ended',()=>{if(active)next(1,true)});
 sound.addEventListener('error',()=>{if(active){playing=false;tell('原创样例没能加载，请再试一次');syncVisual(true);refresh()}});
 return sound;
}
function bridge(action,v={}){
 return window.interludeRequest('demo-'+action,{...v,picks:eligibleQueue()}).then(r=>{
  if(!r.ok)throw new Error(r.error||'演示音频暂不可用');
  if(r.demo)nativeState(r.demo);
  return r;
 }).catch(e=>{if(active){playing=false;tell(e.message);syncVisual(true);refresh()}});
}
function addNext(t,p,after=false){
 if(!available(t,p))return;
 const existing=F.queue.findIndex(q=>q.id===t.id);
 if(existing>=0){F.queue[existing]=pick(t,p)}
 else if(after&&active){
  const at=F.queue.findIndex(q=>q.id===active.id);
  F.queue.splice(Math.max(at+1,0),0,pick(t,p));
 }else F.queue.push(pick(t,p));
 F.queue=F.queue.slice(0,30);save();
}
function selectSong(t,p,show=true,wantPlaying){
 chooseFor='play';
 if(!available(t,p)){selected=t.id;go('flow-source');return;}
 const same=active?.id===t.id, switching=same&&active.source!==p;
 const resume=wantPlaying??(!switching||playing);
 if(!same){seconds=0;playing=false;}
 active=pick(t,p);
 addNext(t,p);
 F.recent=[t.id,...F.recent.filter(id=>id!==t.id)].slice(0,20);save();
 if(boot.browser){
  const a=audioForBrowser();
  const src=new URL(boot.mediaRoot+t.id,location.origin).href;
  if(!same||a.src!==src){a.src=src;a.load();}
  if(!resume)a.pause();else if(a.paused)a.play().catch(e=>{lastMediaError=e.name+': '+e.message;playing=false;tell('试听未开始，请点播放重试');refresh()});
 }else bridge('play',{item:t.id,provider:p,play:resume});
 if(show){if(ui()==='flow-source'&&nav.at(-2)==='flow-player')nav.pop();go('flow-player');}
 else {syncVisual(true);refresh()}
}
function playPause(){
 if(!active)return;
 if(boot.browser){
  const a=audioForBrowser();if(a.paused)a.play().catch(()=>tell('播放未开始，请重试'));else a.pause();
  playing=!a.paused;
 }else bridge('toggle');
 syncVisual(true);
}
function seek(s){
 if(!active)return;
 const t=actual();
 seconds=Math.max(0,Math.min(t.seconds,Number(s)||0));
 if(boot.browser){try{audioForBrowser().currentTime=seconds}catch{}}
 else bridge('seek',{position:seconds/t.seconds});
 syncVisual(true);updateProgress();
}
const eligibleQueue=()=>F.queue.filter(q=>available(track(q.id),q.source));
function next(dir,fromEnd=false){
 const ready=eligibleQueue();
 if(!ready.length){
  if(boot.browser)sound?.pause();else if(playing)bridge('toggle');
  playing=false;syncVisual(true);return;
 }
 if(ready.length===1&&active?.id===ready[0].id){seek(0);if(fromEnd&&boot.browser)audioForBrowser().play().catch(()=>{});return}
 const i=ready.findIndex(q=>q.id===active?.id);
 const q=ready[(i<0?0:(i+dir+ready.length)%ready.length)];
 selectSong(track(q.id),q.source,false,playing||fromEnd);
}
function nativeState(s){
 if(!s){if(!boot.browser){active=null;playing=false;seconds=0;refresh()}return;}
 if(!track(s.id))return;
 const swapped=active?.id!==s.id;
 active={id:s.id,source:s.source};
 playing=!!s.playing;
 seconds=Number(s.positionMs||0)/1000;
 if(swapped&&ui()==='flow-player')refresh();
 syncVisual(swapped);updateProgress();
}
function updateProgress(){
 const t=actual();
 if(!t)return;
 const time=document.getElementById('flow-times'),seek=document.getElementById('flow-seek');
 if(time)time.textContent=clock(seconds)+' / '+clock(t.seconds);
 if(seek&&document.activeElement!==seek)seek.value=Math.round(seconds/t.seconds*1000);
 if(ui()==='flow-lyrics')document.querySelectorAll('.flow-lines button').forEach((b,i)=>b.classList.toggle('nowline',i===Math.min(t.lyrics.length-1,Math.floor(seconds/t.seconds*t.lyrics.length))));
}
function choose(t,source){
 if(!t)return;
 selectSong(t,source||'netease');
}
function logout(){
 if(boot.browser){sound?.pause();sound?.removeAttribute('src');active=null;playing=false;seconds=0;}
 else bridge('stop');
 active=null;playing=false;seconds=0;
 F.auth=false;F.likes=[];F.recent=[];F.queue=[];authStage='idle';selected=null;
 save();removeVisual();go('flow-start',true);tell('已退出演示账号，演示播放和收藏已清空');
}
function playMix(){
 const mix=ui()==='flow-daily'?C.daily:chosenMix;
 if(!mix)return;
 const selected=mix.songs.map(id=>{const t=track(id);return t&&available(t,'netease')?pick(t,'netease'):null;}).filter(Boolean);
 F.queue=selected;save();
 const first=track(mix.songs[0]);
 if(first)choose(first,'netease');
}
function doAction(a,b){
 const t=track(b.dataset.song);
 switch(a){
 case 'start':go('flow-start',true);break;
 case 'login':go('flow-login');break;
 case 'get-qr':authStage='waiting';authUntil=Date.now()+60000;refresh();qrTick();break;
 case 'scan':if(authStage==='waiting'&&Date.now()<authUntil){authStage='scanned';refresh();qrTick()}else{authStage='expired';refresh()}break;
 case 'grant':
  if(authStage!=='scanned'||Date.now()>=authUntil){authStage='expired';refresh();break}
  authStage='connected';F.auth=true;save();if(nav.at(-1)==='flow-login')nav.pop();
  go(deferred||'flow-mine');deferred=null;break;
 case 'expire':authStage='expired';authUntil=0;refresh();break;
 case 'deny':authStage='denied';authUntil=0;refresh();break;
 case 'cancel-auth':authStage='cancelled';authUntil=0;refresh();break;
 case 'logout':logout();break;
 case 'mine':if(!needAuth('flow-mine'))go('flow-mine');break;
 case 'recommend':if(!needAuth('flow-recommend'))go('flow-recommend');break;
 case 'daily':if(!needAuth('flow-daily'))go('flow-daily');break;
 case 'open-mix':chosenMix=[...C.mine,...C.recommendations].find(x=>x.id===b.dataset.mix);if(chosenMix)go('flow-playlist');break;
 case 'play-mix':playMix();break;
 case 'search':go('flow-search');break;
 case 'search-filter':searchScope=b.dataset.src;refresh();break;
 case 'quick-search':search(b.dataset.q,'all');break;
 case 'search-clear':search('','all');break;
 case 'network-error':chargeError=true;search(searchText||'晚潮来信');break;
 case 'search-retry':search(searchText);break;
 case 'song':choose(t,ui()==='flow-search'&&searchScope!=='all'?searchScope:'netease');break;
 case 'pick':
  if(selected&&chooseFor==='queue'){
   const s=track(selected);
   if(available(s,b.dataset.src)){addNext(s,b.dataset.src,true);if(!boot.browser&&active)bridge('queue');chooseFor='play';back('flow-source');tell('已加入演示队列')}
  }else if(selected)selectSong(track(selected),b.dataset.src);
  break;
 case 'current-source':if(active){selected=active.id;chooseFor='play';go('flow-source')}break;
 case 'skip':{
   const nextSong=F.queue.map(q=>q.id).find(id=>id!==selected&&available(track(id),F.queue.find(x=>x.id===id)?.source));
   if(nextSong){const q=F.queue.find(x=>x.id===nextSong);selectSong(track(q.id),q.source)}
   else{go('flow-search');tell('队列里没有可用曲目，选一首其他歌')}
   break;
 }
 case 'plugins':go('flow-plugins');break;
 case 'enable':
  if(orders.includes(b.dataset.src)){F.enabled[b.dataset.src]=!F.enabled[b.dataset.src];save();if(!boot.browser&&active)bridge('queue');refresh();}
  break;
 case 'player':go('flow-player');break;
 case 'previous':next(-1);break;
 case 'next':next(1);break;
 case 'toggle':playPause();break;
 case 'queue':go('flow-queue');break;
 case 'queue-play':if(t)choose(t,b.dataset.src);break;
 case 'remove':if(t){F.queue=F.queue.filter(q=>q.id!==t.id);save();if(!boot.browser&&active)bridge('queue');refresh()}break;
 case 'lyrics':go('flow-lyrics');break;
 case 'lyric-line':{
  const t=actual();if(t)seek(t.seconds*(Number(b.dataset.n)||0)/t.lyrics.length);break;
 }
 case 'likes':go('flow-likes');break;
 case 'like':
  if(t){
   const had=F.likes.includes(t.id);
   F.likes=had?F.likes.filter(id=>id!==t.id):[t.id,...F.likes];
   save();tell(had?'已取消喜欢':'已加入演示收藏');refresh();
  }
  break;
 case 'enqueue':
  if(t){
   const p=ui()==='flow-search'&&searchScope!=='all'?searchScope:'netease';
   if(available(t,p)){addNext(t,p,true);if(!boot.browser&&active)bridge('queue');tell('已加入演示队列');refresh()}
   else{selected=t.id;chooseFor='queue';go('flow-source')}
  }
  break;
 case 'menu':
  go('flow-start');break;
 }
}
document.addEventListener('submit',e=>{
 if(e.target.id==='flow-search-form'){e.preventDefault();search(new FormData(e.target).get('q'))}
});
document.addEventListener('change',e=>{
 if(e.target.id==='flow-seek'&&actual())seek(actual().seconds*Number(e.target.value)/1000);
});
window.addEventListener('interlude-native',e=>{if(e.detail.type==='demo-state')nativeState(e.detail.demo||null)});

function removeVisual(){
 controls?.remove();controls=null;
 const d=window.full.visualDevice();
 d.classList.remove('flow-real-player');
 if(!visualBackup)return;
 const f=window.full.visualPlayer();
 if(f?.setTrackSlot){
  for(let i=0;i<window.full.visualSlots();i++)f.setTrackSlot(i,null);
  f.select(visualBackup.index,false,'本地示例');f.seek(visualBackup.progress||0);
 }
 visualBackup=null;lastVisual=null;
}
function playerScreen(){
 const f=window.full.visualPlayer(),t=actual();
 if(!t||!f?.setTrackSlot){softPlayer();return;}
 const d=window.full.visualDevice();
 if(!visualBackup)visualBackup=f.state();
 if(!controls){
  controls=document.createElement('div');controls.className='flow-chrome';d.append(controls)
 }
 d.classList.add('flow-real-player');
 controls.innerHTML='<div class="flow-player-head">'+btn('back',icon('backi'),'aria-label="返回"')+'<b>演示 · 原创样例</b>'+act('current-source',sources[active.source]+' · 换源')+'</div>'+
  '<div class="flow-player-actions">'+act('lyrics','歌词')+act('queue','队列')+act('like','喜欢','data-song="'+t.id+'"')+'</div>';
 visualSlot=0;
 for(let i=0;i<window.full.visualSlots();i++)f.setTrackSlot(i,t);
 f.select(visualSlot,playing,'演示 · '+sources[active.source]);f.seek(seconds/t.seconds);
 lastVisual=f.state();visualGuard=now()+550;
}
function syncVisual(hard){
 if(ui()!=='flow-player'||!active||!visualBackup)return;
 const f=window.full.visualPlayer(),t=actual();
 if(!f||!t)return;
 const cur=f.state(),expected=seconds/t.seconds;
 if(hard){
  if(cur.playing!==playing)f.toggle();
  if(Math.abs((cur.progress||0)-expected)>.008)f.seek(expected);
  lastVisual=f.state();visualGuard=now()+380;
 }else if(now()>visualGuard&&Math.abs((cur.progress||0)-expected)>.045){f.seek(expected);lastVisual=f.state();visualGuard=now()+220;}
}
setInterval(()=>{
 if(ui()!=='flow-player'||!visualBackup||!active)return;
 const f=window.full.visualPlayer(),t=actual();
 if(!f||!t)return;
 const v=f.state();
 if(now()<visualGuard){lastVisual=v;return}
 if(v.index!==visualSlot){
  next(v.index===window.full.visualSlots()-1?-1:1);
  visualGuard=now()+460;
  return;
 }
 if(v.playing!==playing&&lastVisual&&v.playing!==lastVisual.playing){playPause();visualGuard=now()+460;return;}
 const jump=Math.abs((v.progress||0)-(lastVisual?.progress||0));
 if(jump>.007&&Math.abs((v.progress||0)-seconds/t.seconds)>.012&&now()-appliedUntil>180){
  appliedUntil=now();seek((v.progress||0)*t.seconds);
 }
 lastVisual=v;updateProgress();
},160);
window.interludeDemoFlow={
 screen,back,enter,leaveVisual:removeVisual,
 summary:()=>Object.freeze({signedIn:F.auth,authStage,active:active?{...active}:null,seconds,playing,queue:F.queue.map(q=>({...q})),mediaError:boot.browser?lastMediaError:''}),
 active:()=>!!active,
 visual:()=>!!visualBackup,
 action:(a,b)=>{if(!a.startsWith('flow-'))return false;doAction(a.slice(5),b);return true;},
 frameIntent:(intent)=>{
  if(ui()!=='flow-player'||!active)return false;
  if(intent==='queue')go('flow-queue');
  if(intent==='source'){selected=active.id;go('flow-source')}
  return intent==='queue'||intent==='source';
 },
};
})();
