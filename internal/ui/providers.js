(() => {
'use strict';
const api=window.full?.providers;
if(!api||!window.__INTERLUDE__)return;
const {btn, row, icon, header, safe, top, subhead, small, fill, sheetTitle}=api;
const request=(action,v={})=>window.interludeRequest(action,v);
const specifications=window.__INTERLUDE__.sources;
const providers=Object.fromEntries(specifications.map(p=>[p.id,p]));
const spec=id=>providers[id];
const available=p=>!!p&&(!p.capability||!!caps[p.capability]);
const pages=new Set(['hub','provider-config','cloud','recommend','daily','cloud-list','provider-search','local','local-player','local-extract']);
let cfg={configured:false,server:''},caps={},result={},query='',source='youtube',auth={},qrc='',busy='',notice='',cloudItem=null;
let local=[],now=null,deleteID='',poll=null,seekFocused=false,localFault='';
let cloudItems=[],cloudTitle='',originResults='',requestSerial=0,searchSerial=0,searchLoading=false;
const route=()=>api.which();
const pref=()=>api.usePrefs();
const message=(text)=>(text?'<p class="p-notice" role="status">'+safe(text)+'</p>':'');
const fullBtn=(name,title,rest='')=>btn(name,safe(title),'class="bigbutton p-primary" '+rest);
const plain=(name,title,rest='')=>btn(name,safe(title),'class="p-secondary" '+rest);
const words=(s,n=120)=>String(s||'').slice(0,n);
const named=(source)=>spec(source)?.label||'';
const form=(id,name,ph,value='',type='text',max=100)=>{
 return '<form id="'+id+'" class="searchbox">'+icon('searchi')+'<input name="query" type="'+type+'" maxlength="'+max+'" value="'+safe(value)+'" placeholder="'+safe(ph)+'" autocomplete="off" aria-label="'+safe(name)+'"><button type="submit">'+safe(name)+'</button></form>';
};
function report(err){
 return words(err?.message||err||'暂时无法完成，请再试一次',170);
}
function setLocal(r){
 localFault=r.libraryLocked?report(r.error):'';
 if(localFault){local=[];now=null;return}
 if(r.ok){local=Array.isArray(r.songs)?r.songs:[];now=r.local||null}
}
function screen(title,sub,body){
 fill(top('INTERLUDE / '+safe(title))+header(title,sub)+body,'provider');
}
function redraw(){
 if(route()==='login'||pages.has(route()))api.redraw();
}
async function run(action,v={},opts={}){
 const id=++requestSerial, here=route();
 busy=action;notice='';redraw();
 try{
  const out=await request(action,v);
  if(id!==requestSerial)return;
  busy='';
  if(!out.ok)throw new Error(out.error||'服务暂不可用');
  opts.update?.(out);
  if(route()===here)redraw();
  return out;
 }catch(e){
  if(id!==requestSerial)return;
  busy='';notice=report(e);
  if(opts.failed)opts.failed();
  if(route()===here)redraw();
 }
}
let capabilityFetch;
function capabilities(){
 if(capabilityFetch)return capabilityFetch;
 capabilityFetch=(async()=>{
  try{
   const d=await request('config');
   if(!d.ok)throw new Error(d.error||'无法读取设置');
   cfg=d;
   if(cfg.configured){
    const r=await request('capabilities');
    if(!r.ok)throw new Error(r.error||'无法查询服务状态');
    caps=r.result||{};
   }else{caps={};auth={};qrc=''}
  }catch(e){notice=report(e);caps={}}
  finally{capabilityFetch=null}
 })();
 return capabilityFetch;
}
function entered(n,opts={}){
 if(n==='provider-search'){
  searchSerial++;searchLoading=false;
  if(spec(opts.provider)){source=opts.provider;query=words(opts.query,100);}
  result={};originResults='';
 }
 if(n==='settings'||n==='plugins'){capabilities().then(()=>{if(route()===n)api.redraw()});return;}
 if(!pages.has(n)&&n!=='login')return;
 notice='';busy='';
 if(n==='hub'||n==='provider-config')capabilities().then(redraw);
 if(n==='cloud')loadCloud('netease-my');
 if(n==='recommend')loadCloud('netease-recommend');
 if(n==='daily')loadCloud('netease-daily');
 if(n==='provider-search'&&opts.autosearch&&query&&spec(source)?.search!=='official')search(source,query);
 if(n==='local' || n==='local-player'||n==='local-extract')request('local-list').then(setLocal).then(redraw).catch(e=>{
  notice=report(e);redraw();
 });
 if(n==='login'){
  capabilities().then(async()=>{
   if(cfg.configured&&caps.neteaseEnabled)await authStatus();
   if(route()==='login')redraw();
  });
 }
}
function go(p,v={}){api.open(p,v)}
async function authStatus(){
 try{
  const r=await request('auth-status');
  if(!r.ok)throw new Error(r.error||'授权状态不可用');
  auth=r.result||{};qrc=r.qr||'';
  if(route()==='login')redraw();
 }catch(e){if(route()==='login'){notice=report(e);redraw()}}
}
function renewal(){
 if(poll!==null){clearTimeout(poll);poll=null}
 if(route()!=='login'||(auth.authStatus!=='waiting'&&auth.authStatus!=='starting')||document.hidden)return;
 const delay=Math.min(9000,Math.max(3700,(Number(auth.retryAt)||0)*1000-Date.now()));
 poll=setTimeout(()=>{poll=null; if(route()==='login'&&!document.hidden&&!busy)authStatus()},delay);
}
async function loadCloud(action,id=''){
 cloudItems=[];cloudTitle='';redraw();
 await capabilities();
 if(!cfg.configured||!caps.neteaseEnabled){redraw();return}
 if(!['cloud','cloud-list','recommend','daily'].includes(route()))return;
 await run(action,{item:id},{update:r=>{
  const z=r.result||{};
  cloudItems=z.playlists||z.tracks||[];
  cloudTitle=z.handle||'';
  auth={...auth,authStatus:z.authStatus||auth.authStatus};
 }});
}
async function search(p,term,page=''){
 const seq=++searchSerial,q=words(term,100).trim(),driver=spec(p);
 source=p;query=q;result={};originResults='';notice='';searchLoading=false;
 const current=()=>seq===searchSerial&&route()==='provider-search'&&source===p;
 if(!q){notice='请输入歌曲或歌手';redraw();return}
 if(!driver){notice='暂不支持该搜索来源';redraw();return}
 if(driver.search==='official'){originResults=q;redraw();return}
 const action=driver.action;
 searchLoading=true;redraw();
 try{
  await capabilities();
  if(!current())return;
  if(!cfg.configured||!available(driver))throw new Error(driver.searchHelp);
  const r=await request(action,{text:q,page});
  if(!current())return;
  if(!r.ok)throw new Error(r.error||'搜索暂时不可用，请重试');
  const data=r.result||{};
  result=driver.search==='videos'?{videos:Array.isArray(data.videos)?data.videos:[],next:data.next}:{tracks:Array.isArray(data.tracks)?data.tracks:[]};
  originResults=q;
 }catch(e){if(current())notice=report(e)}
 finally{if(current()){searchLoading=false;redraw()}}
}
function makeTabs(active){
 return '<div class="p-tabs" aria-label="选择搜索来源">'+[['demo','本地示例'],...specifications.map(p=>[p.id,p.label])].filter(([k])=>k==='demo'||pref()[k]!==false).map(([k,label])=>btn('prov-tab',safe(label),'data-provider="'+k+'" aria-pressed="'+(k===active)+'"')).join('')+'</div>';
}
function hub(){
 screen('我的曲库','本地音频与平台歌单分开管理，不把示例当成已连接的来源。',
  row('orbi','试跑完整流程','用演示账号、三来源和内置试听，不连外部平台',null,'flow-start')+
  '<div class="stack-block">'+subhead('网易云音乐','CLOUD LIBRARY')+
  row('person-f','网易云授权',auth.authStatus==='connected'?'已授权':caps.neteaseEnabled?'自行扫码确认':'需要配置开放平台',null,'login')+
  row('note-f','我的网易云歌单','创建和收藏',null,'cloud')+
  row('note-f','推荐歌单','网易云的雷达歌单',null,'recommend')+
  row('clock-f','每日推荐','单曲列表，与推荐歌单分开',null,'daily')+
  '</div><div class="stack-block">'+subhead('此设备','ON THIS DEVICE')+
  row('note-f','本地音频','导入音乐或从自有视频提取',null,'local')+
  row('plus-f','新建示例歌单','只在本机保存',null,'my-lists')+
  '</div>');
}
function settingsDetails(){
 return row('person-f','网易云音乐',auth.authStatus==='connected'?'已授权':'用户自行授权后同步',null,'login')+
   row('links-f','间奏连接服务',cfg.configured?cfg.server:'未配置，离线功能照常使用',null,'provider-config');
}
function sourceSettings(){
 return '<div class="stack-block">'+specifications.map(p=>{
  const k=p.id, enabled=pref()[k]!==false, desc=available(p)?p.ready:p.unavailable;
  return row(p.icon,p.label,enabled?desc:'已在搜索中隐藏','<span class="pill-switch'+(enabled?' on':'')+'" aria-hidden="true"></span>','prov-enable','data-provider="'+k+'" aria-pressed="'+enabled+'"');
 }).join('')+'<p class="searchhint">视频来源不参与自动换源、音频后台播放或锁屏队列。</p></div>';
}
function config(){
 screen('连接服务','只有可信的自部署服务才能处理平台请求。接入码保存在此设备。',
  (cfg.configured?'<p class="p-note">已保存 '+safe(cfg.server)+'</p>':'')+
  '<form id="provider-form" class="p-form"><label>服务 HTTPS 地址<input name="url" type="url" required maxlength="250" placeholder="https://music.example.com" value="'+safe(cfg.server||'')+'"></label><label>服务接入码<input type="password" name="code" required minlength="24" maxlength="128" autocomplete="off" placeholder="部署者提供的间奏接入码"></label><button class="bigbutton p-primary" type="submit">保存连接</button></form>'+
  (cfg.configured?plain('prov-forget','移除连接和本机会话'):'')+message(notice)+
  '<p class="searchhint">不填网易云密码、短信验证码、Cookie、私钥或 YouTube 密钥。</p>');
}
function login(){
 const state=auth.authStatus;
 let body=sheetTitle('网易云授权', !cfg.configured?'先配置自己的间奏连接服务。':!caps.neteaseEnabled?'服务还没有具备网易云开放平台授权。':state==='connected'?'已授权。间奏仅获取歌单、推荐与搜索结果。':'在网易云音乐确认授权。间奏不收集账号密码或验证码。');
 if(!cfg.configured||!caps.neteaseEnabled){
  body+=fullBtn('provider-config','去连接服务')+'<p class="detail">不支持输入网易云 Cookie 或公用代理登录。</p>';
 }else if(state==='connected'){
  if(auth.handle)body+='<p class="p-note">'+safe(auth.handle)+'</p>';
  body+=fullBtn('cloud','我的歌单')+plain('prov-logout','断开网易云');
 }else if(state==='waiting'||state==='starting'){
  body+=(qrc?'<img class="p-qr" alt="网易云音乐扫码授权二维码" src="'+safe(qrc)+'"><p class="detail">用另一台设备的网易云音乐扫码，也可尝试在本机打开授权页。</p>'+plain('prov-auth-open','在本机打开授权页'):'<p class="detail" aria-live="polite">正在获取二维码…</p>');
  body+=plain('prov-login','重新获取');
 }else{
  body+=fullBtn('prov-login',busy?'正在联系服务…':'获取授权二维码',busy?'disabled':'');
  if(state==='expired')body+='<p class="detail">二维码已过期，请重新获取。</p>';
 }
 body+=message(notice||auth.error);
 renewal();
 return body;
}
function lockedCloud(){
 if(!cfg.configured||!caps.neteaseEnabled)return message(notice||'网易云服务未配置。')+fullBtn('provider-config','去连接服务');
 if(auth.authStatus!=='connected'&&!cloudItems.length)return message(notice||'请先授权网易云账号。')+fullBtn('login','去授权');
 return '';
}
function cloudScreen(n){
 const title={cloud:'我的网易云歌单',recommend:'推荐歌单',daily:'每日推荐','cloud-list':cloudItem?.name||'歌单详情'}[n];
 const isSongs=n==='daily'||n==='cloud-list';
 const sub={cloud:'来自当前已授权的网易云音乐账号',recommend:'来自网易云音乐的雷达歌单',daily:'来自网易云音乐的每日单曲推荐','cloud-list':'网易云音乐 · 歌单曲目'}[n];
 const stale=lockedCloud();
 const data=cloudItems.length?'<div class="p-results">'+cloudItems.map((x,i)=>isSongs?trackRow(x,i,'cloud'):row('note-f',words(x.name),words(x.subtitle)||((x.count||0)+' 首'),null,'prov-cloud-list','data-pos="'+i+'"')).join('')+'</div>':message(notice||(busy?'正在加载…':'暂无内容'));
 screen(title,sub,stale||data);
}
function trackRow(t,i,group){
 return '<div class="p-result"><div class="p-metadata"><strong>'+safe(words(t.title))+'</strong>'+small(words([t.artist,t.album].filter(Boolean).join(' · ')))+'</div>'+
  plain('prov-alt','找同名版本','data-pos="'+i+'" data-group="'+group+'"')+'</div>';
}
function videoRows(videos){
 if(!videos.length)return message('没有找到允许嵌入的音乐视频。');
 return '<div class="p-results" aria-label="'+safe(named(source))+' 搜索结果">'+videos.map((v,i)=>{
   const art=typeof v.thumbnail==='string'&&v.thumbnail.startsWith('https://i.ytimg.com/')?
    '<img class="p-thumb" alt="" referrerpolicy="no-referrer" src="'+safe(v.thumbnail)+'">':'';
   return '<div class="p-result">'+art+'<div class="p-metadata"><strong>'+safe(v.title)+'</strong>'+small(v.channel)+'<small>YouTube</small></div>'+
    plain('prov-video','视频备选','data-pos="'+i+'"')+'</div>';
 }).join('')+'</div>';
}
function providerSearch(){
 const driver=spec(source),label=named(source);
 if(!driver){screen('按平台搜索','来源未启用',makeTabs(''));return}
 const from='<p class="searchhint">搜索结果与本地示例独立，不会将公开版本标成网易云原版。</p>';
 const formSearch=form('provider-search-form','搜索','歌曲、歌手',query);
 const got=(driver.search==='videos'?result.videos:result.tracks)||[];
 let block='';
 if(driver.search==='official'){
  block='<p class="p-note">本版不抓取 B 站列表。可以留在间奏里查看 B 站官方搜索页。</p>'+
   (originResults?fullBtn('prov-official','查看 B 站官方搜索页'):'');
 }else if(driver.search==='videos'){
  block='<p class="p-note">来自 YouTube Data API。只展示可见视频备选，不提供纯音频。</p>'+
   (originResults?videoRows(got):'')+
   (result.next?plain('prov-next-results','下一页'):'');
 }else{
  block='<p class="p-note">网易云结果仅用于查看目录、歌单与查找其他公开版本。本包不播放未获得流媒体权限的歌曲。</p>'+
   (originResults?got.map((t,i)=>trackRow(t,i,'search')).join('')||message('没有找到结果。'):'');
 }
 if(driver.videoLink){
  block+='<div class="stack-block">'+subhead('已有视频链接','OFFICIAL VIDEO')+
    form('video-link-form','打开视频',driver.videoLink,'', 'text',650)+
    '<p class="searchhint">视频在间奏打开，必须显示画面；关闭页面或切后台时停止。</p></div>';
 }
 screen(label+'搜索','搜索来源来自对应平台',makeTabs(source)+formSearch+message(searchLoading?'正在搜索…':notice)+block+from);
}
function positionLabel(ms) {
 let sec=Math.max(0,Math.floor(Number(ms||0)/1000));
 return Math.floor(sec/60)+':'+String(sec%60).padStart(2,'0');
}
function localPage(){
 if(localFault){screen('本地音频','曲库暂不可修改',message(localFault));return}
 const rows='<div class="p-results">'+local.map((s,i)=>'<div class="p-result">'+
   btn('prov-local-play','<span class="p-metadata"><strong>'+safe(s.title)+'</strong>'+small(s.lengthMs?positionLabel(s.lengthMs):'本地音频')+'</span>','class="p-song-click" data-pos="'+i+'"')+
   btn('prov-local-like',icon('heart'),'class="p-icon'+(s.liked?' is-liked':'')+'" aria-label="'+(s.liked?'取消喜欢':'喜欢')+'" data-pos="'+i+'"')+
   btn('prov-local-remove',icon('closei'),'class="p-icon" aria-label="删除导入副本" data-pos="'+i+'"')+
   (deleteID===s.id?plain('prov-local-remove-confirm','确认删除','data-pos="'+i+'"'):'')+'</div>').join('')+'</div>';
 screen('本地音频','跨七款界面共用；文件不会上传。',
  fullBtn('prov-import','导入音乐',busy?'disabled':'')+plain('local-extract','从自己的视频提取音频')+
  (now?plain('local-player','回到正在播放'):'')+message(busy?'等待文件或导入中…':notice)+
  (local.length?rows:message('还没有导入的音频。支持 MP3、M4A（AAC）、WAV 和 FLAC。')));
}
function extractPage(){
 if(localFault){screen('从视频提取音频','曲库暂不可修改',message(localFault));return}
 screen('从视频提取音频','只处理你选择的本地 MP4 或 MOV；以 M4A 导入。',
  '<form id="extract-form" class="p-form"><label class="p-check"><input type="checkbox" name="allowed" required>我有权处理此视频及其音轨</label>'+
  '<button class="bigbutton p-primary" type="submit" '+(busy?'disabled':'')+'>选择本地视频</button></form>'+
  message(busy?'等待文件或提取中…':notice)+'<p class="searchhint">不支持 YouTube、B 站链接、受保护视频和非 AAC 音轨，上限 350 MB。</p>');
}
function localPlayer(){
 if(localFault){screen('本地正在播放','曲库暂不可修改',message(localFault));return}
 if(!now){screen('正在播放','本地音频',message('请选择一首本地音乐。')+fullBtn('local','返回本地音频'));return}
 const r=now;
 const controls='<div class="p-control">'+btn('prov-local-prev','‹','aria-label="上一首"')+
  btn('prov-local-toggle',icon(r.playing?'pausei':'playi'),'id="local-toggle" aria-label="'+(r.playing?'暂停':'播放')+'"')+
  btn('prov-local-next','›','aria-label="下一首"')+'</div>';
 screen(r.title,'正在播放 · 本地音频',
  '<div class="p-record">'+icon('note-f')+'</div><div class="p-position"><label class="p-sr" for="local-seek">播放进度</label><input id="local-seek" type="range" min="0" max="1000" value="'+Math.floor((r.durationMs?r.positionMs/r.durationMs:0)*1000)+'" '+(r.durationMs?'':'disabled')+'><div id="local-times">'+positionLabel(r.positionMs)+' / '+positionLabel(r.durationMs)+'</div></div>'+controls+
  message(notice)+plain('local','回到本地曲库'));
}
function onRoute(n){
 if(n==='hub')hub();
 else if(n==='provider-config')config();
 else if(n==='cloud'||n==='recommend'||n==='daily'||n==='cloud-list')cloudScreen(n);
 else if(n==='provider-search')providerSearch();
 else if(n==='local')localPage();
 else if(n==='local-player')localPlayer();
 else if(n==='local-extract')extractPage();
 else return false;
 return true;
}
async function navigateAction(a,b){
 const i=Number(b.dataset.pos);
 if(a==='prov-tab'){
  const term=document.querySelector('#full-q,#provider-search-form input')?.value||query;
  if(b.dataset.provider==='demo'){go('search');return}
  go('provider-search',{provider:b.dataset.provider,query:term,back:'search'});
  capabilities().then(redraw);
 }else if(a==='prov-enable'){
  const p=b.dataset.provider;pref()[p]=pref()[p]===false;api.redraw();
 }else if(a==='prov-forget'){
  await run('config-remove',{}, {update:r=>{cfg=r;caps={};auth={};qrc=''}});
 }else if(a==='prov-login'){
  qrc='';auth={};
  await run('auth-start',{}, {update:r=>{auth=r.result||{};qrc=r.qr||''}});
 }else if(a==='prov-logout'){
  await run('auth-logout',{}, {update:()=>{auth={};cloudItems=[];qrc=''}});
 }else if(a==='prov-auth-open'){
  await run('auth-open');
 }else if(a==='prov-cloud-list'&&cloudItems[i]){
  cloudItem=cloudItems[i];const back=route();go('cloud-list',{back});await loadCloud('netease-playlist',cloudItem.id);
 }else if(a==='prov-alt'){
  const track=(b.dataset.group==='cloud'?cloudItems:result.tracks||[])[i];
  const candidates=specifications.filter(x=>x.videoLink&&pref()[x.id]!==false);
  const driver=candidates.find(x=>x.search==='videos'&&available(x))||candidates.find(x=>x.search==='official')||candidates[0];
  if(track&&driver)go('provider-search',{provider:driver.id,query:[track.title,track.artist].filter(Boolean).join(' '),back:route()});
  else if(!driver)api.toast('没有启用视频备选来源');
  capabilities().then(redraw);
 }else if(a==='prov-official'){
  await run('official-search',{provider:source,text:originResults});
 }else if(a==='prov-video'&&result.videos?.[i]){
  await run('video',{provider:source,text:result.videos[i].id});
 }else if(a==='prov-next-results'&&result.next){
  search(source,query,result.next);
 }else if(a==='prov-import'){
  await run('local-import',{}, {update:setLocal});
 }else if(a==='prov-local-play'&&local[i]){
  if(await run('local-play',{item:local[i].id},{update:setLocal}))go('local-player');
 }else if(a==='prov-local-like'&&local[i]){
  await run('local-like',{item:local[i].id},{update:setLocal});
 }else if(a==='prov-local-remove'&&local[i]){
  deleteID=deleteID===local[i].id?'':local[i].id;redraw();
 }else if(a==='prov-local-remove-confirm'&&local[i]?.id===deleteID){
  const id=deleteID;deleteID='';await run('local-remove',{item:id},{update:setLocal});
 }else if(a.startsWith('prov-local-')){
  const allowed={'prov-local-toggle':'local-toggle','prov-local-prev':'local-prev','prov-local-next':'local-next'}[a];
  if(allowed)await run(allowed,{}, {update:setLocal});
 }
}
document.addEventListener('submit',async e=>{
 const a=e.target;
 if(!['provider-form','provider-search-form','video-link-form','extract-form'].includes(a?.id))return;
 e.preventDefault();
 const d=new FormData(a);
 if(a.id==='provider-form'){
  const text=String(d.get('url')||'').trim(), secret=String(d.get('code')||'').trim();
  a.elements.code.value='';
  await run('config-save',{text,secret},{update:r=>{cfg=r;caps={};auth={};qrc='';capabilities().then(redraw)}});
 }else if(a.id==='provider-search-form'){
  const term=String(d.get('query')||'');
  const provider=source;await search(provider,term);
 }else if(a.id==='video-link-form'){
  await run('video',{provider:source,text:String(d.get('query')||'')});
 }else if(d.get('allowed')){
  if(await run('local-import',{onlyVideo:true,confirmed:true},{update:setLocal}))go('local');
 }
});
document.addEventListener('pointerdown',e=>{if(e.target.id==='local-seek')seekFocused=true});
document.addEventListener('pointerup',()=>{seekFocused=false});
document.addEventListener('pointercancel',()=>{seekFocused=false});
document.addEventListener('change',e=>{
 if(e.target.id==='local-seek')run('local-seek',{position:Number(e.target.value)/1000},{update:setLocal});
});
document.addEventListener('visibilitychange',()=>{if(!document.hidden&&route()==='login'&&cfg.configured&&caps.neteaseEnabled)authStatus()});
window.addEventListener('interlude-native',e=>{
 const m=e.detail;
 if(m.type==='video-error'){api.toast(m.error);return}
 if(m.type!=='local-state')return;
 now=m.local||null;
 if(!now||route()!=='local-player'||!m.ok){if(!m.ok)notice='本地音频播放失败';redraw();return}
 const times=document.getElementById('local-times'), seek=document.getElementById('local-seek'), toggle=document.getElementById('local-toggle'), title=document.querySelector('#stack .stack-hd h2');
 if(times)times.textContent=positionLabel(now.positionMs)+' / '+positionLabel(now.durationMs);
 if(seek&&!seekFocused){seek.disabled=!now.durationMs;seek.value=Math.round((now.durationMs?now.positionMs/now.durationMs:0)*1000)}
 if(toggle){toggle.setAttribute('aria-label',now.playing?'暂停':'播放');toggle.innerHTML=icon(now.playing?'pausei':'playi')}
 if(title)title.textContent=now.title;
});
window.interludeSources={
 is:n=>pages.has(n),
 leave:n=>{if(n==='provider-search'){searchSerial++;searchLoading=false}},
 entered,screen:onRoute,login,settingsDetails,sourceSettings,
 tabs:()=>makeTabs('demo'),
 action:(a,b)=>{if(!a.startsWith('prov-'))return false;navigateAction(a,b);return true}
};
})();
