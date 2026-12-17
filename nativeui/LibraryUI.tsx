import { Canvas, Text, View } from "nsgo";
import type { ViewStyle } from "nsgo";
import { action } from "interlude/full";
import type { nativeTrack, nativeRow, nativeScreen } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import inkFamily from "../resources/fonts/sun-ink.woff";
import { paintHorizonMist, singleTheme } from "./themes";

export const dark="#0B0D0F", card="#13161A", edge="#22272D", hairline="#181C22", paper="#E8E6DF", ash="#848A92";
export const row:ViewStyle={flexDirection:"row",alignItems:"center",justifyContent:"space-between"};
export function tint(_key?:string){
 return singleTheme.accent;
}
export function Btn(p:{id?:string;label:string;run:()=>void;strong?:boolean;on?:boolean;shade?:string;flat?:boolean}){
 const pick=()=>p.shade||singleTheme.accent;
 return <View testID={p.id} role="button" accessible={true} focusable={true} accessibilityLabel={p.label} onPress={p.run}
   accessibilityState={p.on===undefined?undefined:{selected:!!p.on}} pressedStyle={{opacity:.72}} focusVisibleStyle={{borderColor:pick(),borderWidth:1}}
   style={{paddingHorizontal:p.strong?18:p.flat?10:15,minHeight:p.flat?38:44,backgroundColor:p.strong?pick():p.flat?"transparent":p.on?"#172326":card,
    borderColor:p.on?pick():p.flat||p.strong?"transparent":edge,borderWidth:1,borderRadius:p.strong?14:12,justifyContent:"center",alignItems:"center"}}>
    <Text style={{color:p.strong?dark:p.on||p.flat?pick():paper,fontSize:p.flat?13.5:14,fontWeight:p.strong?"700":"600",letterSpacing:.3}}>{p.label}</Text>
 </View>;
}
export function Note(p:{text?:string;kind?:string}){
 return <View style={{paddingVertical:12,paddingHorizontal:14,backgroundColor:p.kind==="error"?"#2B1917":card,borderColor:p.kind==="error"?"#5A332E":edge,borderWidth:1,borderRadius:14}}>
  <Text role={p.kind==="error"?"alert":undefined} style={{color:p.kind==="error"?"#F2B8AD":ash,fontSize:13,lineHeight:20}}>{p.text}</Text>
 </View>;
}
export function Caption(p:{label:string;end?:string}){
 return <View style={{...row,paddingTop:14,paddingBottom:2,gap:10}}>
   <Text style={{fontSize:12.5,fontWeight:"600",color:ash,letterSpacing:1.3}}>{p.label}</Text>
   {!!p.end&&<Text style={{fontSize:11.5,color:"#636972",numberOfLines:1}}>{p.end}</Text>}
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
   {decorated()&&<View style={{width:34,height:34,borderRadius:10,backgroundColor:"#151A20",borderWidth:1,borderColor:"#1F252D",alignItems:"center",justifyContent:"center"}}>
    <Icon glyph={symbol()} size={18} tint={p.accent}/>
   </View>}
   <View style={{flex:1,gap:4}}>
    <Text style={{color:info()?ash:key()==="remove-local"?"#E89A8C":paper,fontWeight:"600",fontSize:15,numberOfLines:2}}>{d().label}</Text>
    {!!d().note&&<Text style={{fontSize:12.5,color:ash,lineHeight:18,numberOfLines:3}}>{d().note}</Text>}
   </View>
   {!!status()&&<Text style={{fontSize:12,color:d().on?p.accent:ash}}>{status()}</Text>}
   {toggle()?<View style={{height:24,width:42,padding:3,borderRadius:12,backgroundColor:d().on?p.accent:edge,alignItems:d().on?"flex-end":"flex-start"}}>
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
 return <View style={{...row,gap:6,minHeight:64,paddingHorizontal:p.current?8:0,borderRadius:p.current?12:0,backgroundColor:p.current?"#12171C":"transparent",borderBottomWidth:p.current?0:1,borderBottomColor:hairline}}>
  <View testID={"track-"+id()} role={p.readOnly?"text":"button"} accessible={true} focusable={!p.readOnly}
   accessibilityLabel={label()} onPress={()=>{if(!p.readOnly)action("play",id());}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
   style={{...row,justifyContent:"flex-start",flex:1,minHeight:60,gap:12}} pressedStyle={{backgroundColor:card}}>
   <View style={{width:26,alignItems:"center",justifyContent:"center"}}>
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
   style={{width:42,height:46,borderRadius:10,alignItems:"center",justifyContent:"center"}} pressedStyle={{backgroundColor:card}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
   <Icon glyph={p.queue?"close":"more"} size={19} tint={p.queue?ash:"#7B828B"}/>
  </View>)}
 </View>;
}
export function Hero(p:{styleKey?:string;accent:string}){
 return <View style={{height:212,borderRadius:20,overflow:"hidden",backgroundColor:dark,borderWidth:1,borderColor:edge}}>
  <Canvas style={{position:"absolute",left:0,right:0,bottom:0,top:0,pointerEvents:"none"}} draw={(c,b)=>{
    const z=Math.max(b.width/360,b.height/320);
    c.translate((b.width-360*z)/2,b.height*.43-248*z);
    c.scale(z,z);
    paintHorizonMist(c,.42,0,0,0,true);
    c.setTransform(1,0,0,1,0,0);
    const g=c.createLinearGradient(0,0,0,b.height);
    g.addColorStop(0,"rgba(11,13,15,0.06)");
    g.addColorStop(.45,"rgba(11,13,15,0.24)");
    g.addColorStop(.78,"rgba(11,13,15,0.80)");
    g.addColorStop(1,"rgba(11,13,15,0.97)");
    c.fillStyle=g;
    c.fillRect(0,0,b.width,b.height);
  }}/>
  <View testID="home-hero" role="button" accessible={true} focusable={true}
   onPress={()=>action("list","samples")} accessibilityLabel={"打开歌单："+singleTheme.label} pressedStyle={{opacity:.78}}
   focusVisibleStyle={{borderWidth:2,borderColor:p.accent}} style={{flex:1,justifyContent:"space-between",padding:20,paddingRight:78}}>
   <Text style={{color:p.accent,letterSpacing:1.8,fontSize:11,fontWeight:"600",fontFamily:"monospace",opacity:.9}}>HORIZON MIST</Text>
   <View style={{gap:4}}>
    <Text style={{fontFamily:inkFamily,color:paper,fontSize:30,letterSpacing:.5,numberOfLines:1}}>{singleTheme.label}</Text>
    <Text style={{color:ash,fontSize:12.5,numberOfLines:1}}>精选曲目 · 轻点展开列表</Text>
   </View>
  </View>
  <View testID="hero-play" role="button" focusable={true} accessible={true} accessibilityLabel={"播放整张歌单："+singleTheme.label}
   onPress={()=>action("play-list","samples")} pressedStyle={{opacity:.74}} focusVisibleStyle={{borderWidth:2,borderColor:paper}}
   style={{position:"absolute",bottom:20,right:18,width:50,height:50,borderRadius:25,backgroundColor:p.accent,justifyContent:"center",alignItems:"center"}}>
   <Icon glyph="power" size={22} tint={dark}/>
  </View>
 </View>;
}
export function Home(p:{s:nativeScreen;accent:string}){
 const rows=()=>p.s.rows||[];
 return <View style={{gap:14}}>
  <Hero styleKey={p.s.theme||"sun"} accent={p.accent}/>
  <View style={{...row,gap:12}}>
   {rows().slice(0,2).map((d,i)=><View testID={"row-"+d.id} role="button" focusable={true} accessible={true}
     accessibilityLabel={d.label+"，"+d.note} onPress={()=>action("nav",d.id||"")} pressedStyle={{opacity:.75}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
     style={{flex:1,backgroundColor:card,borderWidth:1,borderColor:edge,borderRadius:16,minHeight:88,padding:15,justifyContent:"space-between",gap:10}}>
     <View style={row}>
      <View style={{width:32,height:32,borderRadius:10,backgroundColor:"#181E24",alignItems:"center",justifyContent:"center"}}>
       <Icon glyph={i===0?"heart":"clock"} filled={i===0} size={17} tint={p.accent}/>
      </View>
      <Text style={{fontSize:12,color:ash,fontFamily:"monospace"}}>{d.note}</Text>
     </View>
     <Text style={{fontSize:14.5,color:paper,fontWeight:"600",numberOfLines:1}}>{d.label}</Text>
   </View>)}
  </View>
  <Caption label="发现" end={p.s.demo?"离线演示":p.s.configured?"在线服务":"尚未连接"}/>
  <View>{rows().slice(2,5).map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>
  <View style={{...row,paddingTop:10}}>
    <Text style={{fontSize:12.5,color:ash,fontWeight:"600",letterSpacing:1.3}}>我的歌单</Text>
    <Btn id="row-create" label="＋ 新建" flat={true} shade={p.accent} run={()=>action("nav","create")}/>
  </View>
  {rows().length>5&&<View>{rows().slice(5).map((d,i)=><Row data={d} index={i} accent={p.accent}/>)}</View>}
 </View>;
}
