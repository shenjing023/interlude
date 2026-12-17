import { Animated, Canvas, Text, View, cleanup, computed, effect, lifecycle, reduceMotion, signal, untracked } from "nsgo";
import type { GestureResponderEvent, KeyEvent, Size, ViewStyle } from "nsgo";
import { action, back, nav, next, previous, readPlayback, seek, toggle } from "interlude/full";
import { Icon } from "./icons";
import type { Glyph } from "./icons";
import { clamp, clipNeighbor } from "./scene";
import { artTitle, paintTheme, themeMeta, themeSeek, themeTouch } from "./themes";

const fill:ViewStyle={position:"absolute",left:0,right:0,bottom:0,top:0};
const row:ViewStyle={flexDirection:"row",alignItems:"center",justifyContent:"space-between"};
function time(seconds:number){
 const n=Math.max(0,Math.floor(seconds||0));
 return String(Math.floor(n/60)).padStart(2,"0")+":"+String(n%60).padStart(2,"0");
}
function Control(p:{id:string;label:string;glyph?:Glyph;word?:string;action:()=>void;tint:string;bg?:string;playing?:number;selected?:boolean;large?:boolean;shape?:number}){
 const w=()=>p.large?66:46;
 return <View testID={"player-"+p.id} role="button" accessible={true} focusable={true}
  accessibilityLabel={p.label} accessibilityState={p.glyph==="heart"?{pressed:!!p.selected}:undefined}
  onPress={p.action} style={{width:p.word?64:w(),height:w(),borderRadius:p.shape??w()/2,
   backgroundColor:p.bg||"transparent",justifyContent:"center",alignItems:"center"}}
  pressedStyle={{opacity:.68}} focusVisibleStyle={{borderWidth:1,borderColor:p.tint}}>
  {p.glyph?<Icon glyph={p.glyph} tint={p.tint} size={p.large?29:22} fold={p.playing} filled={p.selected}/>
   :<Text style={{color:p.tint,fontSize:13,fontWeight:"600"}}>{p.word}</Text>}
 </View>;
}
export function NativePlayer(p:{theme:string;family:string}){
 const k=()=>p.theme;
 const v=computed(()=>readPlayback());
 const color=()=>themeMeta[k()]||themeMeta.sun;
 const headerInk=()=>k()==="coast"?"#102535":color().fg;
 const headerAccent=()=>k()==="coast"?"#a73927":color().accent;
 const size=signal<Size>({width:390,height:820});
 const slider=signal(320);
 const preview=signal<number|null>(null);
 const reveal=signal({amount:0,dir:1});
 const phase=signal(0);
 const transportFold=signal(0);
 const tapSpark=signal(0);
 const elapsed=()=> preview()===null?v().position:(preview()??0)*v().duration;
 const fraction=()=>v().duration>0?clamp(elapsed()/v().duration):0;
 const playing=computed(()=>!!v().playing);
 const mechanical=()=>k()==="back"||k()==="catape";
 const waves=()=>k()==="back"||k()==="catape"||k()==="coast";
 let gesture: {id:number;track:string;mode:"seek"|"swipe"|"tap"|"slider"; x:number;y:number;at:number}|null=null;
 let slide:ReturnType<typeof Animated.tween>|null=null;
 let foldRun:ReturnType<typeof Animated.tween>|null=null;
 let pulse:ReturnType<typeof Animated.tween>|null=null;
 effect(()=>{
  if(!playing()||reduceMotion()||lifecycle()!=="active")return;
  const start=performance.now()-untracked(phase)*1000;
  const tick=setInterval(()=>phase.set((performance.now()-start)/1000),k()==="orbit"?110:77);
  return ()=>clearInterval(tick);
 });
 effect(()=>{
  const to=playing()?1:0;
  foldRun?.stop();
  if(reduceMotion()){transportFold.set(to);return;}
  foldRun=Animated.tween({from:untracked(transportFold),toValue:to,duration:230,easing:"easeInOut"},transportFold.set);
  return ()=>foldRun?.stop();
 });
 cleanup(()=>{slide?.stop();pulse?.stop()});
 function turn(dir:number,from=0,commit=true){
  if(slide)return;
  const switchNow=()=> (dir>0?next:previous)();
  if(reduceMotion()){reveal.set({amount:0,dir});if(commit)switchNow();return;}
  const track=v().track.id;
  const a=Animated.tween({from,toValue:commit?1:0,duration:commit?275:200,easing:"easeOut"},
   amount=>reveal.set({amount,dir}));
  slide=a;
  a.finished.then(ok=>{
   if(!ok||slide!==a)return;
   if(commit&&v().track.id===track)switchNow();
   reveal.set({amount:0,dir});slide=null;
  });
 }
 function xy(e:GestureResponderEvent){return {x:360*e.locationX/Math.max(1,size().width),y:740*e.locationY/Math.max(1,size().height)};}
 function down(e:GestureResponderEvent,fromSlider=false){
  if(gesture||slide)return;
  const {x,y}=xy(e);
  const mode=fromSlider?"slider":themeTouch(k(),x,y,fraction(),v().track.art||0);
  gesture={id:e.identifier,track:v().track.id||"",mode,x:e.pageX,y:e.pageY,at:performance.now()};
  if(mode==="seek"){preview.set(fraction());if(k()!=="sun")move(e);}
  if(mode==="slider")move(e);
 }
 function move(e:GestureResponderEvent){
  const g=gesture;if(!g||g.id!==e.identifier)return;
  const {x,y}=xy(e);
  switch(g.mode){
  case "slider":preview.set(clamp(e.locationX/Math.max(1,slider())));break;
  case "seek":preview.set(themeSeek(k(),x,y));break;
  case "tap":
  case "swipe":{
   const dx=e.pageX-g.x;
   if(Math.abs(dx)>6&&Math.abs(dx)>Math.abs(e.pageY-g.y)){
    reveal.set({amount:clamp(Math.abs(dx)/Math.min(255,size().width*.79)),dir:dx<0?1:-1});
   }
   break;
  }
  }
 }
 function end(e:GestureResponderEvent,cancelled=false){
  const g=gesture;if(!g||g.id!==e.identifier)return;
  if(!cancelled&&(g.mode==="slider"||Math.abs(e.pageX-g.x)>3||Math.abs(e.pageY-g.y)>3))move(e);
  gesture=null;
  const valid=!cancelled&&(v().track.id||"")===g.track;
  if(g.mode==="seek"||g.mode==="slider"){
   const f=preview();if(valid&&f!==null)seek(f);
   preview.set(null);return;
  }
  const r=reveal(), dx=e.pageX-g.x;
  if(r.amount>0){turn(r.dir,r.amount,valid&&(r.amount>.43||(Math.abs(dx)>46&&performance.now()-g.at<300)));return;}
  if(valid&&g.mode==="tap"){
   if(k()==="radio")toggle();
   if(!reduceMotion()){pulse?.stop();pulse=Animated.tween({from:1,toValue:0,duration:510,easing:"easeOut"},tapSpark.set);}
  }
 }
 function key(e:KeyEvent){
  const delta=e.key==="ArrowRight"||e.key==="ArrowUp"?5:e.key==="ArrowLeft"||e.key==="ArrowDown"?-5:0;
  if(delta&&v().duration>0){seek(clamp((v().position+delta)/v().duration));return true;}
  if(e.key==="Home"||e.key==="End"){seek(e.key==="Home"?0:1);return true;}
 }
 return <View testID="native-player" style={{flex:1,backgroundColor:color().bg}} onLayout={({bounds})=>size.set(bounds.size)}>
  <Canvas testID={"art-"+k()} style={{...fill,pointerEvents:"none"}} draw={(c,b)=>{
   c.save();c.scale(b.width/360,b.height/740);
   paintTheme(c,k(),fraction(),v().track.art||0,phase()+tapSpark()*.6);
   const adjust=reveal();
   if(adjust.amount>0){
    c.save();
    if(k()==="sun")clipNeighbor(c,adjust.amount,adjust.dir);
    else if(k()==="orbit"||k()==="moon"){
     c.beginPath();c.arc(180,281,Math.max(1,adjust.amount*455),0,Math.PI*2);c.clip();
    }else{
     const w=adjust.amount*360;
     c.beginPath();c.rect(adjust.dir>0?360-w:0,0,w,740);c.clip();
    }
    paintTheme(c,k(),0,((v().track.art||0)+adjust.dir+3)%3,0);
    c.restore();
   }
   if(tapSpark()>0&&k()==="coast"){
    c.beginPath();c.ellipse(180,378,170*(1-tapSpark())+4,15*(1-tapSpark())+2,0,0,Math.PI*2);
    c.globalAlpha=tapSpark()*.8;c.lineWidth=2;c.strokeStyle="#ffe19f";c.stroke();c.globalAlpha=1;
   }
   c.restore();
  }}/>
  <View testID="player-cover" style={{position:"absolute",left:0,right:0,top:0,height:"61%",cursor:"grab"}}
   onStartShouldSetResponder={()=>gesture===null&&slide===null} onResponderGrant={e=>down(e)}
   onResponderMove={move} onResponderRelease={e=>end(e)} onResponderTerminate={e=>end(e,true)}/>
  <View style={{...row,position:"absolute",top:"3.5%",left:"6%",right:"6%"}}>
   <Control id="back" label="收起播放器" glyph="down" action={back} tint={headerInk()}/>
   <View style={{alignItems:"center",gap:3,pointerEvents:"none"}}>
    <Text testID="player-theme" style={{color:headerInk(),letterSpacing:2.1,fontSize:13,fontWeight:"600"}}>{color().label+" / "+artTitle[k()]}</Text>
    <Text style={{color:headerInk(),opacity:.82,fontSize:9}}>{color().subtitle}</Text>
   </View>
   <Control id="like" label={v().track.liked?"取消喜欢":"喜欢此曲"} glyph="heart" action={()=>action("now-like","")}
    selected={!!v().track.liked} tint={v().track.liked?headerAccent():headerInk()}/>
  </View>
  <View style={mechanical()
   ?{position:"absolute",top:"15.9%",left:"8.5%",right:"8.5%",gap:4,pointerEvents:"none"}
   :{position:"absolute",bottom:"29%",left:"8.5%",right:"8.5%",gap:4,pointerEvents:"none"}}>
   <Text testID="player-title" role="header" style={{fontFamily:p.family,color:color().fg,letterSpacing:1,numberOfLines:1,fontSize:Math.min(44,Math.max(28,size().width*.102))}}>{v().track.title||"暂无曲目"}</Text>
   <Text testID="player-source-label" style={{color:color().fg,opacity:.86,fontSize:12,numberOfLines:1}}>{[v().track.artist,v().track.note].filter(Boolean).join("  ·  ")}</Text>
  </View>
  <View style={{position:"absolute",bottom:"18.5%",left:"8.5%",right:"8.5%"}}>
   <View testID="player-seek" role="adjustable" focusable={true} accessible={true} accessibilityLabel="播放进度"
    accessibilityValue={{min:0,max:Math.round(v().duration),now:Math.round(elapsed()),text:time(elapsed())}}
    accessibilityActions={[{name:"increment",label:"快进 5 秒"},{name:"decrement",label:"后退 5 秒"}]}
    onAccessibilityAction={({actionName})=>{
      if(v().duration>0&&(actionName==="increment"||actionName==="decrement"))seek(clamp((v().position+(actionName==="increment"?5:-5))/v().duration));
    }}
    onKeyDown={key} onLayout={({bounds})=>slider.set(bounds.size.width)}
    onStartShouldSetResponder={()=>gesture===null&&slide===null} onResponderGrant={e=>down(e,true)}
    onResponderMove={move} onResponderRelease={e=>end(e)} onResponderTerminate={e=>end(e,true)}
    style={{height:44,justifyContent:"center",cursor:"ew-resize"}}>
    <Canvas style={{...fill,pointerEvents:"none"}} draw={(c,b)=>{
     const x=b.width*fraction(),mid=b.height/2;
     if(waves()){
      for(let i=0;i<62;i++){const o=i*b.width/62,h=3+9*Math.abs(Math.sin(.3+i*.21)*Math.sin(.7+i*1.6));c.globalAlpha=o<=x?1:.27;c.fillStyle=o<=x?color().accent:color().fg;c.fillRect(o,mid-h,2,h*2);}
      c.globalAlpha=1;c.fillStyle=color().fg;c.fillRect(x-1,mid-13,2,26);
     }else{
      c.lineCap="round";c.lineWidth=2;c.globalAlpha=.35;c.strokeStyle=color().fg;c.beginPath();c.moveTo(0,mid);c.lineTo(b.width,mid);c.stroke();
      c.globalAlpha=1;c.strokeStyle=color().accent;c.beginPath();c.moveTo(0,mid);c.lineTo(x,mid);c.stroke();
      c.fillStyle=color().accent;c.beginPath();c.arc(x,mid,preview()!==null?6.6:4.7,0,Math.PI*2);c.fill();
     }
    }}/>
    {preview()!==null&&<View style={{position:"absolute",left:Math.max(0,Math.min(slider()-47,fraction()*slider()-23)),top:-13,
     pointerEvents:"none",width:47,height:24,borderRadius:4,alignItems:"center",justifyContent:"center",backgroundColor:color().fg}}>
      <Text style={{color:color().bg,fontSize:10,fontFamily:"monospace"}}>{time(elapsed())}</Text></View>}
   </View>
   <View style={row}>
    <Text testID="player-elapsed" style={{color:color().fg,fontSize:11,fontFamily:"monospace"}}>{time(elapsed())}</Text>
    <Text testID="player-duration" style={{color:color().fg,fontSize:11,fontFamily:"monospace"}}>{time(v().duration)}</Text>
   </View>
  </View>
  <View style={{...row,position:"absolute",left:"15%",right:"15%",bottom:"8%"}}>
   <Control id="prev" glyph="backward" label="上一首" tint={color().fg} action={()=>turn(-1)} bg={mechanical()?"#ffffffa8":undefined} shape={mechanical()?8:undefined}/>
   <Control id="play" glyph="power" label={v().playing?"暂停":"播放"} tint={k()==="back"||k()==="catape"?"#fff0d6":color().bg}
    bg={color().accent} large={true} playing={transportFold()} shape={mechanical()?11:undefined} action={toggle}/>
   <Control id="next" glyph="forward" label="下一首" tint={color().fg} action={()=>turn(1)} bg={mechanical()?"#ffffffa8":undefined} shape={mechanical()?8:undefined}/>
  </View>
  <View style={{...row,position:"absolute",left:"8%",right:"8%",bottom:0,minHeight:44}}>
   <Control id="lyrics" word="歌词" label="歌词" tint={color().fg} action={()=>nav("lyrics")}/>
   <Control id="sources" word="来源" label="播放来源" tint={color().fg} action={()=>action("now-source","")}/>
   <Control id="queue" word="队列" label="播放队列" tint={color().fg} action={()=>nav("queue")}/>
  </View>
  {!!v().problem&&<View style={{position:"absolute",top:67,left:"22%",right:"22%",padding:8,borderRadius:6,backgroundColor:"#552f29"}}>
    <Text role="alert" style={{color:"#fff3de",fontSize:12,textAlign:"center"}}>{v().problem}</Text></View>}
 </View>;
}
