import { List, Scroll, View, Text, signal, computed, effect } from "nsgo";
import { Input } from "nsgo/base";
import type { YNode } from "nsgo";
import { action, nav, submit } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import { Btn, Caption, Note, Track } from "./LibraryUI";
import { ash, dark, paper, row } from "./tokens";
import { Icon } from "./icons";
import inkFamily from "../resources/fonts/sun-ink.woff";

const sourceTabs = [
 { key: "all", label: "全部" },
 { key: "netease", label: "网易云" },
 { key: "bilibili", label: "B站" },
 { key: "youtube", label: "YouTube" },
] as const;

export function SearchBox(p:{screen:nativeScreen;accent:string}){
 const screen=()=>p.screen;
 const text=signal(screen().query||"");
 const same=()=>text().trim()===screen().query;
 const entries=()=>screen().tracks||[];
 const history=()=>screen().searchHistory||[];
 const activeFilter=()=>screen().filter||"all";
 let input:YNode|undefined;
 const committed=computed(()=>screen().query||"");
 let previous=committed();
 effect(()=>{
   const id=committed();
   if(previous===id)return;
   previous=id;
   text.set(screen().query||"");
 });
 function go(){
   const value=text().trim();
   input?.blur();
   submit("search",value,activeFilter());
 }
 function pickFilter(key:string){
   if(key===activeFilter())return;
   const value=text().trim();
   if(value){
     input?.blur();
     submit("search",value,key);
     return;
   }
   action("search-filter",key);
 }
 const clear=()=>{text.set("");input?.focus();};
 const showResults=()=>same()&&screen().route!=="search"&&entries().length>0;
 return <View style={{flex:1}}>
  {/* Upper scrollable viewing & results area */}
  {showResults()?(
   <List
    testID="page-scroll"
    each={entries()}
    keyExtractor={(t,i)=>t.id||String(i)}
    estimatedItemSize={65}
    style={{flex:1}}
    contentStyle={{paddingHorizontal:20,paddingTop:14,paddingBottom:16}}
    header={()=><View style={{gap:10,paddingBottom:4}}>
     <View style={{paddingBottom:4}}>
      <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:30,letterSpacing:.4}}>搜索</Text>
     </View>
     {!!screen().problem&&<Note text={screen().problem} kind="error"/>}
     {!!screen().notice&&<Note text={screen().notice}/>}
     {screen().busy&&<Note text="正在加载其余音源…" />}
     <Caption label="音频" end={entries().length+" 首"}/>
    </View>}
   >
    {(t,i)=><Track data={t()} index={i()} current={t().id===screen().current} accent={p.accent}/>}
   </List>
  ):(
   <Scroll testID="page-scroll" style={{flex:1}} contentStyle={{paddingHorizontal:20,paddingTop:14,paddingBottom:16,gap:12}}>
    <View style={{paddingBottom:4}}>
     <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:30,letterSpacing:.4}}>搜索</Text>
    </View>

    {(!same()||screen().route==="search")&&<View style={{gap:12,paddingTop:8}}>
     {!!screen().problem&&!text().trim()&&<Note kind="error" text={screen().problem}/>}

     {history().length>0&&<View style={{gap:8}}>
      <View style={{...row,paddingTop:6}}>
       <Text style={{fontSize:13,fontWeight:"700",color:"#C7C9CE",letterSpacing:1}}>最近搜索</Text>
       <Btn id="clear-search-history" label="清空" flat={true} shade={ash} run={()=>action("clear-search-history","")}/>
      </View>
      <View style={{...row,gap:8,justifyContent:"flex-start",flexWrap:"wrap"}}>
       {history().map((q,i)=><Btn id={"history-"+i} label={q} run={()=>{text.set(q);input?.blur();submit("search",q,activeFilter());}}/>)}
      </View>
     </View>}

     <Caption label="快速前往"/>
     <View style={{...row,gap:8,justifyContent:"flex-start",flexWrap:"wrap"}}>
      <Btn label="我喜欢的音乐" run={()=>nav("likes")}/>
     </View>
    </View>}

    {same()&&screen().route!=="search"&&<View style={{gap:10}}>
      {!!screen().problem&&<Note text={screen().problem} kind="error"/>}
      {!!screen().notice&&<Note text={screen().notice}/>}
      {screen().busy&&<Note text="正在查找音频…" />}
      {!!screen().problem&&!screen().busy&&<View style={{...row,justifyContent:"flex-start",flexWrap:"wrap",gap:8}}>
        {activeFilter()==="netease"&&screen().auth!=="connected"&&<Btn id="connect-search" label="登录网易云" run={()=>nav("login")}/>}
        <Btn id="retry-search" label="重新搜索" run={()=>action("retry-search","")}/>
      </View>}
      {!entries().length&&!screen().problem&&!screen().busy&&!screen().notice&&<View style={{gap:12,paddingVertical:16}}>
        <Text style={{fontSize:19,color:paper,fontWeight:"600",numberOfLines:2}}>{"没找到「"+screen().query+"」"}</Text>
        <Text style={{color:ash,fontSize:13.5,lineHeight:21}}>可以切换来源，或试试歌手名、少输入几个字。</Text>
        <View style={{...row,justifyContent:"flex-start",gap:8,flexWrap:"wrap",paddingTop:4}}>
         <Btn id="edit-search" label="修改关键词" run={()=>input?.focus()}/>
        </View>
      </View>}
    </View>}
   </Scroll>
  )}

  {/* Bottom-anchored one-handed search dock with thumb-reachable source pills */}
  <View style={{paddingHorizontal:16,paddingTop:8,paddingBottom:8,gap:8,backgroundColor:dark,borderTopWidth:1,borderTopColor:"rgba(255,255,255,0.06)"}}>
   <View style={{...row,justifyContent:"flex-start",gap:6}}>
    {sourceTabs.map((tab)=>{
      const on=activeFilter()===tab.key;
      return <View testID={"filter-"+tab.key} role="button" accessible={true} focusable={true}
        accessibilityLabel={"搜索来源："+tab.label} accessibilityState={{selected:on}}
        onPress={()=>pickFilter(tab.key)} pressedStyle={{opacity:.72}} focusVisibleStyle={{borderColor:p.accent,borderWidth:1}}
        style={{paddingHorizontal:12,height:32,borderRadius:16,alignItems:"center",justifyContent:"center",
          backgroundColor:on?"rgba(123,181,183,0.18)":"rgba(255,255,255,0.04)",
          borderWidth:1,borderColor:on?p.accent:"rgba(255,255,255,0.08)"}}>
        <Text style={{fontSize:12.5,fontWeight:on?"700":"500",color:on?p.accent:ash}}>{tab.label}</Text>
      </View>;
    })}
   </View>
   <View style={{...row,flexDirection:screen().leftHand?"row-reverse":"row",gap:8}}>
    <View style={{...row,flex:1,paddingLeft:14,backgroundColor:"#161B21",minHeight:48,borderWidth:1,borderColor:"rgba(255,255,255,0.12)",borderRadius:18}}>
     <Icon glyph="search" size={18} tint={ash}/>
     <Input testID="search-input" ref={node=>{input=node;}} value={text()} placeholder="搜索网易云、B站或 YouTube 音频" accessibilityLabel="输入歌曲、歌手或关键词"
       onChange={({value})=>text.set(value)} onSubmit={({text:value})=>{text.set(value);go();}} maxLength={100} autoFocus={screen().route==="search"}
       autoCorrect={false} autoCapitalize="none" submitBehavior="blurAndSubmit" returnKeyType="search"
       style={{color:paper,backgroundColor:"#161B21",paddingHorizontal:10,flex:1,minHeight:44,borderRadius:12,fontSize:15}}/>
     {!!text()&&<View testID="clear-search" accessible={true} focusable={true} role="button" accessibilityLabel="清空输入"
      onPress={clear} style={{height:42,width:42,alignItems:"center",justifyContent:"center"}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
      <Icon glyph="close" size={16} tint={ash}/>
     </View>}
    </View>
    <Btn id="submit-search" label="搜索" strong={true} shade={p.accent} run={go}/>
   </View>
  </View>
 </View>;
}
