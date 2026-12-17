import { Canvas, Scroll, Text, View, computed, effect, mount, signal } from "nsgo";
import { Input } from "nsgo/base";
import type { YNode } from "nsgo";
import { action, back, nav, readPlayback, readScreen, seek, submit, tab, toggle } from "interlude/full";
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
  style={{color:paper,backgroundColor:card,paddingHorizontal:12,minHeight:50,borderRadius:12,borderWidth:1,borderColor:edge,fontSize:15}}/>;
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
 effect(()=>{const i=active();if(i>=0)pane?.scrollTo({y:Math.max(0,i*74-55),animated:true});});
 return <View style={{gap:12}}>
  <Note text={v().track.title||"暂无曲目"}/>
  {!parts().length&&<View style={{gap:12}}><Note text="这首歌暂时没有歌词。"/><Btn label="回到播放器" run={()=>nav("player")}/></View>}
  {parts().length>0&&<Text style={{fontSize:12,color:ash}}>轻点任意一句，跳到对应位置</Text>}
  {parts().length>0&&<Scroll ref={node=>{pane=node;}} style={{height:199}} contentStyle={{gap:8}}>{parts().map((line,i)=><View testID={"lyric-"+i} role="button" focusable={true} accessibilityLabel={line} onPress={()=>seek(i/parts().length)}
   style={{backgroundColor:i===active()?card:dark,minHeight:66,padding:12,borderRadius:7,justifyContent:"center"}}>
   <Text style={{color:i===active()?p.accent:ash,fontSize:i===active()?20:15}}>{line}</Text></View>)}</Scroll>}
 </View>;
}


function Settings(p:{s:nativeScreen;accent:string}){
 const general=()=>p.s.rows?.filter(x=>x.action!=="theme")||[];
 const themes=()=>p.s.rows?.filter(x=>x.action==="theme")||[];
 return <View style={{gap:12}}>
  <Caption label="数据来源" end={p.s.demo?"不访问平台":p.s.configured?"已配置服务":"未连接"}/>
  <View style={{...row,gap:8,justifyContent:"flex-start"}}>
   <Btn id="mode-demo" label="离线演示" shade={p.accent} on={!!p.s.demo} run={()=>action("mode","demo")}/>
   <Btn id="mode-live" label="在线服务" shade={p.accent} on={!p.s.demo} run={()=>action("mode","live")}/>
  </View>
  <View>{general().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>
  <Caption label="播放主题" end={p.s.random?"每次启动随机":"点击即可固定"}/>
  <View style={{...row,flexWrap:"wrap",gap:8,justifyContent:"flex-start"}}>
    {themes().map(t=><Btn id={"row-"+t.id} label={t.label||""} on={!!t.on} shade={tint(t.id||"sun")} run={()=>action("theme",t.id||"")}/>)}
  </View>
  <Btn id="theme-random" label={p.s.random?"下次启动随机 · 换一款预览":"每次启动随机选择"} shade={p.accent} on={!!p.s.random} run={()=>action("random","")}/>
  <Text style={{color:ash,fontSize:12,lineHeight:19}}>主题只改变画面与手势，不会打断正在播放的歌曲。</Text>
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
  {searchPage()&&<SearchBox screen={s()} accent={p.accent}/>}
  {!searchPage()&&!!s().problem&&<Note text={s().problem} kind="error"/>}
  {!searchPage()&&!!s().notice&&<Note text={s().notice}/>}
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
 return <View testID="feedback" accessibilityLiveRegion="polite"
   style={{...row,gap:8,borderRadius:14,paddingLeft:14,paddingRight:6,backgroundColor:"#2a3a3a",borderColor:"#4b605c",borderWidth:1,minHeight:51,
    ...(p.player?{position:"absolute" as const,left:72,right:72,top:"3.5%" as const}:{marginHorizontal:13,marginBottom:6})}}>
   <Text style={{color:paper,fontSize:14,flex:1,numberOfLines:2}}>{p.s.feedback}</Text>
   {p.s.canUndo?<Btn id="undo" label="撤销" flat={true} shade={accent()} run={()=>action("undo","")}/>:
    <Btn id="dismiss-feedback" label="知道了" flat={true} shade={accent()} run={()=>action("dismiss","")}/>}
 </View>;
}
function Mini(p:{s:nativeScreen;accent:string}){
 const v=computed(()=>readPlayback());
 const fraction=computed(()=>v().duration>0?Math.min(1,Math.max(0,v().position/v().duration)):0);
 return <View style={{...row,marginHorizontal:13,paddingHorizontal:10,minHeight:62,backgroundColor:card,borderRadius:15,overflow:"hidden",gap:2}}>
   <View testID="mini-open" role="button" accessible={true} focusable={true} accessibilityLabel={"打开播放器："+v().track.title} onPress={()=>nav("player")}
    style={{...row,justifyContent:"flex-start",flex:1,minHeight:54,gap:11}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <View style={{backgroundColor:edge,width:38,height:38,borderRadius:11,justifyContent:"center",alignItems:"center"}}>
     <Icon glyph={v().playing?"sound":"album"} tint={p.accent} size={23}/>
    </View>
    <View style={{flex:1,gap:4}}>
     <Text style={{color:paper,fontSize:15,fontWeight:"600",numberOfLines:1}}>{v().track.title||"暂无曲目"}</Text>
     <Text style={{color:ash,fontSize:11,numberOfLines:1}}>{v().problem?"播放失败 · 点开重试":[v().playing?"播放中":"已暂停",v().track.artist].filter(Boolean).join(" · ")}</Text>
    </View>
   </View>
   <View testID="mini-toggle" role="button" accessible={true} focusable={true} accessibilityLabel={v().playing?"暂停":"播放"} onPress={toggle}
     style={{width:46,height:48,alignItems:"center",justifyContent:"center"}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <Icon glyph="power" tint={p.accent} size={22} fold={v().playing?1:0}/>
   </View>
   <View testID="mini-queue" role="button" accessible={true} focusable={true} accessibilityLabel={"播放队列，"+p.s.queueSize+" 首"} onPress={()=>nav("queue")}
     style={{width:44,height:48,alignItems:"center",justifyContent:"center"}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
    <Icon glyph="queue" tint={paper} size={22}/>
   </View>
   <Canvas testID="mini-progress" style={{position:"absolute",left:13,right:13,bottom:0,height:2,pointerEvents:"none"}} draw={(c,b)=>{
      c.fillStyle=edge;c.fillRect(0,0,b.width,b.height);c.fillStyle=p.accent;c.fillRect(0,0,b.width*fraction(),b.height);
   }}/>
 </View>;
}
function Shell(p:{s:nativeScreen;offsets:Map<string,number>}){
 const r=computed(()=>p.s.route||"home");
 const col=()=>tint(p.s.theme||"sun");
 const meta=()=>sections[r()]||sections.home;
 const key=computed(()=>r()==="list"?"list:"+p.s.listID:r()==="result"?"result:"+p.s.filter+":"+p.s.query:r());
 let scroller:YNode|undefined;
 let visible="";
 // Offsets belong to the parent App so unmounting the shell for a full-screen
 // player cannot erase them. Do not scroll on likes, playback or status events.
 effect(()=>{
    const next=key(), y=p.offsets.get(next)||0;
    visible="";
    const timer=setTimeout(()=>{
       scroller?.scrollTo({y,animated:false});
       visible=next;
    },25);
    return ()=>clearTimeout(timer);
 });
 return <View testID={"page-"+r()} style={{flex:1,backgroundColor:dark}}>
  <View style={{...row,minHeight:53,marginHorizontal:19,gap:8}}>
   {!!p.s.canBack?<View testID="back" role="button" accessible={true} focusable={true} accessibilityLabel="返回上一页" onPress={back}
    style={{...row,minHeight:46,gap:2,paddingRight:12}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:col()}}>
    <Icon glyph="left" size={20} tint={col()}/><Text style={{color:col(),fontSize:14}}>返回</Text>
   </View>:<Text style={{color:col(),fontFamily:"monospace",fontSize:12,letterSpacing:2.7}}>INTERLUDE</Text>}
   {r()==="home"?<View testID="home-commands" role="button" accessible={true} focusable={true} accessibilityLabel="打开指令面板"
      onPress={()=>action("commands","")} style={{...row,minHeight:46,gap:8}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderWidth:1,borderColor:col()}}>
       <Text style={{color:ash,fontSize:13}}>/ 指令</Text>
    </View>:<Text style={{color:ash,fontSize:11,letterSpacing:1.4,fontFamily:"monospace"}}>{meta()[1]}</Text>}
  </View>
  <Scroll ref={node=>{scroller=node;}} testID="page-scroll" style={{flex:1}} scrollEventThrottle={32}
   onScroll={e=>{if(!e.stale&&visible&&visible===key()){
      if(p.offsets.size>=48&&!p.offsets.has(visible))p.offsets.delete(p.offsets.keys().next().value||"");
      p.offsets.set(visible,Math.max(0,e.offset.y));
   }}} onScrollEnd={e=>{if(visible&&visible===key())p.offsets.set(visible,Math.max(0,e.offset.y));}}>
   <View style={{paddingHorizontal:20,paddingTop:2,paddingBottom:16,gap:5}}>
    <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:paper,fontSize:r()==="home"?36:30,numberOfLines:2}}>{p.s.playlist||meta()[0]}</Text>
   </View>
   <Body s={p.s} accent={col()}/>
  </Scroll>
  {!!p.s.feedback&&<Feedback s={p.s}/>}
  <Mini s={p.s} accent={col()}/>
  <View style={{...row,minHeight:61,paddingHorizontal:12,paddingTop:4,paddingBottom:4}}>
   {tabs.map(([id,label])=><View testID={"tab-"+id} role="tab" accessible={true} focusable={true}
    accessibilityLabel={label} accessibilityState={{selected:p.s.activeTab===id}} onPress={()=>tab(id)}
    style={{flex:1,alignItems:"center",justifyContent:"center",minHeight:51,gap:4}} pressedStyle={{opacity:.72}} focusVisibleStyle={{borderWidth:1,borderColor:col()}}>
    <Icon glyph={id} tint={p.s.activeTab===id?col():ash} size={21}/>
    <Text style={{color:p.s.activeTab===id?col():ash,fontSize:11,fontWeight:p.s.activeTab===id?"600":"400"}}>{label}</Text>
   </View>)}
  </View>
 </View>;
}
function App(){
 const screen=computed(()=>readScreen());
 const offsets=new Map<string,number>();
 const isPlayer=computed(()=>screen().route==="player");
 return <View style={{flex:1,alignItems:"center",backgroundColor:dark}}>
  <View style={{flex:1,width:"100%",maxWidth:550}}>
   {isPlayer()?<NativePlayer theme={screen().theme||"sun"} family={inkFamily} hasFeedback={!!screen().feedback}/>:<Shell s={screen()} offsets={offsets}/>}
   {screen().route==="player"&&!!screen().feedback&&<Feedback s={screen()} player={true}/>}
  </View>
 </View>;
}
mount(App);
