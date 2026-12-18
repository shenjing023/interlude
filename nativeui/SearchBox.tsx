import { Scroll, View, Text, signal, computed, effect } from "nsgo";
import { Input } from "nsgo/base";
import type { YNode } from "nsgo";
import { action, nav, submit } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import { Btn, Caption, Note, Track, card, dark, row, paper, ash, edge } from "./LibraryUI";
import { Icon } from "./icons";
import inkFamily from "../resources/fonts/sun-ink.woff";

const filters=[["all","全部"],["local","本地"],["netease","网易云"],["bilibili","B 站"],["youtube","YouTube"]];

export function SearchBox(p:{screen:nativeScreen;accent:string}){
 const screen=()=>p.screen;
 const text=signal(screen().query||"");
 const filter=signal(screen().filter||"all");
 const sources=signal(false);
 const same=()=>text().trim()===screen().query&&filter()===screen().filter;
 const entries=()=>screen().tracks||[];
 let input:YNode|undefined;
 // Synchronize only a newly submitted query. Async responses, audio
 // updates and feedback must not overwrite a partially edited search.
 const committed=computed(()=>(screen().query||"")+"\u0000"+(screen().filter||"all"));
 let previous=committed();
 effect(()=>{
   const id=committed();
   if(previous===id)return;
   previous=id;
   text.set(screen().query||"");filter.set(screen().filter||"all");
 });
 function go(){
   const value=text().trim();
   sources.set(false);
   input?.blur();
   submit("search",value,filter());
 }
 const clear=()=>{text.set("");input?.focus();};
 const narrow=()=>filters.find(([id])=>id===filter())?.[1]||"全部";
 return <View style={{flex:1}}>
  {/* Upper scrollable viewing & results area */}
  <Scroll testID="page-scroll" hideIndicator={true} showsVerticalScrollIndicator={false} showsHorizontalScrollIndicator={false} style={{flex:1}} contentStyle={{paddingHorizontal:20,paddingTop:14,paddingBottom:16,gap:12}}>
   <View style={{gap:4,paddingBottom:6}}>
    <Text testID="page-title" role="header" style={{fontFamily:inkFamily,color:"#F2F0E8",fontSize:30,letterSpacing:.4}}>搜索</Text>
    <Text style={{color:ash,fontSize:12.5}}>{screen().demo?"离线演示曲库 · 搜索框贴底单手可达":screen().configured?"已连接在线服务 · 搜索框贴底单手可达":"仅搜本地曲库 · 搜索框贴底单手可达"}</Text>
   </View>

   {(!same()||screen().route==="search")&&<View style={{gap:12,paddingTop:8}}>
    {!!screen().problem&&!text().trim()&&<Note kind="error" text={screen().problem}/>}
    {screen().demo&&filter()!=="local"&&<View style={{gap:10}}>
     <Caption label="试着听听" end="离线演示"/>
     <View style={{...row,gap:8,justifyContent:"flex-start",flexWrap:"wrap"}}>
      {["晚潮来信","小岛失眠","日落之前"].map(q=><Btn id={"example-"+q} label={q} run={()=>{text.set(q);go();}}/>)}
     </View>
    </View>}
    <Caption label="快速前往"/>
    <View style={{...row,gap:8,justifyContent:"flex-start",flexWrap:"wrap"}}>
     <Btn label="我喜欢的音乐" run={()=>nav("likes")}/>
     <Btn label="最近播放" run={()=>nav("recent")}/>
     <Btn label="导入本地音乐" run={()=>nav("import")}/>
    </View>
   </View>}

   {same()&&screen().route!=="search"&&<View style={{gap:10}}>
     {!!screen().problem&&<Note text={screen().problem} kind="error"/>}
     {!!screen().notice&&<Note text={screen().notice}/>}
     {screen().busy&&<Note text={entries().length?"仍在查找其他版本…":"正在查找歌曲…"} />}
     {!!screen().problem&&!screen().busy&&<View style={{...row,justifyContent:"flex-start",flexWrap:"wrap",gap:8}}>
       {!screen().configured&&!screen().demo&&filter()!=="local"?<Btn id="connect-search" label="连接服务" run={()=>nav("connection")}/>:
        <Btn id="retry-search" label="重新搜索" run={()=>action("retry-search","")}/>}
       {filter()!=="local"&&<Btn id="try-local" label="只搜本地" run={()=>{filter.set("local");go();}}/>}
     </View>}
     {!entries().length&&!screen().problem&&!screen().busy&&!screen().notice&&<View style={{gap:12,paddingVertical:16}}>
       <Text style={{fontSize:19,color:paper,fontWeight:"600",numberOfLines:2}}>{"没找到「"+screen().query+"」"}</Text>
       <Text style={{color:ash,fontSize:13.5,lineHeight:21}}>{filter()==="all"?"可以试试歌手名，或少输入几个字。":"这次只查了"+narrow()+"，其他来源可能有这首歌。"}</Text>
       <View style={{...row,justifyContent:"flex-start",gap:8,flexWrap:"wrap",paddingTop:4}}>
        {filter()!=="all"&&<Btn id="try-all" label="改搜全部来源" shade={p.accent} strong={true} run={()=>{filter.set("all");go();}}/>}
        <Btn id="edit-search" label="修改关键词" run={()=>input?.focus()}/>
        <Btn id="empty-import" label="导入音乐" run={()=>nav("import")}/>
       </View>
     </View>}
     {!!entries().length&&<Caption label="歌曲" end={entries().length+" 首"}/>}
     <View>{entries().map((t,i)=><Track data={t} index={i} current={t.id===screen().current} accent={p.accent}/>)}</View>
     {!screen().busy&&screen().hasMore&&<Btn label="加载更多" run={()=>action("page","")}/>}
     {!screen().demo&&filter()==="bilibili"&&<Btn label="打开 B 站官方搜索（外部）" run={()=>action("official-search","bilibili")}/>}
   </View>}
  </Scroll>

  {/* Bottom-anchored one-handed search dock (Arc / Safari thumb-zone pattern) */}
  <View style={{paddingHorizontal:16,paddingTop:8,paddingBottom:8,gap:8,backgroundColor:dark,borderTopWidth:1,borderTopColor:"rgba(255,255,255,0.06)"}}>
   {sources()&&<View style={{...row,gap:8,justifyContent:"flex-start",flexWrap:"wrap",padding:12,backgroundColor:card,borderWidth:1,borderColor:edge,borderRadius:16}}>
    {filters.filter(([id])=>!(screen().disabled||[]).includes(id)).map(([id,label])=><Btn id={"filter-"+id} label={label} on={filter()===id} shade={p.accent} run={()=>{
       filter.set(id); sources.set(false); if(text().trim())go();
    }}/>)}
    <Btn id="manage-sources" label="管理来源" flat={true} shade={p.accent} run={()=>nav("plugins")}/>
   </View>}
   <View style={{...row,gap:8}}>
     <Btn id="show-sources" label={sources()?"收起筛选":"来源 · "+narrow()} on={sources()} shade={p.accent} run={()=>sources.set(!sources())}/>
     <Text style={{color:"#636972",fontSize:11.5}}>{entries().length&&same()&&screen().route!=="search"?entries().length+" 首匹配":screen().demo?"离线演示":"单手底置"}</Text>
   </View>
   <View style={{...row,flexDirection:screen().leftHand?"row-reverse":"row",gap:8}}>
    <View style={{...row,flex:1,paddingLeft:14,backgroundColor:"#161B21",minHeight:48,borderWidth:1,borderColor:"rgba(255,255,255,0.12)",borderRadius:18}}>
     <Icon glyph="search" size={18} tint={ash}/>
     <Input testID="search-input" ref={node=>{input=node;}} value={text()} placeholder="搜索歌曲、歌手或专辑" accessibilityLabel="输入歌曲、歌手或专辑"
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
