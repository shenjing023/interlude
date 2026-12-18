import { Canvas, Text, View } from "nsgo";
import type { ViewStyle } from "nsgo";
import { action } from "interlude/full";
import type { nativeTrack, nativeRow, nativeScreen } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { paintHorizonMist, singleTheme } from "./themes";

export const dark="#0B0D0F", card="#13171C", edge="rgba(255,255,255,0.08)", hairline="#171B21", paper="#E8E6DF", ash="#868C95";
export const row:ViewStyle={flexDirection:"row",alignItems:"center",justifyContent:"space-between"};
export function tint(_key?:string){
 return singleTheme.accent;
}
export function Btn(p:{id?:string;label:string;run:()=>void;strong?:boolean;on?:boolean;shade?:string;flat?:boolean}){
 const pick=()=>p.shade||singleTheme.accent;
 return <View testID={p.id} role="button" accessible={true} focusable={true} accessibilityLabel={p.label} onPress={p.run}
   accessibilityState={p.on===undefined?undefined:{selected:!!p.on}} pressedStyle={{opacity:.72}} focusVisibleStyle={{borderColor:pick(),borderWidth:1}}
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
export function Row(p:{data:nativeRow;index:number;accent:string}){
 const d=()=>p.data, key=()=>d().action, toggle=()=>key()==="plugin", info=()=>key()==="source-info";
 const id=()=>["play","favorite","play-next","enqueue","remove-local"].includes(key()||"")?key():d().id;
 const symbol=():Glyph=>{
    switch(key()){
      case "play":case "play-list":case "pick":return "power";
      case "favorite":return "heart";
      case "enqueue":return "queue";
      case "play-next":return "forward";
      case "list":return "album";
    }
    switch(d().id){
      case "daily":return "today";case "recommend":return "sound";case "cloud":return "cloud";
      case "create":case "add":case "import":return "plus";case "login":return "account";
      case "plugins":case "connection":case "source":return "connect";
    }
    return "album";
 };
 const decorated=()=>["nav-account","play-list","list","play","pick","favorite","play-next","enqueue"].includes(key()||"")||
   ["add","create","import","login","plugins","connection","source"].includes(d().id||"");
 const status=()=>toggle()?(d().on?"已开启":"已关闭"):d().on?(key()==="pick"?"正在使用":key()==="add-to"?"已添加":"已选"):"";
 return <View testID={"row-"+(id()||p.index)} role={info()?"text":"button"} accessible={true} focusable={!info()}
   accessibilityLabel={[d().label,d().note,status()].filter(Boolean).join("，")} onPress={()=>{if(!info())action(key()||"",d().id||"");}}
   accessibilityState={toggle()?{selected:!!d().on}:undefined}
   focusVisibleStyle={{borderColor:p.accent,borderWidth:1}} pressedStyle={{backgroundColor:info()?dark:card}}
   style={{...row,minHeight:d().note?66:56,gap:13,paddingVertical:10,borderBottomWidth:1,borderBottomColor:hairline}}>
   {decorated()&&<View style={{width:36,height:36,borderRadius:12,backgroundColor:"rgba(255,255,255,0.045)",borderWidth:1,borderColor:edge,alignItems:"center",justifyContent:"center"}}>
    <Icon glyph={symbol()} size={18} tint={p.accent}/>
   </View>}
   <View style={{flex:1,gap:4}}>
    <Text style={{color:info()?ash:key()==="remove-local"?"#E89A8C":paper,fontWeight:"600",fontSize:15,numberOfLines:2}}>{d().label}</Text>
    {!!d().note&&<Text style={{fontSize:12.5,color:ash,lineHeight:18,numberOfLines:3}}>{d().note}</Text>}
   </View>
   {!!status()&&<Text style={{fontSize:12,color:d().on?p.accent:ash}}>{status()}</Text>}
   {toggle()?<View style={{height:24,width:42,padding:3,borderRadius:12,backgroundColor:d().on?p.accent:"#262C34",alignItems:d().on?"flex-end":"flex-start"}}>
     <View style={{width:18,height:18,borderRadius:9,backgroundColor:d().on?dark:ash}}/>
   </View>:!info()&&!d().on&&<Icon glyph="right" size={15} tint="#5E646D"/>}
 </View>;
}
function time(sec:number){
 const n=Math.max(0,Math.floor(sec||0));
 return String(Math.floor(n/60)).padStart(2,"0")+":"+String(n%60).padStart(2,"0");
}
export function Track(p:{data:nativeTrack;index:number;queue?:boolean;current?:boolean;readOnly?:boolean;accent:string}){
 const d=()=>p.data, id=()=>d().id||"";
 const label=()=>[p.current?"当前曲目":"",d().title,d().artist,d().liked?"已喜欢":""].filter(Boolean).join("，");
 return <View style={{...row,gap:6,minHeight:64,paddingHorizontal:p.current?10:0,borderRadius:p.current?14:0,backgroundColor:p.current?"rgba(123,181,183,0.09)":"transparent",borderWidth:p.current?1:0,borderColor:p.current?"rgba(123,181,183,0.20)":"transparent",borderBottomWidth:1,borderBottomColor:p.current?"rgba(123,181,183,0.20)":hairline}}>
  <View testID={"track-"+id()} role={p.readOnly?"text":"button"} accessible={true} focusable={!p.readOnly}
   accessibilityLabel={label()} onPress={()=>{if(!p.readOnly)action("play",id());}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
   style={{...row,justifyContent:"flex-start",flex:1,minHeight:60,gap:12}} pressedStyle={{opacity:.72}}>
   <View style={{width:28,alignItems:"center",justifyContent:"center"}}>
    {p.current?<Icon glyph="sound" tint={p.accent} size={19}/>:<Text style={{color:"#666C75",fontFamily:"monospace",fontSize:11.5}}>{String(p.index+1).padStart(2,"0")}</Text>}
   </View>
   <View style={{flex:1,gap:4}}>
    <Text style={{color:p.current?p.accent:paper,fontSize:15,fontWeight:"600",numberOfLines:1}}>{d().title}</Text>
    <Text style={{color:ash,fontSize:12.5,numberOfLines:1}}>{[d().artist,d().note].filter(Boolean).join(" · ")}</Text>
   </View>
   {!!d().liked&&<Icon glyph="heart" size={14} tint={p.accent} filled={true}/>}
   {!!d().seconds&&<Text style={{fontSize:11.5,color:"#6E747D",fontFamily:"monospace"}}>{time(d().seconds)}</Text>}
  </View>
  {!p.readOnly&&(p.queue&&p.current?<Text style={{width:44,textAlign:"center",fontSize:12,fontWeight:"600",color:p.accent}}>当前</Text>:
   <View testID={(p.queue?"drop-":"more-")+id()} role="button" accessible={true} focusable={true}
   accessibilityLabel={(p.queue?"从队列移除：":"更多操作：")+d().title} onPress={()=>action(p.queue?"dequeue":"song",id())}
   style={{width:42,height:46,borderRadius:12,alignItems:"center",justifyContent:"center"}} pressedStyle={{backgroundColor:card}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
   <Icon glyph={p.queue?"close":"more"} size={19} tint={p.queue?ash:"#7B828B"}/>
  </View>)}
 </View>;
}
export function Hero(p:{styleKey?:string;accent:string;leftHand?:boolean}){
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
   onPress={()=>action("list","samples")} accessibilityLabel={"打开歌单："+singleTheme.label} pressedStyle={{opacity:.78}}
   focusVisibleStyle={{borderWidth:2,borderColor:p.accent}} style={{flex:1,justifyContent:"flex-end",alignItems:p.leftHand?"flex-end":"flex-start",padding:20,paddingLeft:p.leftHand?82:20,paddingRight:p.leftHand?20:82,gap:8}}>
   <View style={{paddingHorizontal:10,paddingVertical:4,borderRadius:999,backgroundColor:"rgba(11,13,15,0.52)",borderWidth:1,borderColor:"rgba(255,255,255,0.12)"}}>
    <Text style={{color:p.accent,letterSpacing:1.6,fontSize:10.5,fontWeight:"600",fontFamily:"monospace"}}>HORIZON MIST</Text>
   </View>
   <View style={{gap:4,alignItems:p.leftHand?"flex-end":"flex-start"}}>
    <Text style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:32,letterSpacing:.5,numberOfLines:1}}>{singleTheme.label}</Text>
    <Text style={{color:"#A0A6AE",fontSize:12.5,numberOfLines:1}}>精选曲目 · 拇指往下全可达</Text>
   </View>
  </View>
  <View testID="hero-play" role="button" focusable={true} accessible={true} accessibilityLabel={"播放整张歌单："+singleTheme.label}
   onPress={()=>action("play-list","samples")} pressedStyle={{opacity:.76}} focusVisibleStyle={{borderWidth:2,borderColor:p.accent}}
   style={{position:"absolute",bottom:20,...(p.leftHand?{left:18}:{right:18}),width:52,height:52,borderRadius:26,backgroundColor:"#F2F0E8",justifyContent:"center",alignItems:"center"}}>
   <Icon glyph="power" size={23} tint={dark}/>
  </View>
 </View>;
}
export function Home(p:{s:nativeScreen;accent:string}){
 const rows=()=>p.s.rows||[];
 const discoverGlyph=(id?:string):Glyph=>id==="daily"?"today":id==="recommend"?"sound":id==="cloud"?"cloud":"album";
 return <View style={{gap:14}}>
  <Hero styleKey={p.s.theme||"sun"} accent={p.accent} leftHand={!!p.s.leftHand}/>
  {/* Mochy-style visual square cards for Liked & Recently Played */}
  <View style={{...row,gap:12}}>
   {rows().slice(0,2).map((d,i)=><View testID={"row-"+d.id} role="button" focusable={true} accessible={true}
     accessibilityLabel={d.label+"，"+d.note} onPress={()=>action("nav",d.id||"")} pressedStyle={{opacity:.78}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
     style={{flex:1,backgroundColor:i===0?"rgba(123,181,183,0.12)":card,borderWidth:1,borderColor:i===0?"rgba(123,181,183,0.24)":edge,borderRadius:20,minHeight:110,padding:16,justifyContent:"space-between"}}>
     <View style={row}>
      <View style={{width:40,height:40,borderRadius:14,backgroundColor:i===0?"rgba(123,181,183,0.18)":"rgba(255,255,255,0.06)",alignItems:"center",justifyContent:"center"}}>
       <Icon glyph={i===0?"heart":"clock"} filled={i===0} size={20} tint={i===0?p.accent:"#D8D6CF"}/>
      </View>
      <Text style={{fontSize:11.5,color:i===0?p.accent:ash,fontFamily:"monospace"}}>{d.note}</Text>
     </View>
     <Text style={{fontSize:15,color:"#F2F0E8",fontWeight:"700",numberOfLines:1}}>{d.label}</Text>
   </View>)}
  </View>

  <Caption label="探索" end={p.s.demo?"离线演示":p.s.configured?"在线服务":"尚未连接"}/>
  {/* Visual 3-card discovery shelf instead of flat settings-like rows */}
  <View style={{...row,gap:10,alignItems:"stretch"}}>
   {rows().slice(2,5).map((d)=><View testID={"row-"+d.id} role="button" focusable={true} accessible={true}
     accessibilityLabel={[d.label,d.note].filter(Boolean).join("，")} onPress={()=>action(d.action||"",d.id||"")} pressedStyle={{opacity:.75}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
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

  <View style={{...row,paddingTop:8}}>
    <Text style={{fontSize:13,color:"#C7C9CE",fontWeight:"700",letterSpacing:1}}>我的歌单</Text>
    <Btn id="row-create" label="＋ 新建" flat={true} shade={p.accent} run={()=>action("nav","create")}/>
  </View>
  {rows().length>5&&<View>{rows().slice(5).map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>}
 </View>;
}
