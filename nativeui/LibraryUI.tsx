import { Canvas, Image, Text, View } from "nsgo";
import { action } from "interlude/full";
import type { nativeTrack, nativeRow, nativeScreen } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import logoMark from "../assets/LogoMark.png";
import { paintHorizonMist, singleTheme } from "./themes";
import { ash, card, dark, edge, formatTime, hairline, paper, row } from "./tokens";
export { ash, card, dark, edge, hairline, paper, row, tint } from "./tokens";
export function Btn(p:{id?:string;label:string;run:()=>void;strong?:boolean;on?:boolean;shade?:string;flat?:boolean}){
 const pick=()=>p.shade||singleTheme.accent;
 return <View testID={p.id} role="button" accessible={true} focusable={true} accessibilityLabel={p.label} onPress={p.run}
   accessibilityState={p.on===undefined?undefined:{selected:!!p.on}} pressedStyle={{opacity:.78,transform:[{scale:.96}]}} focusVisibleStyle={{borderColor:pick(),borderWidth:1}}
   style={{paddingHorizontal:p.strong?18:p.flat?10:15,minHeight:p.flat?38:44,backgroundColor:p.strong?pick():p.flat?"transparent":p.on?"rgba(123,181,183,0.16)":card,
    borderColor:p.on?pick():p.flat||p.strong?"transparent":edge,borderWidth:1,borderRadius:p.strong?22:14,justifyContent:"center",alignItems:"center"}}>
    <Text style={{color:p.strong?dark:p.on||p.flat?pick():paper,fontSize:p.flat?13.5:14,fontWeight:p.strong?"700":"600",letterSpacing:.3}}>{p.label}</Text>
 </View>;
}
export function Note(p:{text?:string;kind?:string}){
 return <View style={{paddingVertical:12,paddingHorizontal:14,backgroundColor:p.kind==="error"?"#2B1917":card,borderColor:p.kind==="error"?"#5A332E":edge,borderWidth:1,borderRadius:16}}>
  <Text role={p.kind==="error"?"alert":undefined} style={{color:p.kind==="error"?"#F2B8AD":ash,fontSize:13,lineHeight:20}}>{p.text}</Text>
 </View>;
}
export function Caption(p:{label:string;end?:string}){
 return <View style={{...row,paddingTop:14,paddingBottom:4,gap:10}}>
   <Text style={{fontSize:13,fontWeight:"700",color:"#C7C9CE",letterSpacing:1}}>{p.label}</Text>
   {!!p.end&&<Text style={{fontSize:11.5,color:"#666D77",numberOfLines:1}}>{p.end}</Text>}
 </View>;
}
export function Row(p:{data:nativeRow;index:number;accent:string;onPress?:()=>void}){
 const d=()=>p.data, key=()=>d().action;
 const id=()=>["play","play-list","favorite","play-next","enqueue"].includes(key()||"")?key():d().id;
 const symbol=():Glyph=>{
    switch(key()){
      case "play":case "play-list":case "pick":return "power";
      case "favorite":return "heart";
      case "heartbeat":case "heartbeat-exit":return "heartbeat";
      case "enqueue":return "queue";
      case "play-next":return "forward";
      case "list":return "album";
    }
    switch(d().id){
      case "daily":return "today";case "recommend":return "sound";case "cloud":return "cloud";
      case "create":case "add":return "plus";case "login":return "account";
      case "cache":return "local";
    }
    return "album";
 };
 const decorated=()=>["nav-account","play-list","list","play","pick","favorite","heartbeat","heartbeat-exit","play-next","enqueue"].includes(key()||"")||
   ["add","create","login","cache"].includes(d().id||"");
 const status=()=>d().on?(key()==="pick"?"正在使用":key()==="add-to"?"已添加":"已选"):"";
 return <View testID={"row-"+(id()||p.index)} role="button" accessible={true} focusable={true}
   accessibilityLabel={[d().label,d().note,status()].filter(Boolean).join("，")} onPress={()=>{if(p.onPress){p.onPress();return;}action(key()||"",d().id||"");}}
   focusVisibleStyle={{borderColor:p.accent,borderWidth:1}} pressedStyle={{backgroundColor:card}}
   style={{...row,minHeight:d().note?66:56,gap:13,paddingVertical:10,borderBottomWidth:1,borderBottomColor:hairline}}>
   {decorated()&&<View style={{width:36,height:36,borderRadius:12,backgroundColor:"rgba(255,255,255,0.045)",borderWidth:1,borderColor:edge,alignItems:"center",justifyContent:"center"}}>
    <Icon glyph={symbol()} size={18} tint={p.accent}/>
   </View>}
   <View style={{flex:1,gap:4}}>
    <Text style={{color:paper,fontWeight:"600",fontSize:15,numberOfLines:2}}>{d().label}</Text>
    {!!d().note&&<Text style={{fontSize:12.5,color:ash,lineHeight:18,numberOfLines:3}}>{d().note}</Text>}
   </View>
   {!!status()&&<Text style={{fontSize:12,color:d().on?p.accent:ash}}>{status()}</Text>}
   {!d().on&&<Icon glyph="right" size={15} tint="#5E646D"/>}
 </View>;
}
export function PlaylistCard(p:{data:nativeRow;accent:string}){
 const d=()=>p.data;
 return <View testID={"row-"+(d().id||"")} role="button" accessible={true} focusable={true}
  accessibilityLabel={[d().label,d().badge?"播放 "+d().badge:"",d().note].filter(Boolean).join("，")}
  onPress={()=>action(d().action||"list",d().id||"")} pressedStyle={{opacity:.82,transform:[{scale:.96}]}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent,borderRadius:12}}
  style={{flex:1,gap:7}}>
  <View style={{width:"100%",aspectRatio:1,borderRadius:12,overflow:"hidden",backgroundColor:card,borderWidth:1,borderColor:edge,alignItems:"center",justifyContent:"center"}}>
   {d().cover?<Image src={d().cover} fadeDuration={180} style={{position:"absolute",top:0,left:0,right:0,bottom:0,objectFit:"cover"}}/>:
    <Icon glyph="album" size={26} tint="#5E646D"/>}
   {!!d().badge&&<View style={{position:"absolute",top:6,left:6,flexDirection:"row",alignItems:"center",gap:3,paddingHorizontal:5.5,paddingVertical:2,borderRadius:7,backgroundColor:"rgba(11,13,15,0.56)"}}>
    <Icon glyph="headphone" size={11} tint="#F2F0E8"/>
    <Text style={{color:"#F2F0E8",fontSize:10.5,fontWeight:"600",numberOfLines:1}}>{d().badge}</Text>
   </View>}
  </View>
  <Text style={{color:paper,fontSize:12.5,lineHeight:17,fontWeight:"500",numberOfLines:2}}>{d().label}</Text>
 </View>;
}
export function PlaylistGrid(p:{items:nativeRow[];accent:string}){
 const groups=()=>{
  const out:nativeRow[][]=[];
  for(let i=0;i<p.items.length;i+=3)out.push(p.items.slice(i,i+3));
  return out;
 };
 return <View testID="playlist-grid" style={{gap:16}}>
  {groups().map((grp)=><View style={{flexDirection:"row",gap:10,alignItems:"flex-start"}}>
   {grp.map((d)=><PlaylistCard data={d} accent={p.accent}/>)}
   {grp.length<3&&<View style={{flex:1}}/>}
   {grp.length<2&&<View style={{flex:1}}/>}
  </View>)}
 </View>;
}

export function Track(p:{data:nativeTrack;index:number;queue?:boolean;queueEditable?:boolean;current?:boolean;readOnly?:boolean;accent:string}){
 const d=()=>p.data, id=()=>d().id||"";
 const unavailable=()=>d().playable===false;
 const srcBadge=()=>{
  if(d().source==="bilibili")return {label:"B站",fg:"#E89BB1",bg:"rgba(232,155,177,0.13)",bd:"rgba(232,155,177,0.34)"};
  if(d().source==="youtube")return {label:"YT",fg:"#E48D8D",bg:"rgba(228,141,141,0.13)",bd:"rgba(228,141,141,0.34)"};
  return null;
 };
 const label=()=>[p.current?"当前曲目":"",d().title,unavailable()?"暂无版权":"",srcBadge()?.label||"",d().vip?"VIP":"",d().cached?"已缓存":"",d().artist,d().liked?"已喜欢":""].filter(Boolean).join("，");
 const canDrop=()=>!!p.queue&&p.queueEditable!==false;
 return <View style={{...row,gap:6,minHeight:64,opacity:unavailable()?.5:1,paddingHorizontal:p.current?10:0,borderRadius:p.current?14:0,backgroundColor:p.current?"rgba(123,181,183,0.09)":"transparent",borderWidth:p.current?1:0,borderColor:p.current?"rgba(123,181,183,0.20)":"transparent",borderBottomWidth:1,borderBottomColor:p.current?"rgba(123,181,183,0.20)":hairline}}>
  <View testID={"track-"+id()} role={p.readOnly?"text":"button"} accessible={true} focusable={!p.readOnly}
   accessibilityLabel={label()} onPress={()=>{if(!p.readOnly)action("play",id());}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
   style={{...row,justifyContent:"flex-start",flex:1,minHeight:60,gap:12}} pressedStyle={{opacity:.72}}>
   <View style={{width:28,alignItems:"center",justifyContent:"center"}}>
    {p.current?<Icon glyph="sound" tint={p.accent} size={19}/>:<Text style={{color:d().vip?"#C99E57":"#666C75",fontFamily:"monospace",fontSize:11.5}}>{String(p.index+1).padStart(2,"0")}</Text>}
   </View>
   <View style={{flex:1,gap:4}}>
    <View style={{flexDirection:"row",alignItems:"center",gap:6}}>
     <Text style={{color:p.current?p.accent:unavailable()?ash:paper,fontSize:15,fontWeight:"600",numberOfLines:1,flexShrink:1}}>{d().title}</Text>
     {!!srcBadge()&&<View style={{paddingHorizontal:5,paddingVertical:1.5,borderRadius:5,backgroundColor:srcBadge()!.bg,borderWidth:1,borderColor:srcBadge()!.bd}}><Text style={{color:srcBadge()!.fg,fontSize:9.5,fontWeight:"700",letterSpacing:.4,fontFamily:"monospace"}}>{srcBadge()!.label}</Text></View>}
     {!!d().vip&&<View style={{paddingHorizontal:5.5,paddingVertical:1.5,borderRadius:5,backgroundColor:"rgba(228,184,106,0.14)",borderWidth:1,borderColor:"rgba(228,184,106,0.38)"}}><Text style={{color:"#E4B86A",fontSize:9.5,fontWeight:"700",letterSpacing:.6,fontFamily:"monospace"}}>VIP</Text></View>}
    </View>
    <Text style={{color:ash,fontSize:12.5,numberOfLines:1}}>{[d().artist,unavailable()?"暂无版权":d().note].filter(Boolean).join(" · ")}</Text>
   </View>
   {!!d().cached&&<Icon glyph="local" size={13} tint="rgba(123,181,183,0.72)"/>}
   {!!d().liked&&<Icon glyph="heart" size={14} tint={p.accent} filled={true}/>}
   {!!d().seconds&&<Text style={{fontSize:11.5,color:"#6E747D",fontFamily:"monospace"}}>{formatTime(d().seconds)}</Text>}
  </View>
  {!p.readOnly&&(p.queue&&p.current?<Text style={{width:44,textAlign:"center",fontSize:12,fontWeight:"600",color:p.accent}}>当前</Text>:
   p.queue&&!canDrop()?null:
   <View testID={(p.queue?"drop-":"more-")+id()} role="button" accessible={true} focusable={true}
   accessibilityLabel={(p.queue?"移出队列并取消喜欢：":"更多操作：")+d().title} onPress={()=>action(p.queue?"dequeue":"song",id())}
   style={{width:42,height:46,borderRadius:12,alignItems:"center",justifyContent:"center"}} pressedStyle={{backgroundColor:card}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
   <Icon glyph={p.queue?"close":"more"} size={19} tint={p.queue?ash:"#7B828B"}/>
  </View>)}
 </View>;
}
export function Hero(p:{countNote?:string;accent:string;leftHand?:boolean;heartbeatActive?:boolean;heartbeatBusy?:boolean}){
 return <View style={{height:268,borderRadius:24,overflow:"hidden",backgroundColor:dark,borderWidth:1,borderColor:"rgba(255,255,255,0.09)"}}>
  <Canvas style={{position:"absolute",left:0,right:0,bottom:0,top:0,pointerEvents:"none"}} draw={(c,b)=>{
    const z=Math.max(b.width/360,b.height/320);
    c.translate((b.width-360*z)/2,b.height*.42-248*z);
    c.scale(z,z);
    paintHorizonMist(c,.42,0,0,0,true);
    c.setTransform(1,0,0,1,0,0);
    const g=c.createLinearGradient(0,0,0,b.height);
    g.addColorStop(0,"rgba(11,13,15,0.08)");
    g.addColorStop(.48,"rgba(11,13,15,0.22)");
    g.addColorStop(.78,"rgba(11,13,15,0.82)");
    g.addColorStop(1,"rgba(11,13,15,0.97)");
    c.fillStyle=g;
    c.fillRect(0,0,b.width,b.height);
  }}/>
  <View testID="home-hero" role="button" accessible={true} focusable={true}
   onPress={()=>action("nav","likes")} accessibilityLabel={["打开我喜欢的音乐",p.countNote].filter(Boolean).join("，")} pressedStyle={{opacity:.84,transform:[{scale:.985}]}}
   focusVisibleStyle={{borderWidth:2,borderColor:p.accent}} style={{flex:1,justifyContent:"flex-end",alignItems:p.leftHand?"flex-end":"flex-start",padding:20,paddingLeft:p.leftHand?82:20,paddingRight:p.leftHand?20:82,gap:8}}>
   <View style={{paddingHorizontal:10,paddingVertical:4,borderRadius:999,backgroundColor:"rgba(11,13,15,0.52)",borderWidth:1,borderColor:"rgba(255,255,255,0.12)"}}>
    <Text style={{color:p.accent,letterSpacing:1.4,fontSize:10.5,fontWeight:"600",fontFamily:"monospace"}}>{p.countNote?"FAVORITES · "+p.countNote:"FAVORITES"}</Text>
   </View>
   <View style={{gap:4,alignItems:p.leftHand?"flex-end":"flex-start"}}>
    <Text style={{color:"#F2F0E8",fontSize:32,fontWeight:"600",letterSpacing:.5,numberOfLines:1}}>我喜欢的音乐</Text>
   </View>
  </View>
  <View testID="home-heartbeat" role="button" focusable={true} accessible={true}
   accessibilityLabel={p.heartbeatBusy?"正在开启心动模式":p.heartbeatActive?"心动模式播放中，点按退出心动模式":"开启网易云心动模式"}
   onPress={()=>action("heartbeat","")} pressedStyle={{opacity:.78,transform:[{scale:.94}]}} focusVisibleStyle={{borderWidth:2,borderColor:p.accent}}
   style={{position:"absolute",top:16,...(p.leftHand?{left:16}:{right:16}),flexDirection:"row",alignItems:"center",gap:6,paddingHorizontal:12,minHeight:34,borderRadius:999,
    backgroundColor:p.heartbeatActive?p.accent:"rgba(11,13,15,0.58)",borderWidth:1,borderColor:p.heartbeatActive?p.accent:"rgba(255,255,255,0.14)"}}>
   <Icon glyph="heartbeat" size={15} tint={p.heartbeatActive?dark:p.accent}/>
   <Text style={{color:p.heartbeatActive?dark:"#F2F0E8",fontSize:12,fontWeight:"600",letterSpacing:.3}}>{p.heartbeatBusy?"开启中…":p.heartbeatActive?"心动模式中":"心动模式"}</Text>
  </View>
  <View testID="hero-play" role="button" focusable={true} accessible={true} accessibilityLabel="播放我喜欢的音乐"
   onPress={()=>action("play-likes","")} pressedStyle={{opacity:.82,transform:[{scale:.9}]}} focusVisibleStyle={{borderWidth:2,borderColor:p.accent}}
   style={{position:"absolute",bottom:18,...(p.leftHand?{left:16}:{right:16}),width:56,height:56,justifyContent:"center",alignItems:"center"}}>
   <Image src={logoMark} style={{width:56,height:56,objectFit:"contain"}}/>
  </View>
 </View>;
}
export function Home(p:{s:nativeScreen;accent:string}){
 const rows=()=>p.s.rows||[];
 const discoverGlyph=(id?:string):Glyph=>id==="daily"?"today":id==="recommend"?"sound":id==="cloud"?"cloud":"album";
 return <View style={{gap:14}}>
  <Hero countNote={rows()[0]?.note} accent={p.accent} leftHand={!!p.s.leftHand} heartbeatActive={!!p.s.heartbeatActive} heartbeatBusy={!!p.s.heartbeatBusy}/>

  <Caption label="探索" end={p.s.auth==="connected"?"网易云已登录":"未登录"}/>
  <View style={{...row,gap:10,alignItems:"stretch"}}>
   {rows().slice(1,4).map((d)=><View testID={"row-"+d.id} role="button" focusable={true} accessible={true}
     accessibilityLabel={[d.label,d.note].filter(Boolean).join("，")} onPress={()=>action(d.action||"",d.id||"")} pressedStyle={{opacity:.82,transform:[{scale:.96}]}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
     style={{flex:1,backgroundColor:card,borderWidth:1,borderColor:edge,borderRadius:18,minHeight:108,padding:13,justifyContent:"space-between",gap:10}}>
     <View style={{width:34,height:34,borderRadius:11,backgroundColor:"rgba(255,255,255,0.05)",alignItems:"center",justifyContent:"center"}}>
      <Icon glyph={discoverGlyph(d.id)} size={18} tint={p.accent}/>
     </View>
     <View style={{gap:3}}>
      <Text style={{fontSize:13,color:paper,fontWeight:"600",numberOfLines:2,lineHeight:17}}>{d.label}</Text>
      {!!d.note&&<Text style={{fontSize:11,color:ash,numberOfLines:2,lineHeight:15}}>{d.note}</Text>}
     </View>
   </View>)}
  </View>
 </View>;
}
