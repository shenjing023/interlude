import { Animated, Canvas, Scroll, Text, View, cleanup, computed, effect, mount, reduceMotion, safeAreaInsets, signal, untracked } from "nsgo";
import { Input } from "nsgo/base";
import type { YNode } from "nsgo";
import { action, keyboardHeight, nav, readPlayback, readScreen, submit, tab, toggle } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import { NativePlayer } from "./NativePlayer";
import { Btn, Caption, Home, Note, Row, Track, tint, dark, paper, card, ash, row, edge } from "./LibraryUI";
import { SearchBox } from "./SearchBox";

const sections:Record<string,[string,string]> = {
 home:["间奏","INTERLUDE"], list:["歌单详情","PLAYLIST"], likes:["我喜欢的音乐","FAVORITES"],
 recent:["最近播放","HISTORY"], search:["搜索","SEARCH"], result:["搜索","SEARCH"], empty:["搜索","SEARCH"],
 settings:["设置","SETTINGS"], cloud:["我的网易云歌单","CLOUD LIBRARY"], recommend:["推荐歌单","RECOMMENDED"], daily:["每日推荐","DAILY PICKS"],
};
const emptyCopy:Record<string,[string,string]>={
 "likes":["还没有喜欢的歌","在播放器里点亮爱心，歌曲就会留在这里。"],
 "recent":["还没有播放记录","听过的歌会按播放时间排列。"],
 "list":["歌单里还没有歌","找到喜欢的歌后，点更多操作，添加到歌单。"],
 "cloud":["账号下还没有歌单","可以先听听推荐歌单。"],
 "recommend":["暂时没有推荐歌单","试试搜索歌名或歌手。"],
 "daily":["今天还没有推荐","试试搜索歌名或歌手。"],
};
const tabs:[Glyph,string][]=[["home","首页"],["search","搜索"],["settings","设置"]];
const sheetChrome = {
 backgroundColor:"#12161B",
 borderTopLeftRadius:26,
 borderTopRightRadius:26,
 borderTopWidth:1,
 borderLeftWidth:1,
 borderRightWidth:1,
 borderColor:"rgba(255,255,255,0.11)",
 paddingTop:10,
 gap:8,
};

function Field(p:{id:string;placeholder:string;value:string;set:(v:string)=>void;send?:()=>void;secret?:boolean;max?:number}){
 return <Input testID={p.id} value={p.value} placeholder={p.placeholder} accessibilityLabel={p.placeholder}
  onChange={({value})=>p.set(value)} onSubmit={({text})=>{p.set(text);p.send?.();}} maxLength={p.max||180} masked={p.secret}
  autoCorrect={false} autoCapitalize="none" autoFocus={p.id==="playlist-name"} returnKeyType="done"
  style={{color:paper,backgroundColor:card,paddingHorizontal:14,minHeight:50,borderRadius:14,borderWidth:1,borderColor:edge,fontSize:15}}/>;
}

function QRBlock(p:{value:string}){
 return <View style={{width:176,height:176,backgroundColor:paper,borderRadius:8,alignSelf:"center",overflow:"hidden"}}>
  <Canvas testID="native-qr" style={{flex:1}} draw={(c,b)=>{
   const [count,bits]=p.value.split(":");const n=Number(count)||21;
   const cell=Math.floor(Math.min(b.width,b.height)/(n+8)),x0=Math.floor((b.width-cell*n)/2),y0=Math.floor((b.height-cell*n)/2);
   c.fillStyle="#101516";
   for(let y=0;y<n;y++)for(let x=0;x<n;x++){
    if(bits?.[y*n+x]==="1")c.fillRect(x0+x*cell,y0+y*cell,cell,cell);
   }
  }}/>
 </View>;
}

function SheetHandle(){
 return <View style={{alignItems:"center",paddingBottom:2}}>
  <View style={{width:36,height:4,borderRadius:2,backgroundColor:"rgba(232,230,223,0.22)"}}/>
 </View>;
}

function Settings(p:{s:nativeScreen;accent:string;onClearCache:()=>void}){
 const general=()=>p.s.rows?.filter(x=>x.action!=="theme")||[];
 return <View style={{gap:12}}>
  <Caption label="单手操作" end={p.s.leftHand?"左手镜像":"默认右手"}/>
  <View style={{...row,gap:8,justifyContent:"flex-start"}}>
   <Btn id="hand-right" label="右手操作" shade={p.accent} on={!p.s.leftHand} run={()=>action("hand","right")}/>
   <Btn id="hand-left" label="左手镜像" shade={p.accent} on={!!p.s.leftHand} run={()=>action("hand","left")}/>
  </View>
  <View>{general().map((d,i)=><Row data={d} index={i} accent={p.accent} onPress={d.id==="cache"?()=>{if((p.s.cacheCount||0)>0)p.onClearCache();else action("clear-cache","");}:undefined}/>)}</View>
 </View>;
}

function Body(p:{s:nativeScreen;accent:string;onClearCache:()=>void;onClearRecent:()=>void}){
 const s=()=>p.s;
 const route=computed(()=>s().route||"home");
 const searchPage=computed(()=>["search","result","empty"].includes(route()));
 const records=()=>s().tracks||[];
 const entries=()=>s().rows||[];
 const empty=()=>emptyCopy[route()];
 const vacant=()=>!!empty()&&!records().length&&!s().busy&&!s().problem&&entries().every(d=>d.action==="account-reload");
 return <View style={{paddingHorizontal:20,paddingBottom:24,gap:12}}>
  {!!s().problem&&!s().sheet&&<Note text={s().problem} kind="error"/>}
  {!!s().notice&&!s().sheet&&<Note text={s().notice}/>}
  {route()==="home"&&<Home s={s()} accent={p.accent}/>}
  {route()==="settings"&&<Settings s={s()} accent={p.accent} onClearCache={p.onClearCache}/>}
  {route()==="recent"&&records().length>0&&<View style={row}>
    <Text style={{color:ash,fontSize:13}}>{records().length+" 首"}</Text>
    <Btn id="clear-history" label="清空播放记录" flat={true} shade={p.accent} run={p.onClearRecent}/>
  </View>}
  {vacant()&&<View testID="empty-state" style={{gap:9,paddingVertical:13}}>
   <Text style={{fontSize:19,color:paper,fontWeight:"600"}}>{empty()[0]}</Text>
   <Text style={{fontSize:14,color:ash,lineHeight:22}}>{empty()[1]}</Text>
   <Btn id="find-music" label={route()==="cloud"?"浏览推荐歌单":"去找歌"} shade={p.accent} strong={true}
      run={()=>route()==="cloud"?action("nav-account","recommend"):nav("search")}/>
  </View>}
  {entries().length>0&&!["settings","home"].includes(route())&&<View>
   {entries().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}
  </View>}
  {records().length>0&&!searchPage()&&<View>
   {records().map((t,i)=><Track data={t} index={i} current={t.id===s().current} accent={p.accent}/>)}
  </View>}
  {s().busy&&!searchPage()&&s().sheet!=="login"&&<Note text="正在读取歌单…"/>}
 </View>;
}

function Feedback(p:{s:nativeScreen;floating?:boolean}){
 const accent=()=>tint(p.s.theme||"sun");
 const insets=safeAreaInsets();
 return <View testID="feedback" accessibilityLiveRegion="polite"
   style={{...row,gap:8,borderRadius:18,paddingLeft:16,paddingRight:8,backgroundColor:"rgba(22,28,35,0.95)",borderColor:"rgba(255,255,255,0.12)",borderWidth:1,minHeight:50,
    ...(p.floating?{position:"absolute" as const,left:22,right:22,top:Math.max(44,insets().top+10)}:{marginHorizontal:16,marginBottom:8})}}>
   <Text style={{color:paper,fontSize:13.5,flex:1,numberOfLines:2}}>{p.s.feedback}</Text>
   {p.s.canUndo?<Btn id="undo" label="撤销" flat={true} shade={accent()} run={()=>action("undo","")}/>:
    <Btn id="dismiss-feedback" label="知道了" flat={true} shade={accent()} run={()=>action("dismiss","")}/>}
 </View>;
}

function QueueSheetContent(p:{s:nativeScreen;accent:string;open:boolean;progress:number}){
 const insets=safeAreaInsets();
 const tracks=()=>p.s.queueTracks||[];
 const lift=()=>Math.round((1-p.progress)*48);
 return <View
   testID={p.open?"queue-sheet":undefined}
   style={{
    ...sheetChrome,
    height:"62%",
    maxHeight:540,
    marginBottom:-lift(),
    opacity:Math.min(1,p.progress*1.35),
    paddingBottom:Math.max(16,insets().bottom+8),
   }}
  >
   <SheetHandle/>
   <View style={{paddingHorizontal:20,paddingBottom:10,borderBottomWidth:1,borderBottomColor:edge,gap:3}}>
    <View style={{flexDirection:"row",alignItems:"center",gap:8}}>
     <Text style={{color:"#F2F0E8",fontSize:17,fontWeight:"700"}}>播放队列</Text>
     <Text style={{color:ash,fontSize:12,fontFamily:"monospace"}}>{p.s.queueSize+" 首"}</Text>
    </View>
    {!!p.s.nextTitle&&<Text style={{color:p.accent,fontSize:12,numberOfLines:1}}>{"下一首 · "+p.s.nextTitle}</Text>}
   </View>
   {tracks().length>0?(
    <Scroll style={{flex:1}} contentStyle={{paddingHorizontal:18,paddingBottom:12}}>
     {tracks().map((t,i)=><Track data={t} index={i} current={t.id===p.s.current} queue={true} accent={p.accent}/>)}
    </Scroll>
   ):(
    <View testID="queue-empty" style={{flex:1,justifyContent:"center",alignItems:"center",paddingHorizontal:28,gap:8}}>
     <Text style={{color:paper,fontSize:16,fontWeight:"600"}}>队列是空的</Text>
     <Text style={{color:ash,fontSize:13,textAlign:"center",lineHeight:20}}>在歌曲的更多操作里，选择下一首播放或加入队尾。</Text>
    </View>
   )}
 </View>;
}

function SongSheetContent(p:{s:nativeScreen;accent:string;open:boolean;progress:number}){
 const insets=safeAreaInsets();
 const t=()=>p.s.sheetTrack;
 const rows=()=>p.s.sheetRows||[];
 const lift=()=>Math.round((1-p.progress)*24);
 return <View
   testID={p.open?"song-sheet":undefined}
   style={{
    ...sheetChrome,
    maxHeight:"76%",
    marginBottom:-lift(),
    opacity:Math.min(1,p.progress*1.35),
    paddingBottom:Math.max(18,insets().bottom+10),
   }}
  >
   <SheetHandle/>
   {!!t()?.title&&<View style={{paddingHorizontal:20,paddingBottom:12,borderBottomWidth:1,borderBottomColor:edge,gap:4}}>
    <View style={{flexDirection:"row",alignItems:"center",gap:6}}>
     <Text style={{color:"#F2F0E8",fontSize:16.5,fontWeight:"700",numberOfLines:1,flexShrink:1}}>{t().title}</Text>
     {!!t().vip&&<View style={{paddingHorizontal:5.5,paddingVertical:1.5,borderRadius:5,backgroundColor:"rgba(228,184,106,0.14)",borderWidth:1,borderColor:"rgba(228,184,106,0.38)"}}><Text style={{color:"#E4B86A",fontSize:9.5,fontWeight:"700",letterSpacing:.6,fontFamily:"monospace"}}>VIP</Text></View>}
    </View>
    {!!t().artist&&<Text style={{color:ash,fontSize:12.5,numberOfLines:1}}>{t().artist}</Text>}
   </View>}
   <View style={{paddingHorizontal:18}}>
    {rows().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}
   </View>
 </View>;
}

function AddSheetContent(p:{s:nativeScreen;accent:string;open:boolean;progress:number}){
 const insets=safeAreaInsets();
 const rows=()=>p.s.sheetRows||[];
 const lift=()=>Math.round((1-p.progress)*24);
 return <View
   testID={p.open?"add-sheet":undefined}
   style={{
    ...sheetChrome,
    maxHeight:"74%",
    marginBottom:-lift(),
    opacity:Math.min(1,p.progress*1.35),
    paddingBottom:Math.max(18,insets().bottom+10),
   }}
  >
   <SheetHandle/>
   <View style={{paddingHorizontal:20,paddingBottom:10,borderBottomWidth:1,borderBottomColor:edge,gap:3}}>
    <Text style={{color:"#F2F0E8",fontSize:17,fontWeight:"700"}}>添加到歌单</Text>
    {!!p.s.sheetTrack?.title&&<Text style={{color:ash,fontSize:12.5,numberOfLines:1}}>{p.s.sheetTrack.title}</Text>}
   </View>
   {!!p.s.problem&&<View style={{paddingHorizontal:18}}><Note text={p.s.problem} kind="error"/></View>}
   {!!p.s.notice&&<View style={{paddingHorizontal:18}}><Note text={p.s.notice}/></View>}
   {rows().length>0?(
    <Scroll style={{maxHeight:320}} contentStyle={{paddingHorizontal:18}}>
     {rows().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}
    </Scroll>
   ):(
    <View style={{paddingHorizontal:22,paddingVertical:18,gap:5}}>
     <Text style={{color:paper,fontSize:15,fontWeight:"600"}}>还没有自建歌单</Text>
     <Text style={{color:ash,fontSize:13,lineHeight:20}}>新建歌单后，会自动把这首歌加进去。</Text>
    </View>
   )}
   <View style={{paddingHorizontal:18,paddingTop:4}}>
    <Btn id="add-create" label="新建自建歌单" strong={true} shade={p.accent} run={()=>nav("create")}/>
   </View>
 </View>;
}

function LoginSheetContent(p:{s:nativeScreen;accent:string;open:boolean;progress:number}){
 const insets=safeAreaInsets();
 const s=()=>p.s, stage=()=>s().auth||"";
 const done=()=>stage()==="connected";
 const waiting=()=>["waiting","scanned"].includes(stage());
 const expired=()=>stage()==="expired";
 const lift=()=>Math.round((1-p.progress)*24);
 return <View
   testID={p.open?"login-sheet":undefined}
   style={{
    ...sheetChrome,
    maxHeight:"82%",
    marginBottom:-lift(),
    opacity:Math.min(1,p.progress*1.35),
    paddingBottom:Math.max(20,insets().bottom+12),
   }}
  >
   <SheetHandle/>
   <View style={{paddingHorizontal:20,paddingBottom:10,borderBottomWidth:1,borderBottomColor:edge,flexDirection:"row",alignItems:"center",justifyContent:"space-between"}}>
    <Text style={{color:"#F2F0E8",fontSize:17,fontWeight:"700"}}>网易云音乐</Text>
    <Text style={{color:done()?p.accent:ash,fontSize:12}}>{done()?"已登录":waiting()?(stage()==="scanned"?"等待确认":"扫码登录"):"账号授权"}</Text>
   </View>
   <Scroll style={{maxHeight:460}} contentStyle={{paddingHorizontal:20,paddingTop:6,paddingBottom:8,gap:12}}>
    {!!s().problem&&<Note text={s().problem} kind="error"/>}
    {!!s().notice&&<Note text={s().notice}/>}
    {!done()&&<View style={{gap:12}}>
     {stage()==="waiting"&&<Text style={{color:ash,fontSize:13.5,lineHeight:20}}>保存二维码后，在网易云扫一扫中选图确认</Text>}
     {expired()&&<Note text="授权码已过期，请重新获取。"/>}
     {!!s().qr&&stage()==="waiting"&&<QRBlock value={s().qr||""}/>}
     {stage()==="scanned"&&<Note text={"已扫码"+(s().handle?"（"+s().handle+"）":"")+"，请在网易云音乐点击确认登录。"}/>}
     {s().busy&&<Note text="正在连接网易云音乐…"/>}
     {!waiting()&&!s().busy&&<Btn id="auth-start" label={expired()?"重新获取二维码":"获取登录二维码"} strong={true} shade={p.accent} run={()=>action("auth-start","")}/>}
     {!!s().qr&&stage()==="waiting"&&!s().busy&&<Btn id="auth-save-qr" label="保存二维码到相册" strong={true} shade={p.accent} run={()=>action("auth-save-qr","")}/>}
     {(stage()==="waiting"||stage()==="scanned")&&!s().busy&&<Btn id="auth-status" label="我已确认，检查登录" strong={stage()==="scanned"} shade={p.accent} run={()=>action("auth-status","")}/>}
     {waiting()&&<Btn label="取消本次登录" flat={true} shade={p.accent} run={()=>action("auth-cancel","")}/>}
    </View>}
    {done()&&<View style={{gap:12}}>
     <Note text={"已登录 · "+(s().handle||"网易云音乐")}/>
     <Btn id="auth-playlists" label="打开我的网易云歌单" strong={true} shade={p.accent} run={()=>action("nav-account","cloud")}/>
     <Btn id="auth-logout" label="退出登录" run={()=>action("auth-logout","")}/>
    </View>}
   </Scroll>
 </View>;
}

function CreateDialogContent(p:{s:nativeScreen;accent:string;open:boolean;progress:number}){
 const v=signal("");
 const kb=computed(()=>Math.max(0,keyboardHeight()));
 const create=()=>submit("create",v(),"");
 return <View style={{flex:1,justifyContent:"center",alignItems:"center",paddingHorizontal:26,paddingBottom:kb()}}>
  <View
   testID={p.open?"create-dialog":undefined}
   style={{
    width:"100%",
    maxWidth:348,
    marginTop:Math.round((1-p.progress)*20),
    opacity:Math.min(1,p.progress*1.35),
    backgroundColor:"#161B22",
    borderRadius:22,
    borderWidth:1,
    borderColor:"rgba(255,255,255,0.12)",
    padding:22,
    gap:14,
   }}
  >
   <Text style={{color:"#F2F0E8",fontSize:17.5,fontWeight:"700"}}>新建歌单</Text>
   {!!p.s.problem&&<Note text={p.s.problem} kind="error"/>}
   <Field id="playlist-name" placeholder="歌单名称" value={v()} set={v.set} send={create} max={30}/>
   <View style={{flexDirection:"row",justifyContent:"flex-end",gap:10,paddingTop:2}}>
    <Btn id="create-cancel" label="取消" run={()=>action("close-sheet","")}/>
    <Btn id="create-playlist" label="创建" shade={p.accent} strong={true} run={create}/>
   </View>
  </View>
 </View>;
}

function SheetOverlay(p:{s:nativeScreen;kind:string;accent:string;progress:number;open:boolean}){
 const backdropID=()=>p.open?(p.kind+"-backdrop"):undefined;
 const dismiss=()=>action(p.kind==="queue"?"close-queue":"close-sheet","");
 const isDialog=()=>p.kind==="create";
 return <View style={{position:"absolute",top:0,left:0,right:0,bottom:0,justifyContent:isDialog()?"center":"flex-end",pointerEvents:p.open?"auto":"none"}}>
  <View
   testID={backdropID()}
   role="button"
   accessible={p.open}
   accessibilityLabel="关闭弹窗"
   onPress={dismiss}
   style={{position:"absolute",top:0,left:0,right:0,bottom:0,backgroundColor:"rgba(5,7,9,0.64)",opacity:p.progress}}
  />
  {p.kind==="queue"&&<QueueSheetContent s={p.s} accent={p.accent} open={p.open} progress={p.progress}/>}
  {p.kind==="song"&&<SongSheetContent s={p.s} accent={p.accent} open={p.open} progress={p.progress}/>}
  {p.kind==="add"&&<AddSheetContent s={p.s} accent={p.accent} open={p.open} progress={p.progress}/>}
  {p.kind==="login"&&<LoginSheetContent s={p.s} accent={p.accent} open={p.open} progress={p.progress}/>}
  {p.kind==="create"&&<CreateDialogContent s={p.s} accent={p.accent} open={p.open} progress={p.progress}/>}
 </View>;
}

function ConfirmDialog(p:{idPrefix:string;title:string;body:string;confirmLabel:string;progress:number;open:boolean;onCancel:()=>void;onConfirm:()=>void}){
 return <View style={{position:"absolute",top:0,left:0,right:0,bottom:0,justifyContent:"center",alignItems:"center",paddingHorizontal:28,pointerEvents:p.open?"auto":"none"}}>
  <View
    testID={p.open?p.idPrefix+"-backdrop":undefined}
    role="button"
    accessible={p.open}
    accessibilityLabel="取消"
    onPress={p.onCancel}
    style={{position:"absolute",top:0,left:0,right:0,bottom:0,backgroundColor:"rgba(5,7,9,0.68)",opacity:p.progress}}
  />
  <View
    testID={p.open?p.idPrefix+"-confirm-dialog":undefined}
    style={{
      width:"100%",
      maxWidth:340,
      marginTop:Math.round((1-p.progress)*18),
      opacity:Math.min(1,p.progress*1.35),
      backgroundColor:"#161B22",
      borderRadius:22,
      borderWidth:1,
      borderColor:"rgba(255,255,255,0.12)",
      padding:22,
      gap:14,
    }}
  >
   <Text style={{color:"#F2F0E8",fontSize:17.5,fontWeight:"700"}}>{p.title}</Text>
   <Text style={{color:ash,fontSize:13.5,lineHeight:21}}>{p.body}</Text>
   <View style={{flexDirection:"row",justifyContent:"flex-end",gap:10,paddingTop:4}}>
    <Btn id={p.idPrefix+"-cancel"} label="取消" run={p.onCancel}/>
    <View
      testID={p.idPrefix+"-confirm"}
      role="button"
      accessible={true}
      focusable={true}
      accessibilityLabel={p.confirmLabel}
      onPress={p.onConfirm}
      pressedStyle={{opacity:.75}}
      focusVisibleStyle={{borderWidth:1,borderColor:"#F6DDD6"}}
      style={{paddingHorizontal:18,minHeight:44,borderRadius:22,backgroundColor:"#E06D5E",justifyContent:"center",alignItems:"center"}}
    >
     <Text style={{color:"#0B0D0F",fontSize:14,fontWeight:"700",letterSpacing:.3}}>{p.confirmLabel}</Text>
    </View>
   </View>
  </View>
 </View>;
}

function Mini(p:{s:nativeScreen;accent:string}){
 const v=computed(()=>readPlayback());
 const fraction=computed(()=>v().duration>0?Math.min(1,Math.max(0,v().position/v().duration)):0);
 const left=()=>!!p.s.leftHand;
 return <View style={{...row,flexDirection:left()?"row-reverse":"row",marginHorizontal:16,marginBottom:8,paddingLeft:left()?8:12,paddingRight:left()?12:8,minHeight:62,backgroundColor:"rgba(20,25,31,0.94)",borderWidth:1,borderColor:"rgba(255,255,255,0.10)",borderRadius:22,overflow:"hidden",gap:2}}>
   <View testID="mini-open" role="button" accessible={true} focusable={true} accessibilityLabel={"打开播放器："+v().track.title} onPress={()=>nav("player")}
    style={{...row,flexDirection:left()?"row-reverse":"row",justifyContent:"flex-start",flex:1,minHeight:54,gap:12}} pressedStyle={{opacity:.72}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <View style={{backgroundColor:"rgba(123,181,183,0.12)",borderWidth:1,borderColor:"rgba(123,181,183,0.22)",width:42,height:42,borderRadius:13,justifyContent:"center",alignItems:"center"}}>
     <Icon glyph={v().playing?"sound":"album"} tint={p.accent} size={20}/>
    </View>
    <View style={{flex:1,gap:3}}>
     <Text style={{color:"#F2F0E8",fontSize:14.5,fontWeight:"600",numberOfLines:1}}>{v().track.title||"暂无曲目"}</Text>
     <Text style={{color:ash,fontSize:11.5,numberOfLines:1}}>{v().problem?"播放失败 · 点开重试":[v().playing?"播放中":"已暂停",v().track.artist].filter(Boolean).join(" · ")}</Text>
    </View>
   </View>
   <View testID="mini-toggle" role="button" accessible={true} focusable={true} accessibilityLabel={v().playing?"暂停":"播放"} onPress={toggle}
     style={{width:42,height:42,borderRadius:21,backgroundColor:"rgba(255,255,255,0.06)",alignItems:"center",justifyContent:"center"}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <Icon glyph="power" tint={"#F2F0E8"} size={18} fold={v().playing?1:0}/>
   </View>
   <View testID="mini-queue" role="button" accessible={true} focusable={true} accessibilityLabel={"播放队列，"+p.s.queueSize+" 首"} onPress={()=>action("open-queue","")}
     style={{width:42,height:42,borderRadius:21,alignItems:"center",justifyContent:"center"}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <Icon glyph="queue" tint={"#AEB4BC"} size={19}/>
   </View>
   <Canvas testID="mini-progress" style={{position:"absolute",left:18,right:18,bottom:0,height:2,pointerEvents:"none"}} draw={(c,b)=>{
      c.fillStyle="rgba(255,255,255,0.08)";c.fillRect(0,0,b.width,b.height);c.fillStyle=p.accent;c.fillRect(0,0,b.width*fraction(),b.height);
   }}/>
 </View>;
}

function PageScroll(p:{offsets:Map<string,number>;onClearCache:()=>void;onClearRecent:()=>void}){
 const s=computed(()=>readScreen());
 const r=computed(()=>s().route||"home");
 const col=()=>tint(s().theme||"sun");
 const meta=()=>sections[r()]||sections.home;
 const key=computed(()=>r()==="list"?"list:"+s().listID:r()==="result"?"result:"+s().filter+":"+s().query:r());
 let scroller:YNode|undefined;
 let visible="";
 effect(()=>{
    const next=key(), y=p.offsets.get(next)||0;
    visible="";
    const timer=setTimeout(()=>{
       if(y>0)scroller?.scrollTo({y,animated:false});
       visible=next;
    },25);
    return ()=>clearTimeout(timer);
 });
 return <Scroll ref={node=>{scroller=node;}} testID="page-scroll" style={{flex:1}} scrollEventThrottle={32}
   onScroll={e=>{if(!e.stale&&visible&&visible===key()){
      if(p.offsets.size>=48&&!p.offsets.has(visible))p.offsets.delete(p.offsets.keys().next().value||"");
      p.offsets.set(visible,Math.max(0,e.offset.y));
   }}} onScrollEnd={e=>{if(visible&&visible===key())p.offsets.set(visible,Math.max(0,e.offset.y));}}>
   {r()!=="home"&&<View style={{paddingHorizontal:20,paddingTop:14,paddingBottom:18,gap:4}}>
    <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:30,letterSpacing:.4,numberOfLines:2}}>{s().playlist||meta()[0]}</Text>
   </View>}
   {r()==="home"&&<View style={{height:6}}/>}
   <Body s={s()} accent={col()} onClearCache={p.onClearCache} onClearRecent={p.onClearRecent}/>
  </Scroll>;
}

function SearchPane(){
 const s=computed(()=>readScreen());
 return <SearchBox screen={s()} accent={tint(s().theme||"sun")}/>;
}

function Shell(p:{offsets:Map<string,number>;onClearCache:()=>void;onClearRecent:()=>void}){
 const s=computed(()=>readScreen());
 const r=computed(()=>s().route||"home");
 const searchPage=computed(()=>["search","result","empty"].includes(r()));
 const insets=safeAreaInsets();
 const kb=computed(()=>Math.max(0,keyboardHeight()));
 const col=()=>tint(s().theme||"sun");
 const meta=()=>sections[r()]||sections.home;
 return <View testID={"page-"+r()} style={{flex:1,backgroundColor:dark,paddingBottom:kb()}}>
  <View style={{...row,paddingTop:Math.max(12,insets().top+10),paddingBottom:8,marginHorizontal:20,gap:8}}>
   {r()==="home"?<Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:26,letterSpacing:.5}}>{meta()[0]}</Text>:
    <Text style={{color:col(),fontFamily:"monospace",fontSize:11,letterSpacing:2.4}}>{meta()[1]}</Text>}
   <Text style={{color:"#686E78",fontSize:10.5,letterSpacing:1.8,fontFamily:"monospace"}}>INTERLUDE</Text>
  </View>

  {searchPage()?<SearchPane/>:<PageScroll offsets={p.offsets} onClearCache={p.onClearCache} onClearRecent={p.onClearRecent}/>}

  {!!s().feedback&&!s().sheet&&<Feedback s={s()}/>}
  {kb()<=0&&<Mini s={s()} accent={col()}/>}
  {kb()<=0&&<View style={{...row,marginHorizontal:16,marginBottom:Math.max(12,insets().bottom+8),height:60,paddingHorizontal:6,borderRadius:30,backgroundColor:"rgba(18,22,27,0.94)",borderWidth:1,borderColor:"rgba(255,255,255,0.09)"}}>
   {tabs.map(([id,label])=>{const on=s().activeTab===id; return <View testID={"tab-"+id} role="tab" accessible={true} focusable={true}
    accessibilityLabel={label} accessibilityState={{selected:on}} onPress={()=>tab(id)}
    style={{flex:1,alignItems:"center",justifyContent:"center",height:46,borderRadius:23,backgroundColor:on?"rgba(123,181,183,0.14)":"transparent",gap:3}} pressedStyle={{opacity:.72}} focusVisibleStyle={{borderWidth:1,borderColor:col()}}>
    <Icon glyph={id} tint={on?col():"#747B84"} size={19}/>
    <Text style={{color:on?col():"#747B84",fontSize:10.5,fontWeight:on?"600":"500"}}>{label}</Text>
   </View>;})}
  </View>}
 </View>;
}

function App(){
 const screen=computed(()=>readScreen());
 const offsets=new Map<string,number>();
 const isPlayer=computed(()=>screen().route==="player");

 const sheetMounted=signal("");
 const sheetProgress=signal(0);
 let sheetTween:ReturnType<typeof Animated.tween>|null=null;
 effect(()=>{
  const next=screen().sheet||"";
  sheetTween?.stop();
  if(reduceMotion()){
   sheetMounted.set(next);
   sheetProgress.set(next?1:0);
   return;
  }
  if(next){
   const prev=untracked(sheetMounted);
   sheetMounted.set(next);
   const from=prev&&prev!==next?0.68:Math.max(0.08,untracked(sheetProgress));
   sheetProgress.set(from);
   const a=Animated.tween({from,toValue:1,duration:prev&&prev!==next?180:240,easing:"easeOut"},sheetProgress.set);
   sheetTween=a;
   return;
  }
  if(!untracked(sheetMounted))return;
  const a=Animated.tween({from:untracked(sheetProgress),toValue:0,duration:190,easing:"easeIn"},sheetProgress.set);
  sheetTween=a;
  a.finished.then((ok)=>{
   if(ok&&sheetTween===a&&!(untracked(()=>screen().sheet)||""))sheetMounted.set("");
  });
 });

 const confirmKind=signal<""|"cache"|"recent">("");
 const confirmMounted=signal<""|"cache"|"recent">("");
 const confirmProgress=signal(0);
 let confirmTween:ReturnType<typeof Animated.tween>|null=null;
 effect(()=>{
  const next=confirmKind();
  confirmTween?.stop();
  if(reduceMotion()){
   confirmMounted.set(next);
   confirmProgress.set(next?1:0);
   return;
  }
  if(next){
   confirmMounted.set(next);
   const from=Math.max(0.08,untracked(confirmProgress));
   confirmProgress.set(from);
   const a=Animated.tween({from,toValue:1,duration:200,easing:"easeOut"},confirmProgress.set);
   confirmTween=a;
   return;
  }
  if(!untracked(confirmMounted))return;
  const a=Animated.tween({from:untracked(confirmProgress),toValue:0,duration:160,easing:"easeIn"},confirmProgress.set);
  confirmTween=a;
  a.finished.then((ok)=>{
   if(ok&&confirmTween===a&&!untracked(confirmKind))confirmMounted.set("");
  });
 });
 cleanup(()=>{sheetTween?.stop();confirmTween?.stop();});

 const col=()=>tint(screen().theme||"sun");
 const activeSheet=()=>screen().sheet||"";
 return <View style={{flex:1,alignItems:"center",backgroundColor:dark}}>
  <View style={{flex:1,width:"100%",maxWidth:550}}>
   {isPlayer()?<NativePlayer theme={screen().theme||"sun"} family={inkFamily} hasFeedback={!!screen().feedback} leftHand={!!screen().leftHand}/>:
    <Shell offsets={offsets} onClearCache={()=>confirmKind.set("cache")} onClearRecent={()=>confirmKind.set("recent")}/>}
   {!!sheetMounted()&&<SheetOverlay s={screen()} kind={sheetMounted()} accent={col()} progress={sheetProgress()} open={activeSheet()===sheetMounted()}/>}
   {(isPlayer()||!!activeSheet())&&!!screen().feedback&&<Feedback s={screen()} floating={true}/>}
   {confirmMounted()==="cache"&&<ConfirmDialog
    idPrefix="cache"
    title="清空音频缓存"
    body={"确定要清空已缓存的 "+(screen().cacheCount||0)+" 首音频（共 "+(screen().cacheSize||"0 B")+"）吗？清空后再次播放需要重新联网加载。"}
    confirmLabel="确认清空"
    progress={confirmProgress()}
    open={confirmKind()==="cache"}
    onCancel={()=>confirmKind.set("")}
    onConfirm={()=>{confirmKind.set("");action("clear-cache","");}}
   />}
   {confirmMounted()==="recent"&&<ConfirmDialog
    idPrefix="recent"
    title="清空播放记录"
    body={"确定要清空全部 "+(screen().tracks?.length||0)+" 条最近播放记录吗？清空后可在提示栏中撤销。"}
    confirmLabel="确认清空"
    progress={confirmProgress()}
    open={confirmKind()==="recent"}
    onCancel={()=>confirmKind.set("")}
    onConfirm={()=>{confirmKind.set("");action("clear-recent","");}}
   />}
  </View>
 </View>;
}
mount(App);
