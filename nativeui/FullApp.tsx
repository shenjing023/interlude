import { Canvas, Scroll, Text, View, computed, effect, mount, signal } from "nsgo";
import { Input } from "nsgo/base";
import type { ViewStyle, YNode } from "nsgo";
import { action, back, nav, readPlayback, readScreen, seek, submit, tab, toggle } from "interlude/full";
import type { nativeScreen, nativeTrack, nativeRow } from "interlude/full";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { Icon } from "./icons";
import { paintTheme, themeMeta, artTitle } from "./themes";
import { NativePlayer } from "./NativePlayer";

const dark="#101718", card="#192325", edge="#303d3b", paper="#fff3db", ash="#b3bab0";
const row:ViewStyle={flexDirection:"row",alignItems:"center",justifyContent:"space-between"};
const sections:Record<string,[string,string,string]> = {
 home:["间奏","INTERLUDE",""], list:["歌单详情","PLAYLIST",""], likes:["我喜欢的音乐","LIKES","还没有收藏。喜欢的歌会留在这里。"],
 recent:["最近播放","HISTORY","还没有最近播放。"], search:["搜索","SEARCH","输入歌曲名或歌手名。"], result:["搜索结果","RESULTS","没有可显示的结果。"],
 empty:["没找到这首歌","NO MATCH","换个歌名、歌手，或试试其他来源。"], lyrics:["滚动歌词","LYRICS","没有可用歌词。"], queue:["播放队列","UP NEXT","队列是空的。"],
 source:["选择播放来源","SOURCES",""], fallback:["备用来源播放","ALTERNATE",""], blocked:["暂无可用来源","UNAVAILABLE",""],
 song:["歌曲操作","TRACK",""], add:["添加到歌单","ADD TO","还没有本地歌单。"], create:["新建歌单","NEW PLAYLIST",""],
 settings:["设置","SETTINGS",""], plugins:["播放来源","PLUGINS",""], login:["网易云授权","ACCOUNT",""], local:["本地曲库","ON DEVICE","还没有导入曲目。"],
 import:["导入音频","IMPORT",""], cloud:["我的网易云歌单","CLOUD LIBRARY","没有可显示的个人歌单。"],
 recommend:["推荐歌单","RECOMMENDED","暂时没有推荐歌单。"], daily:["每日推荐","DAILY PICKS","暂时没有每日推荐。"],
 connection:["连接间奏服务","CONNECTION",""],
};
const tabs=[["home","⌂","首页"],["search","⌕","搜索"],["local","≡","曲库"],["settings","◎","设置"]];
const filters=[["all","全部"],["netease","网易云"],["bilibili","B 站"],["youtube","YouTube"]];

function Btn(p:{id?:string;label:string;run:()=>void;strong?:boolean;on?:boolean;shade?:string}){
 const pick=()=>p.shade||"#f3b88a";
 return <View testID={p.id} role="button" accessible={true} focusable={true} accessibilityLabel={p.label} onPress={p.run}
   pressedStyle={{opacity:.72}} focusVisibleStyle={{borderColor:pick(),borderWidth:1}}
   style={{paddingHorizontal:13,minHeight:44,backgroundColor:p.strong?pick():p.on?edge:card,borderColor:p.on?pick():edge,
    borderWidth:1,borderRadius:8,justifyContent:"center",alignItems:"center"}}>
    <Text style={{color:p.strong?dark:paper,fontSize:13,fontWeight:"600"}}>{p.label}</Text>
 </View>;
}
function Note(p:{text?:string;kind?:string}){
 return <View style={{paddingVertical:11,paddingHorizontal:13,backgroundColor:p.kind==="error"?"#462e2b":card,borderRadius:8}}>
  <Text role={p.kind==="error"?"alert":undefined} style={{color:p.kind==="error"?"#ffd3c4":ash,fontSize:13,lineHeight:20}}>{p.text}</Text>
 </View>;
}
function Row(p:{data:nativeRow;index:number;accent:string}){
 const d=()=>p.data;
 return <View testID={"row-"+(d().id||p.index)} role="button" accessible={true} focusable={true}
   accessibilityLabel={d().label||""} onPress={()=>action(d().action||"",d().id||"")}
   pressedStyle={{backgroundColor:edge}} style={{...row,minHeight:58,gap:12,paddingVertical:9,borderBottomWidth:1,borderBottomColor:edge}}>
   <View style={{flex:1,gap:4,paddingLeft:3}}>
    <Text style={{color:paper,fontWeight:"600",fontSize:15}}>{d().label}</Text>
    {!!d().note&&<Text style={{fontSize:11,color:ash,numberOfLines:2}}>{d().note}</Text>}
   </View>
   <Text style={{fontSize:13,color:p.accent,paddingRight:5}}>{d().on?"●":"›"}</Text>
 </View>;
}
function time(sec:number){
 const n=Math.max(0,Math.floor(sec||0));
 return String(Math.floor(n/60)).padStart(2,"0")+":"+String(n%60).padStart(2,"0");
}
function Track(p:{data:nativeTrack;index:number;queue?:boolean;readOnly?:boolean;accent:string}){
 const d=()=>p.data, id=()=>d().id||"";
 return <View style={{...row,gap:8,minHeight:56,borderBottomWidth:1,borderBottomColor:edge}}>
  <View testID={"track-"+id()} role={p.readOnly?"text":"button"} accessible={true} focusable={!p.readOnly}
   accessibilityLabel={(d().title||"")+"，"+(d().artist||"")} onPress={()=>{if(!p.readOnly)action("play",id());}}
   style={{...row,justifyContent:"flex-start",flex:1,minHeight:54,gap:10}} pressedStyle={{backgroundColor:card}}>
   <Text style={{width:22,color:p.accent,fontFamily:"monospace",fontSize:10}}>{String(p.index+1).padStart(2,"0")}</Text>
   <View style={{flex:1,gap:4}}>
    <Text style={{color:paper,fontSize:14,numberOfLines:1}}>{d().title}</Text>
    <Text style={{color:ash,fontSize:10,numberOfLines:1}}>{[d().artist,d().note].filter(Boolean).join(" · ")}</Text>
   </View>
   {!!d().seconds&&<Text style={{fontSize:10,color:ash,fontFamily:"monospace"}}>{time(d().seconds)}</Text>}
  </View>
  {!p.readOnly&&<View testID={(p.queue?"drop-":"more-")+id()} role="button" accessible={true} focusable={true}
   accessibilityLabel={p.queue?"从队列移除":"更多歌曲操作"} onPress={()=>action(p.queue?"dequeue":"song",id())}
   style={{width:45,height:46,alignItems:"center",justifyContent:"center"}} pressedStyle={{backgroundColor:edge}}>
   <Text style={{color:p.accent,fontSize:18}}>{p.queue?"×":"⋯"}</Text>
  </View>}
 </View>;
}
function Field(p:{id:string;placeholder:string;value:string;set:(v:string)=>void;send?:()=>void;secret?:boolean;max?:number}){
 return <Input testID={p.id} value={p.value} placeholder={p.placeholder} accessibilityLabel={p.placeholder}
  onChange={({value})=>p.set(value)} onSubmit={()=>p.send?.()} maxLength={p.max||180} masked={p.secret}
  autoCorrect={false} returnKeyType={p.id==="search-input"?"search":"done"}
  style={{color:paper,backgroundColor:card,paddingHorizontal:12,minHeight:47,borderRadius:7,borderWidth:1,borderColor:edge,fontSize:15}}/>;
}
function Hero(p:{styleKey:string;accent:string}){
 const k=()=>p.styleKey;
 return <View testID="home-hero" role="button" accessible={true} focusable={true}
  onPress={()=>action("list","samples")} accessibilityLabel={"打开歌单："+artTitle[k()]}
  style={{height:165,borderRadius:10,overflow:"hidden",backgroundColor:themeMeta[k()]?.bg||dark,justifyContent:"flex-end"}}>
  <Canvas style={{position:"absolute",left:0,right:0,bottom:0,top:0,pointerEvents:"none"}} draw={(c,b)=>{
    const z=Math.max(b.width/360,b.height/300); c.translate((b.width-360*z)/2,b.height/2-215*z);c.scale(z,z);paintTheme(c,k(),.42,0,0);
    c.setTransform(1,0,0,1,0,0);
    const g=c.createLinearGradient(0,0,0,b.height);g.addColorStop(0,"#08121305");g.addColorStop(1,"#081213e6");c.fillStyle=g;c.fillRect(0,0,b.width,b.height);
  }}/>
  <View style={{paddingHorizontal:14,paddingBottom:13,gap:4}}>
   <Text style={{color:p.accent,fontFamily:"monospace",letterSpacing:2,fontSize:10}}>{"01 / "+(themeMeta[k()]?.label||"")}</Text>
   <Text style={{fontFamily:inkFamily,color:paper,fontSize:27}}>{artTitle[k()]||"间奏"}</Text>
  </View>
 </View>;
}

function SearchBox(p:{screen:nativeScreen;accent:string}){
 const text=signal(p.screen.query||"");
 const filter=signal(p.screen.filter||"all");
 const go=()=>submit("search",text(),filter());
 return <View style={{gap:8}}>
  <Field id="search-input" placeholder="歌曲名或歌手" value={text()} set={text.set} send={go} max={100}/>
  <View style={{...row,gap:5,flexWrap:"wrap",justifyContent:"flex-start"}}>
   {filters.map(([id,label])=><Btn id={"filter-"+id} label={label} on={filter()===id} shade={p.accent} run={()=>{
      filter.set(id); if(p.screen.route!=="search"&&text().trim())go();
   }}/>)}
  </View>
  <Btn id="submit-search" label="搜索" strong={true} shade={p.accent} run={go}/>
  {p.screen.route==="search"&&p.screen.demo&&<View style={{...row,gap:6,justifyContent:"flex-start",flexWrap:"wrap"}}>
    {["晚潮来信","小岛失眠","日落之前"].map(q=><Btn id={"example-"+q} label={q} run={()=>{text.set(q);go();}}/>)}
  </View>}
  {!p.screen.demo&&p.screen.filter==="bilibili"&&p.screen.route!=="search"&&<Btn label="打开 B 站官方搜索（外部）" run={()=>action("official-search","bilibili")}/>}
 </View>;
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
  <Note text={p.screen.configured?"已保存服务连接。接入码不会显示在界面。":"输入你部署或信任的间奏服务，不在 APK 中内置任何平台凭证。"}/>
  <Field id="gateway-url" placeholder="间奏服务的 HTTPS 地址" value={url()} set={url.set} max={250}/>
  <Field id="gateway-code" placeholder="服务接入码" value={code()} set={code.set} secret={true} max={128}/>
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
 return <View style={{gap:10}}>
  <Note text={s().demo?"这里演示扫码与同意流程，不登录真实账号，也不访问平台。":"用网易云音乐扫码确认。正式授权需要已获批的间奏服务。"} />
  {!!s().handle&&done()&&<Note text={"已连接 · "+s().handle}/>}
  {["demo-waiting","demo-scanned"].includes(stage())&&<QRBlock value="" synthetic={true}/>}
  {!!s().qr&&!s().demo&&<QRBlock value={s().qr||""}/>}
  {s().busy&&<Note text="正在等待网易云响应…"/>}
  {!done()&&!s().busy&&<Btn id="auth-start" label={stage()==="demo-expired"||stage()==="expired"?"刷新授权码":"获取授权码"} strong={true} shade={p.accent} run={()=>action("auth-start","")}/>}
  {stage()==="demo-waiting"&&<Btn id="auth-scan" label="模拟已扫码" run={()=>action("auth-scan","")}/>}
  {stage()==="demo-scanned"&&<Btn id="auth-approve" label="模拟同意授权" run={()=>action("auth-approve","")}/>}
  {!!s().qr&&!s().demo&&<Btn label="在本机打开授权页" run={()=>action("auth-open","")}/>}
  {stage()==="waiting"&&!s().demo&&<Btn label="我已授权，检查状态" run={()=>action("auth-status","")}/>}
  {(stage()==="waiting"||stage()==="demo-waiting"||stage()==="demo-scanned")&&<Btn label="取消这次授权" run={()=>action("auth-cancel","")}/>}
  {done()&&<Btn id="auth-logout" label="退出授权" run={()=>action("auth-logout","")}/>}
  {done()&&<Btn id="auth-playlists" label="打开我的网易云歌单" strong={true} shade={p.accent} run={()=>action("nav-account","cloud")}/>}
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
  {!parts().length&&<Note text="这首歌没有歌词。你仍然可以继续听歌。"/>}
  {parts().length>0&&<Scroll ref={node=>{pane=node;}} style={{height:199}} contentStyle={{gap:8}}>{parts().map((line,i)=><View testID={"lyric-"+i} role="button" focusable={true} accessibilityLabel={line} onPress={()=>seek(i/parts().length)}
   style={{backgroundColor:i===active()?card:dark,minHeight:66,padding:12,borderRadius:7,justifyContent:"center"}}>
   <Text style={{color:i===active()?p.accent:ash,fontSize:i===active()?20:15}}>{line}</Text></View>)}</Scroll>}
 </View>;
}

function Body(p:{s:nativeScreen;accent:string}){
 const s=()=>p.s;
 const route=()=>s().route||"home";
 const searchPage=()=>["search","result","empty"].includes(route());
 const records=()=>s().tracks||[];
 const entries=()=>s().rows||[];
 const blank=()=>sections[route()]?.[2]||"";
 const readOnly=()=>["song","source","blocked","fallback"].includes(route());
 return <View style={{paddingHorizontal:20,paddingBottom:20,gap:12}}>
  {route()==="home"&&<Hero styleKey={s().theme||"sun"} accent={p.accent}/>}
  {!!s().problem&&<Note text={s().problem} kind="error"/>}
  {!!s().notice&&<Note text={s().notice}/>}
  {searchPage()&&<SearchBox screen={s()} accent={p.accent}/>}
  {route()==="create"&&<PlaylistForm accent={p.accent}/>}
  {route()==="connection"&&<Connection screen={s()} accent={p.accent}/>}
  {route()==="login"&&<Auth screen={s()} accent={p.accent}/>}
  {route()==="lyrics"&&<Lyrics accent={p.accent}/>}
  {route()==="settings"&&<View style={{gap:8}}>
   <Text style={{color:p.accent,fontSize:11,letterSpacing:1.6}}>数据模式</Text>
   <View style={{...row,gap:7,justifyContent:"flex-start"}}>
    <Btn id="mode-demo" label="离线演示" on={s().demo} run={()=>action("mode","demo")}/>
    <Btn id="mode-live" label="正式连接" on={!s().demo} run={()=>action("mode","live")}/>
   </View>
   <Btn id="theme-random" label={s().random?"冷启动随机主题 · 已开启":"恢复冷启动随机主题"} on={s().random} shade={p.accent} run={()=>action("random","")}/>
  </View>}
  {route()==="import"&&<View style={{gap:9}}>
   <Note text="导入后会保存一份副本，不修改你选择的原文件。支持 MP3、M4A、WAV、FLAC。"/>
   <Btn id="import-audio" label="选择音频文件" strong={true} shade={p.accent} run={()=>action("import-audio","")}/>
   <Note text="也可从你有权处理的 MP4 / MOV 复制 AAC 音轨。不会下载平台视频。"/>
   <Btn id="import-consent" label={s().confirmed?"已确认拥有处理权限":"确认有权处理所选视频"} on={s().confirmed} run={()=>action("import-confirm","")}/>
   {!!s().confirmed&&<Btn id="import-video" label="选择本地视频并提取" run={()=>action("import-video","")}/>}
  </View>}
  {route()==="blocked"&&<Note text="这首歌的播放来源不可用。平台需要会员或没有提供授权音频；也可能是你关闭了备选来源。"/>}
  {route()==="blocked"&&<Btn label="管理播放来源" run={()=>nav("plugins")}/>}
  {route()==="fallback"&&<Note text="当前是离线演示：选中的备用来源由内置原创音频模拟，不是平台音轨。"/>}
  {route()==="add"&&<Btn id="add-create" label="新建本地歌单" strong={true} shade={p.accent} run={()=>nav("create")}/>}
  {route()==="recent"&&records().length>0&&<Btn id="clear-history" label="清空播放记录" run={()=>action("clear-recent","")}/>}
  {entries().length>0&&<View>
   {entries().map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}
  </View>}
  {records().length>0&&<View>
   {records().map((t,i)=><Track data={t} index={i} queue={route()==="queue"} readOnly={readOnly()} accent={p.accent}/>)}
  </View>}
  {!!blank()&&!records().length&&!entries().length&&!s().busy&&!(route()==="search")&&<Note text={blank()}/>}
  {s().busy&&route()!=="login"&&<Note text="正在读取…"/>}
  {route()==="result"&&s().hasMore&&<Btn label="加载更多" run={()=>action("page","")}/>}
 </View>;
}

function Shell(p:{s:nativeScreen}){
 const v=computed(()=>readPlayback());
 const r=computed(()=>p.s.route||"home");
 let scroller:YNode|undefined;
 effect(()=>{r();scroller?.scrollTo({y:0,animated:false});});
 const col=()=>themeMeta[p.s.theme||"sun"]?.accent||"#f3b88a";
 const meta=()=>sections[r()]||sections.home;
 return <View testID={"page-"+r()} style={{flex:1,backgroundColor:dark}}>
  <View style={{...row,minHeight:52,marginHorizontal:20,borderBottomColor:edge,borderBottomWidth:1}}>
   {!!p.s.canBack
     ?<Btn id="back" label="‹ 返回" run={back}/>
     :<Text style={{color:col(),fontFamily:"monospace",fontSize:10,letterSpacing:1.6}}>INTERLUDE / ANDROID</Text>}
   <Text style={{color:ash,fontSize:10,letterSpacing:1,fontFamily:"monospace"}}>{p.s.demo?"OFFLINE DEMO":"CONNECTED MODE"}</Text>
  </View>
  <Scroll ref={node=>{scroller=node;}} style={{flex:1}}>
   <View style={{paddingHorizontal:20,paddingVertical:14,gap:4}}>
    <Text style={{color:col(),fontFamily:"monospace",fontSize:10,letterSpacing:2.1}}>{meta()[1]}</Text>
    <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:paper,fontSize:32,numberOfLines:2}}>{p.s.playlist||meta()[0]}</Text>
   </View>
   <Body s={p.s} accent={col()}/>
  </Scroll>
  <View style={{...row,marginHorizontal:13,paddingHorizontal:9,minHeight:54,backgroundColor:card,borderRadius:8}}>
   <View testID="mini-open" role="button" accessible={true} focusable={true} accessibilityLabel="打开正在播放" onPress={()=>nav("player")}
    style={{flex:1,minHeight:45,justifyContent:"center",gap:3}}>
    <Text style={{color:paper,fontSize:14,numberOfLines:1}}>{v().track.title||"暂无曲目"}</Text>
    <Text style={{color:ash,fontSize:10}}>{v().playing?"正在播放":(v().track.note||"已暂停")}</Text>
   </View>
   <View testID="mini-toggle" role="button" accessible={true} focusable={true} accessibilityLabel={v().playing?"暂停":"播放"} onPress={toggle}
     style={{width:48,height:46,alignItems:"center",justifyContent:"center"}}>
    <Icon glyph="power" tint={col()} size={20} fold={v().playing?1:0}/>
   </View>
   <View testID="mini-queue" role="button" accessible={true} focusable={true} accessibilityLabel="播放队列" onPress={()=>nav("queue")}
     style={{width:45,height:46,alignItems:"center",justifyContent:"center"}}>
    <Text style={{color:col(),fontSize:20}}>≡</Text>
   </View>
  </View>
  <View style={{...row,minHeight:48,paddingHorizontal:13,paddingBottom:4}}>
   {tabs.map(([id,icon,label])=><View testID={"tab-"+id} role="tab" accessible={true} focusable={true}
    accessibilityLabel={label} accessibilityState={{selected:r()===id}} onPress={()=>tab(id)}
    style={{flex:1,alignItems:"center",justifyContent:"center",minHeight:45,gap:2}}>
    <Text style={{color:r()===id?col():ash,fontSize:18}}>{icon}</Text><Text style={{color:r()===id?col():ash,fontSize:10}}>{label}</Text>
   </View>)}
  </View>
 </View>;
}
function App(){
 const screen=computed(()=>readScreen());
 return <View style={{flex:1,alignItems:"center",backgroundColor:dark}}>
  <View style={{flex:1,width:"100%",maxWidth:550}}>
   {screen().route==="player"?<NativePlayer theme={screen().theme||"sun"} family={inkFamily}/>:<Shell s={screen()}/>}
  </View>
 </View>;
}
mount(App);
