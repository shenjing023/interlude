import { Canvas, Text, View } from "nsgo";
import type { ViewStyle } from "nsgo";
import { action } from "interlude/full";
import type { nativeTrack, nativeRow, nativeScreen } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { paintTheme, themeMeta, artTitle } from "./themes";

export const dark="#101718", card="#192526", edge="#30403e", paper="#fff5e2", ash="#b2c0bb";
export const row:ViewStyle={flexDirection:"row",alignItems:"center",justifyContent:"space-between"};
// The tape themes were designed for light covers. Use their lighter tint on
// the dark navigation shell, without changing the artwork itself.
export function tint(key:string){
 return key==="back"?"#ffae8d":key==="catape"?"#ff997b":themeMeta[key]?.accent||"#f3b88a";
}
export function Btn(p:{id?:string;label:string;run:()=>void;strong?:boolean;on?:boolean;shade?:string;flat?:boolean}){
 const pick=()=>p.shade||"#f3b88a";
 return <View testID={p.id} role="button" accessible={true} focusable={true} accessibilityLabel={p.label} onPress={p.run}
   accessibilityState={p.on===undefined?undefined:{selected:!!p.on}} pressedStyle={{opacity:.7}} focusVisibleStyle={{borderColor:pick(),borderWidth:1}}
   style={{paddingHorizontal:p.flat?8:13,minHeight:44,backgroundColor:p.strong?pick():p.flat?"transparent":p.on?edge:card,
    borderColor:p.on?pick():p.flat||p.strong?"transparent":edge,borderWidth:1,borderRadius:12,justifyContent:"center",alignItems:"center"}}>
    <Text style={{color:p.strong?dark:p.on||p.flat?pick():paper,fontSize:14,fontWeight:"600"}}>{p.label}</Text>
 </View>;
}
export function Note(p:{text?:string;kind?:string}){
 return <View style={{paddingVertical:11,paddingHorizontal:13,backgroundColor:p.kind==="error"?"#462e2b":card,borderRadius:12}}>
  <Text role={p.kind==="error"?"alert":undefined} style={{color:p.kind==="error"?"#ffd3c4":ash,fontSize:13,lineHeight:20}}>{p.text}</Text>
 </View>;
}
export function Caption(p:{label:string;end?:string}){
 return <View style={{...row,paddingTop:8,gap:10}}>
   <Text style={{fontSize:16,fontWeight:"600",color:paper}}>{p.label}</Text>
   {!!p.end&&<Text style={{fontSize:12,color:ash,numberOfLines:1}}>{p.end}</Text>}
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
   accessibilityState={toggle()||key()==="theme"?{selected:!!d().on}:undefined}
   focusVisibleStyle={{borderColor:p.accent,borderWidth:1}} pressedStyle={{backgroundColor:info()?dark:edge}}
   style={{...row,minHeight:d().note?62:52,gap:13,paddingVertical:8,borderBottomWidth:1,borderBottomColor:edge}}>
   {decorated()&&<Icon glyph={symbol()} size={21} tint={p.accent}/>}
   <View style={{flex:1,gap:4}}>
    <Text style={{color:info()?ash:key()==="remove-local"?"#ffb29f":paper,fontWeight:"600",fontSize:15,numberOfLines:2}}>{d().label}</Text>
    {!!d().note&&<Text style={{fontSize:12,color:ash,numberOfLines:3}}>{d().note}</Text>}
   </View>
   {!!status()&&<Text style={{fontSize:12,color:d().on?p.accent:ash}}>{status()}</Text>}
   {toggle()?<View style={{height:23,width:39,padding:3,borderRadius:12,backgroundColor:d().on?p.accent:edge,alignItems:d().on?"flex-end":"flex-start"}}>
     <View style={{width:17,height:17,borderRadius:9,backgroundColor:d().on?dark:ash}}/>
   </View>:!info()&&!d().on&&<Icon glyph="right" size={16} tint={ash}/>}
 </View>;
}
function time(sec:number){
 const n=Math.max(0,Math.floor(sec||0));
 return String(Math.floor(n/60)).padStart(2,"0")+":"+String(n%60).padStart(2,"0");
}
export function Track(p:{data:nativeTrack;index:number;queue?:boolean;current?:boolean;readOnly?:boolean;accent:string}){
 const d=()=>p.data, id=()=>d().id||"";
 const label=()=>[p.current?"当前曲目":"",d().title,d().artist,d().liked?"已喜欢":""].filter(Boolean).join("，");
 return <View style={{...row,gap:6,minHeight:64,borderBottomWidth:1,borderBottomColor:edge}}>
  <View testID={"track-"+id()} role={p.readOnly?"text":"button"} accessible={true} focusable={!p.readOnly}
   accessibilityLabel={label()} onPress={()=>{if(!p.readOnly)action("play",id());}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
   style={{...row,justifyContent:"flex-start",flex:1,minHeight:59,gap:11}} pressedStyle={{backgroundColor:card}}>
   {p.current?<Icon glyph="sound" tint={p.accent} size={21}/>:<Text style={{width:21,color:ash,fontFamily:"monospace",fontSize:11}}>{String(p.index+1).padStart(2,"0")}</Text>}
   <View style={{flex:1,gap:5}}>
    <Text style={{color:p.current?p.accent:paper,fontSize:15,fontWeight:"600",numberOfLines:1}}>{d().title}</Text>
    <Text style={{color:ash,fontSize:12,numberOfLines:1}}>{[d().artist,d().note].filter(Boolean).join(" · ")}</Text>
   </View>
   {!!d().liked&&<Icon glyph="heart" size={15} tint={p.accent} filled={true}/>}
   {!!d().seconds&&<Text style={{fontSize:11,color:ash,fontFamily:"monospace"}}>{time(d().seconds)}</Text>}
  </View>
  {!p.readOnly&&(p.queue&&p.current?<Text style={{width:44,textAlign:"center",fontSize:12,color:p.accent}}>当前</Text>:
   <View testID={(p.queue?"drop-":"more-")+id()} role="button" accessible={true} focusable={true}
   accessibilityLabel={(p.queue?"从队列移除：":"更多操作：")+d().title} onPress={()=>action(p.queue?"dequeue":"song",id())}
   style={{width:44,height:48,alignItems:"center",justifyContent:"center"}} pressedStyle={{backgroundColor:edge}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
   <Icon glyph={p.queue?"close":"more"} size={20} tint={p.queue?ash:p.accent}/>
  </View>)}
 </View>;
}
export function Hero(p:{styleKey:string;accent:string}){
 const k=()=>p.styleKey;
 return <View style={{height:198,borderRadius:18,overflow:"hidden",backgroundColor:themeMeta[k()]?.bg||dark}}>
  <Canvas style={{position:"absolute",left:0,right:0,bottom:0,top:0,pointerEvents:"none"}} draw={(c,b)=>{
    const center:Record<string,number>={back:321,catape:329,radio:300,orbit:251,coast:285,moon:241,sun:215};
    const z=Math.max(b.width/360,b.height/300); c.translate((b.width-360*z)/2,b.height*.46-(center[k()]||215)*z);c.scale(z,z);paintTheme(c,k(),.42,0,0);
    c.setTransform(1,0,0,1,0,0);
    const g=c.createLinearGradient(0,0,0,b.height);g.addColorStop(0,"#08121300");g.addColorStop(.36,"#08121314");g.addColorStop(.68,"#081213ad");g.addColorStop(1,"#081213fa");c.fillStyle=g;c.fillRect(0,0,b.width,b.height);
  }}/>
  <View testID="home-hero" role="button" accessible={true} focusable={true}
   onPress={()=>action("list","samples")} accessibilityLabel={"打开歌单："+artTitle[k()]} pressedStyle={{opacity:.78}}
   focusVisibleStyle={{borderWidth:2,borderColor:p.accent}} style={{flex:1,justifyContent:"flex-end",padding:17,paddingRight:70,gap:5}}>
   <Text style={{color:p.accent,letterSpacing:1.5,fontSize:12,fontWeight:"600"}}>{(themeMeta[k()]?.label||"")+"  /  主题歌单"}</Text>
   <Text style={{fontFamily:inkFamily,color:paper,fontSize:28,numberOfLines:1}}>{artTitle[k()]||"间奏"}</Text>
  </View>
  <View testID="hero-play" role="button" focusable={true} accessible={true} accessibilityLabel={"播放整张歌单："+artTitle[k()]}
   onPress={()=>action("play-list","samples")} pressedStyle={{opacity:.74}} focusVisibleStyle={{borderWidth:2,borderColor:paper}}
   style={{position:"absolute",bottom:18,right:16,width:48,height:48,borderRadius:24,backgroundColor:p.accent,justifyContent:"center",alignItems:"center"}}>
   <Icon glyph="power" size={23} tint={dark}/>
  </View>
 </View>;
}
export function Home(p:{s:nativeScreen;accent:string}){
 const rows=()=>p.s.rows||[];
 return <View style={{gap:12}}>
  <Hero styleKey={p.s.theme||"sun"} accent={p.accent}/>
  <View style={{...row,gap:10}}>
   {rows().slice(0,2).map((d,i)=><View testID={"row-"+d.id} role="button" focusable={true} accessible={true}
     accessibilityLabel={d.label+"，"+d.note} onPress={()=>action("nav",d.id||"")} pressedStyle={{opacity:.75}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
     style={{flex:1,backgroundColor:card,borderRadius:14,minHeight:76,padding:13,gap:8}}>
     <View style={row}>
      <Icon glyph={i===0?"heart":"clock"} filled={i===0} size={18} tint={p.accent}/>
      <Text style={{fontSize:12,color:ash}}>{d.note}</Text>
     </View>
     <Text style={{fontSize:14,color:paper,fontWeight:"600"}}>{d.label}</Text>
   </View>)}
  </View>
  <Caption label="发现" end={p.s.demo?"离线演示":p.s.configured?"在线服务":"尚未连接"}/>
  <View>{rows().slice(2,5).map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>
  <View style={row}>
    <Text style={{fontSize:16,color:paper,fontWeight:"600"}}>我的歌单</Text>
    <Btn id="row-create" label="＋ 新建" flat={true} shade={p.accent} run={()=>action("nav","create")}/>
  </View>
  {rows().length>5&&<View>{rows().slice(5).map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>}
 </View>;
}
