import { Canvas, Scroll, Text, View, computed, effect, mount, safeAreaInsets, signal } from "nsgo";
import { Input } from "nsgo/base";
import type { YNode } from "nsgo";
import { action, keyboardHeight, nav, readPlayback, readScreen, seek, submit, tab, toggle } from "interlude/full";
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
 lyrics:["歌词","LYRICS"], queue:["播放队列","UP NEXT"], source:["选择播放来源","SOURCES"],
 fallback:["已换源播放","NOW PLAYING"], blocked:["暂无可用来源","UNAVAILABLE"], song:["歌曲操作","TRACK"],
 add:["添加到歌单","ADD TO"], create:["新建歌单","NEW PLAYLIST"], settings:["设置","SETTINGS"],
 plugins:["播放来源","SOURCES"], login:["网易云授权","ACCOUNT"], local:["本地曲库","ON DEVICE"],
 import:["导入音乐","IMPORT"], cloud:["我的网易云歌单","CLOUD LIBRARY"], recommend:["推荐歌单","RECOMMENDED"],
 daily:["每日推荐","DAILY PICKS"], connection:["连接间奏服务","CONNECTION"],
};
const emptyCopy:Record<string,[string,string]>={
 "likes":["还没有喜欢的歌","在播放器里点亮爱心，歌曲就会留在这里。"],
 "recent":["还没有播放记录","听过的歌会按播放时间排列。"],
 "queue":["队列是空的","在歌曲的更多操作里，选择下一首播放或加入队尾。"],
 "list":["歌单里还没有歌","找到喜欢的歌后，点更多操作，添加到歌单。"],
 "cloud":["账号下还没有歌单","可以先听听推荐歌单。"],
 "recommend":["暂时没有推荐歌单","试试搜索歌名或歌手。"],
 "daily":["今天还没有推荐","试试搜索歌名或歌手。"],
 "local":["把音乐带在身边","从手机导入音乐，离线也能听。"],
 "add":["还没有本地歌单","创建歌单时会自动加入这首歌。"]
};
const tabs:[Glyph,string][]=[["home","首页"],["search","搜索"],["local","曲库"],["settings","设置"]];
function Field(p:{id:string;placeholder:string;value:string;set:(v:string)=>void;send?:()=>void;secret?:boolean;max?:number}){
 return <Input testID={p.id} value={p.value} placeholder={p.placeholder} accessibilityLabel={p.placeholder}
  onChange={({value})=>p.set(value)} onSubmit={({text})=>{p.set(text);p.send?.();}} maxLength={p.max||180} masked={p.secret}
  autoCorrect={false} autoCapitalize="none" autoFocus={p.id==="playlist-name"} returnKeyType="done"
  style={{color:paper,backgroundColor:card,paddingHorizontal:14,minHeight:50,borderRadius:14,borderWidth:1,borderColor:edge,fontSize:15}}/>;
}

function PlaylistForm(p:{accent:string}){
 const v=signal("");
 const create=()=>submit("create",v(),"");
 return <View style={{gap:10}}><Field id="playlist-name" placeholder="歌单名称" value={v()} set={v.set} send={create} max={30}/>
  <Btn id="create-playlist" label="创建歌单" shade={p.accent} strong={true} run={create}/></View>;
}
function Connection(p:{screen:nativeScreen;accent:string}){
 const url=signal(p.screen.server||""), code=signal("");
 return <View style={{gap:10}}>
  <Note text={p.screen.configured?"已保存服务连接。接入码不会显示在界面。":"仅连接你部署或信任的服务。接入码不是网易云密码。"}/>
  <Field id="gateway-url" placeholder="间奏服务的 HTTPS 地址" value={url()} set={url.set} max={250}/>
  <Field id="gateway-code" placeholder="服务接入码" value={code()} set={code.set} send={()=>{submit("connection",url(),code());code.set("");}} secret={true} max={128}/>
  <Btn label="保存服务连接" strong={true} shade={p.accent} run={()=>{submit("connection",url(),code());code.set("");}}/>
  {p.screen.configured&&<Btn label="移除服务连接" run={()=>action("clear-connection","")}/>}
 </View>;
}
function QRBlock(p:{value:string;synthetic?:boolean}){
 return <View style={{width:176,height:176,backgroundColor:paper,borderRadius:8,alignSelf:"center",overflow:"hidden"}}>
  <Canvas testID={p.synthetic?"demo-qr":"native-qr"} style={{flex:1}} draw={(c,b)=>{
   const [count,bits]=p.value.split(":");const n=Number(count)||21;
   const cell=Math.floor(Math.min(b.width,b.height)/(n+8)),x0=Math.floor((b.width-cell*n)/2),y0=Math.floor((b.height-cell*n)/2);
   c.fillStyle=p.synthetic?"#8a6152":"#101516";
   for(let y=0;y<n;y++)for(let x=0;x<n;x++){
    if(p.synthetic?((x*13+y*7+x*y)%17<8):bits?.[y*n+x]==="1")c.fillRect(x0+x*cell,y0+y*cell,cell,cell);
   }
   if(p.synthetic){c.clearRect(14,b.height/2-13,b.width-28,26);}
  }}/>
  {p.synthetic&&<View style={{position:"absolute",top:77,left:24,right:24,alignItems:"center",backgroundColor:paper}}>
    <Text style={{color:"#5b392e",fontSize:11,fontWeight:"bold"}}>演示码 · 不可实扫</Text>
  </View>}
 </View>;
}

function Auth(p:{screen:nativeScreen;accent:string}){
 const s=()=>p.screen, stage=()=>s().auth||"";
 const done=()=>stage()==="connected"||stage()==="demo-connected";
 const waiting=()=>["waiting","demo-waiting","demo-scanned"].includes(stage());
 const expired=()=>stage()==="expired"||stage()==="demo-expired";
 const ready=()=>!!s().demo||!!s().configured;
 return <View style={{gap:14}}>
  {!ready()&&<View style={{gap:12}}>
   <Note text="授权前需要连接已获批的间奏服务。听本地音乐不需要登录。"/>
   <Btn id="login-connect" label="先连接服务" strong={true} shade={p.accent} run={()=>nav("connection")}/>
   <Btn label="去听本地音乐" run={()=>tab("local")}/>
  </View>}
  {ready()&&!done()&&<View style={{gap:12}}>
   <Caption label={waiting()?stage()==="demo-scanned"?"确认授权":"扫码登录":"连接个人歌单"} end={s().demo?"离线演示":"网易云音乐"}/>
   <Text style={{color:ash,fontSize:14,lineHeight:21}}>{s().demo?"体验扫码登录流程，不会读取真实账号。":"用网易云音乐扫码并确认，在这里查看歌单和推荐。"}</Text>
   {expired()&&<Note text="授权码已过期，请重新获取。"/>}
   {stage()==="demo-waiting"&&<QRBlock value="" synthetic={true}/>}
   {!!s().qr&&!s().demo&&waiting()&&<QRBlock value={s().qr||""}/>}
   {s().busy&&<Note text="正在等待网易云响应…"/>}
   {!waiting()&&!s().busy&&<Btn id="auth-start" label={expired()?"刷新授权码":s().demo?"开始模拟扫码":"获取授权码"} strong={true} shade={p.accent} run={()=>action("auth-start","")}/>}
   {stage()==="demo-waiting"&&<Btn id="auth-scan" label="模拟已扫码" strong={true} shade={p.accent} run={()=>action("auth-scan","")}/>}
   {stage()==="demo-scanned"&&<Btn id="auth-approve" label="模拟同意授权" strong={true} shade={p.accent} run={()=>action("auth-approve","")}/>}
   {stage()==="waiting"&&!s().demo&&!s().busy&&<Btn label="我已授权，检查状态" strong={true} shade={p.accent} run={()=>action("auth-status","")}/>}
   {!!s().qr&&!s().demo&&waiting()&&<Btn label="在本机打开授权页" run={()=>action("auth-open","")}/>}
   {waiting()&&<Btn label="取消本次授权" flat={true} shade={p.accent} run={()=>action("auth-cancel","")}/>}
  </View>}
  {done()&&<View style={{gap:12}}>
    <Note text={"已连接 · "+(s().handle||"网易云音乐")}/>
    <Btn id="auth-playlists" label="打开我的网易云歌单" strong={true} shade={p.accent} run={()=>action("nav-account","cloud")}/>
    <Btn id="auth-logout" label="退出授权" run={()=>action("auth-logout","")}/>
  </View>}
 </View>;
}

function Lyrics(p:{accent:string}){
 const v=computed(()=>readPlayback());
 const parts=()=>v().lyrics||[];
 const active=computed(()=>Math.min(parts().length-1,Math.floor(v().position/Math.max(1,v().duration)*parts().length)));
 let pane:YNode|undefined;
 effect(()=>{const i=active();if(i>=0)pane?.scrollTo({y:Math.max(0,i*74-100),animated:true});});
 return <View style={{gap:14}}>
  <View style={{...row,borderBottomWidth:1,borderBottomColor:edge,paddingBottom:12}}>
   <Text style={{color:paper,fontSize:15.5,fontWeight:"700",numberOfLines:1}}>{v().track.title||"暂无曲目"}</Text>
   {!!v().track.artist&&<Text style={{color:ash,fontSize:12.5,numberOfLines:1}}>{v().track.artist}</Text>}
  </View>
  {!parts().length&&<View style={{gap:12}}><Note text="这首歌暂时没有歌词。"/><Btn label="回到播放器" run={()=>nav("player")}/></View>}
  {parts().length>0&&<Scroll ref={node=>{pane=node;}} hideIndicator={true} showsVerticalScrollIndicator={false} showsHorizontalScrollIndicator={false} style={{height:380}} contentStyle={{gap:6,paddingVertical:16}}>{parts().map((line,i)=><View testID={"lyric-"+i} role="button" focusable={true} accessibilityLabel={line} onPress={()=>seek(i/parts().length)}
   style={{minHeight:64,paddingVertical:10,paddingLeft:i===active()?14:2,borderLeftWidth:i===active()?3:0,borderLeftColor:p.accent,justifyContent:"center"}} pressedStyle={{opacity:.72}}>
   <Text style={{color:i===active()?"#F2F0E8":"rgba(232,230,223,0.28)",fontSize:i===active()?25:16,fontWeight:i===active()?"700":"500",lineHeight:i===active()?34:24}}>{line}</Text></View>)}</Scroll>}
 </View>;
}


function Settings(p:{s:nativeScreen;accent:string}){
 const general=()=>p.s.rows?.filter(x=>x.action!=="theme")||[];
 return <View style={{gap:12}}>
  <Caption label="单手操作" end={p.s.leftHand?"左手镜像":"默认右手"}/>
  <View style={{...row,gap:8,justifyContent:"flex-start"}}>
   <Btn id="hand-right" label="右手操作" shade={p.accent} on={!p.s.leftHand} run={()=>action("hand","right")}/>
   <Btn id="hand-left" label="左手镜像" shade={p.accent} on={!!p.s.leftHand} run={()=>action("hand","left")}/>
  </View>
  <Caption label="数据来源" end={p.s.demo?"不访问平台":p.s.configured?"已配置服务":"未连接"}/>
  <View style={{...row,gap:8,justifyContent:"flex-start"}}>
   <Btn id="mode-demo" label="离线演示" shade={p.accent} on={!!p.s.demo} run={()=>action("mode","demo")}/>
   <Btn id="mode-live" label="在线服务" shade={p.accent} on={!p.s.demo} run={()=>action("mode","live")}/>
  </View>
  <View>{general().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>
  <Caption label="外观" end="固定单主题"/>
  <Note text="当前界面已固定为「雾窗地平」沉浸单主题，色调会随曲目情绪细微呼吸变化。"/>
 </View>;
}
function ImportFiles(p:{s:nativeScreen;accent:string}){
 const more=signal(!!p.s.confirmed);
 return <View style={{gap:12}}>
  <Caption label="从手机导入"/>
  <Text style={{color:ash,fontSize:14,lineHeight:22}}>支持 MP3、M4A、WAV 和 FLAC。间奏只保存副本，不修改原文件。</Text>
  {p.s.busy?<Note text="正在导入，请稍候…"/>:<Btn id="import-audio" label="选择音频文件" strong={true} shade={p.accent} run={()=>action("import-audio","")}/>}
  {!p.s.busy&&<Btn id="video-options" label={more()?"收起视频选项":"从本地视频提取音轨"} shade={p.accent} flat={true} run={()=>{
    if(more()&&p.s.confirmed)action("import-confirm","");more.set(!more());
  }}/>}
  {more()&&!p.s.busy&&<View style={{gap:10}}>
   <Note text="支持 MP4、MOV 中的 AAC 音轨。请选择自己拥有或获准处理的视频。"/>
   <Btn id="import-consent" label={p.s.confirmed?"已确认有权处理视频":"确认有权处理所选视频"} on={!!p.s.confirmed} shade={p.accent} run={()=>action("import-confirm","")}/>
   {!!p.s.confirmed&&<Btn id="import-video" label="选择视频并提取" strong={true} shade={p.accent} run={()=>action("import-video","")}/>}
  </View>}
 </View>;
}
function Body(p:{s:nativeScreen;accent:string}){
 const s=()=>p.s;
 const route=computed(()=>s().route||"home");
 const searchPage=computed(()=>["search","result","empty"].includes(route()));
 const records=()=>s().tracks||[];
 const entries=()=>s().rows||[];
 const empty=()=>emptyCopy[route()];
 const readOnly=()=>["song","source","blocked","fallback"].includes(route());
 const vacant=()=>!!empty()&&!records().length&&!s().busy&&!s().problem&&(route()==="local"||entries().every(d=>d.action==="account-reload"));
 const player=computed(()=>readPlayback().track);
 return <View style={{paddingHorizontal:20,paddingBottom:24,gap:12}}>
  {!!s().problem&&<Note text={s().problem} kind="error"/>}
  {!!s().notice&&<Note text={s().notice}/>}
  {route()==="home"&&<Home s={s()} accent={p.accent}/>}
  {route()==="create"&&<PlaylistForm accent={p.accent}/>}
  {route()==="connection"&&<Connection screen={s()} accent={p.accent}/>}
  {route()==="login"&&<Auth screen={s()} accent={p.accent}/>}
  {route()==="lyrics"&&<Lyrics accent={p.accent}/>}
  {route()==="settings"&&<Settings s={s()} accent={p.accent}/>}
  {route()==="import"&&<ImportFiles s={s()} accent={p.accent}/>}
  {route()==="plugins"&&<Note text="关闭来源后，搜索和换源都会隐藏它。本地音乐不受影响。"/>}
  {route()==="queue"&&<View style={{gap:5}}>
    <Caption label={s().queueSize+" 首"} end={s().queueSize>1?"点歌切换 · 叉号移除":""}/>
    <Text style={{color:p.accent,fontSize:14,numberOfLines:1}}>{s().nextTitle?"下一首 · "+s().nextTitle:"没有其他待播歌曲"}</Text>
  </View>}
  {readOnly()&&records().length>0&&<Track data={records()[0]} index={0} current={records()[0].id===s().current} readOnly={true} accent={p.accent}/>}
  {route()==="source"&&s().demo&&<Text style={{color:ash,fontSize:13,lineHeight:20}}>选择可用来源试听。演示使用内置原创音频。</Text>}
  {route()==="blocked"&&<View style={{gap:10}}>
    <Note text="当前来源未提供可播放的音频。可以检查已关闭的来源，或换一个版本。"/>
    <Btn id="blocked-plugins" label="管理播放来源" run={()=>nav("plugins")}/>
    <Btn id="blocked-retry" label="重新检查来源" shade={p.accent} flat={true} run={()=>action("retry-source","")}/>
  </View>}
  {route()==="fallback"&&<Note text={(player().note||"已切换来源")+"。使用内置原创音频，不是平台音轨。"}/>}
  {route()==="add"&&<Btn id="add-create" label="新建本地歌单" strong={true} shade={p.accent} run={()=>nav("create")}/>}
  {route()==="recent"&&records().length>0&&<View style={row}>
    <Text style={{color:ash,fontSize:13}}>{records().length+" 首"}</Text>
    <Btn id="clear-history" label="清空播放记录" flat={true} shade={p.accent} run={()=>action("clear-recent","")}/>
  </View>}
  {vacant()&&<View testID="empty-state" style={{gap:9,paddingVertical:13}}>
   <Text style={{fontSize:19,color:paper,fontWeight:"600"}}>{empty()[0]}</Text>
   <Text style={{fontSize:14,color:ash,lineHeight:22}}>{empty()[1]}</Text>
   {!["add","local"].includes(route())&&<Btn id="find-music" label={route()==="cloud"?"浏览推荐歌单":"去找歌"} shade={p.accent} strong={true}
      run={()=>route()==="cloud"?action("nav-account","recommend"):nav("search")}/>}
  </View>}
  {entries().length>0&&!["settings","home"].includes(route())&&<View>
   {entries().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}
  </View>}
  {records().length>0&&!readOnly()&&!searchPage()&&<View>
   {records().map((t,i)=><Track data={t} index={i} current={t.id===s().current} queue={route()==="queue"} accent={p.accent}/>)}
  </View>}
  {s().busy&&!searchPage()&&!["login","import"].includes(route())&&<Note text="正在读取歌单…"/>}
 </View>;
}

function Feedback(p:{s:nativeScreen;player?:boolean}){
 const accent=()=>tint(p.s.theme||"sun");
 const insets=safeAreaInsets();
 return <View testID="feedback" accessibilityLiveRegion="polite"
   style={{...row,gap:8,borderRadius:18,paddingLeft:16,paddingRight:8,backgroundColor:"rgba(22,28,35,0.95)",borderColor:"rgba(255,255,255,0.12)",borderWidth:1,minHeight:50,
    ...(p.player?{position:"absolute" as const,left:22,right:22,top:Math.max(44,insets().top+10)}:{marginHorizontal:16,marginBottom:8})}}>
   <Text style={{color:paper,fontSize:13.5,flex:1,numberOfLines:2}}>{p.s.feedback}</Text>
   {p.s.canUndo?<Btn id="undo" label="撤销" flat={true} shade={accent()} run={()=>action("undo","")}/>:
    <Btn id="dismiss-feedback" label="知道了" flat={true} shade={accent()} run={()=>action("dismiss","")}/>}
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
   <View testID="mini-queue" role="button" accessible={true} focusable={true} accessibilityLabel={"播放队列，"+p.s.queueSize+" 首"} onPress={()=>nav("queue")}
     style={{width:42,height:42,borderRadius:21,alignItems:"center",justifyContent:"center"}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <Icon glyph="queue" tint={"#AEB4BC"} size={19}/>
   </View>
   <Canvas testID="mini-progress" style={{position:"absolute",left:18,right:18,bottom:0,height:2,pointerEvents:"none"}} draw={(c,b)=>{
      c.fillStyle="rgba(255,255,255,0.08)";c.fillRect(0,0,b.width,b.height);c.fillStyle=p.accent;c.fillRect(0,0,b.width*fraction(),b.height);
   }}/>
 </View>;
}
function PageScroll(p:{offsets:Map<string,number>}){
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
 return <Scroll ref={node=>{scroller=node;}} testID="page-scroll" hideIndicator={true} showsVerticalScrollIndicator={false} showsHorizontalScrollIndicator={false} style={{flex:1}} scrollEventThrottle={32}
   onScroll={e=>{if(!e.stale&&visible&&visible===key()){
      if(p.offsets.size>=48&&!p.offsets.has(visible))p.offsets.delete(p.offsets.keys().next().value||"");
      p.offsets.set(visible,Math.max(0,e.offset.y));
   }}} onScrollEnd={e=>{if(visible&&visible===key())p.offsets.set(visible,Math.max(0,e.offset.y));}}>
   {r()!=="home"&&<View style={{paddingHorizontal:20,paddingTop:14,paddingBottom:18,gap:4}}>
    <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:30,letterSpacing:.4,numberOfLines:2}}>{s().playlist||meta()[0]}</Text>
   </View>}
   {r()==="home"&&<View style={{height:6}}/>}
   <Body s={s()} accent={col()}/>
  </Scroll>;
}
function SearchPane(){
 const s=computed(()=>readScreen());
 return <SearchBox screen={s()} accent={tint(s().theme||"sun")}/>;
}
function Shell(p:{offsets:Map<string,number>}){
 const s=computed(()=>readScreen());
 const r=computed(()=>s().route||"home");
 const searchPage=computed(()=>["search","result","empty"].includes(r()));
 const insets=safeAreaInsets();
 const kb=computed(()=>Math.max(0,keyboardHeight()));
 const col=()=>tint(s().theme||"sun");
 const meta=()=>sections[r()]||sections.home;
 return <View testID={"page-"+r()} style={{flex:1,backgroundColor:dark,paddingBottom:kb()}}>
  {/* Zero-reach top viewing header with status-bar safe area inset */}
  <View style={{...row,paddingTop:Math.max(12,insets().top+10),paddingBottom:8,marginHorizontal:20,gap:8}}>
   {r()==="home"?<Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:26,letterSpacing:.5}}>{meta()[0]}</Text>:
    <Text style={{color:col(),fontFamily:"monospace",fontSize:11,letterSpacing:2.4}}>{meta()[1]}</Text>}
   <Text style={{color:"#686E78",fontSize:10.5,letterSpacing:1.8,fontFamily:"monospace"}}>INTERLUDE</Text>
  </View>

  {searchPage()?<SearchPane/>:<PageScroll offsets={p.offsets}/>}

  {!!s().feedback&&<Feedback s={s()}/>}
  {kb()<=0&&<Mini s={s()} accent={col()}/>}
  {/* Floating Liquid-Glass Pill Navigation Dock (hidden while soft keyboard is open) */}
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
 return <View style={{flex:1,alignItems:"center",backgroundColor:dark}}>
  <View style={{flex:1,width:"100%",maxWidth:550}}>
   {isPlayer()?<NativePlayer theme={screen().theme||"sun"} family={inkFamily} hasFeedback={!!screen().feedback} leftHand={!!screen().leftHand}/>:<Shell offsets={offsets}/>}
   {screen().route==="player"&&!!screen().feedback&&<Feedback s={screen()} player={true}/>}
  </View>
 </View>;
}
mount(App);
