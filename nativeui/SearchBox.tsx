import { View, Text, signal, computed, effect } from "nsgo";
import { Input } from "nsgo/base";
import type { YNode } from "nsgo";
import { action, nav, readPlayback, submit } from "interlude/full";
import type { nativeScreen } from "interlude/full";
import { Btn, Caption, Note, Track, card, row, paper, ash, edge } from "./LibraryUI";
import { Icon } from "./icons";

const filters=[["all","全部"],["local","本地"],["netease","网易云"],["bilibili","B 站"],["youtube","YouTube"]];
const normalize=(s:string)=>s.trimStart().replace(/^／/,"/");

export function SearchBox(p:{screen:nativeScreen;accent:string}){
 const screen=()=>p.screen;
 const text=signal(screen().prompt>0?"/":screen().query||"");
 const filter=signal(screen().filter||"all");
 const sources=signal(false);
 const command=computed(()=>normalize(text()).startsWith("/"));
 const same=()=>text().trim()===screen().query&&filter()===screen().filter;
 const current=computed(()=>readPlayback().track);
 const playing=computed(()=>!!readPlayback().playing);
 const entries=()=>screen().tracks||[];
 const shortcuts=()=>[
    ...(screen().canUndo?[["撤销",screen().feedback||"撤销上一步"]]:[]),
    ["播放","输入歌名，精确匹配后播放"],
    [playing()?"暂停":"继续",current().title||"当前歌曲"],
    ["下一首",screen().nextTitle||"切换到下一首"],
    ["队列","查看接下来要听的歌"],
    [current().liked?"取消喜欢":"喜欢",current().title||"当前歌曲"],
    ["歌词","查看当前歌词"],["收藏","我喜欢的音乐"],["最近","最近播放"],
    ["导入","添加本地音乐"],["上一首","回到上一首"],["正在播放","打开播放器"]
 ];
 const commands=()=>shortcuts().filter(([name])=>name.startsWith(normalize(text()).slice(1).trim().split(/\s/)[0]));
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
 let lastPrompt=screen().prompt;
 effect(()=>{
   const n=screen().prompt;
   if(n>0&&n!==lastPrompt){text.set("/");sources.set(false);input?.focus();}
   lastPrompt=n;
 });
 function go(){
   const value=normalize(text()).trim();
   if(value==="/"){input?.focus();return;}
   sources.set(false);
   input?.blur();
   submit("search",value,filter());
   if(value.startsWith("/播放 ")||value.startsWith("/播放　"))text.set(value.slice(3).trim());
 }
 const choose=(name:string)=>{
   if(name==="播放"){text.set("/播放 ");input?.focus();return;}
   text.set("/"+name);go();
 };
 const clear=()=>{text.set("");input?.focus();};
 const narrow=()=>filters.find(([id])=>id===filter())?.[1]||"全部";
 return <View style={{gap:10}}>
  <View style={{...row,gap:8}}>
   <View style={{...row,flex:1,paddingLeft:12,backgroundColor:card,minHeight:50,borderWidth:1,borderColor:command()?p.accent:edge,borderRadius:14}}>
    <Icon glyph="search" size={19} tint={command()?p.accent:ash}/>
    <Input testID="search-input" ref={node=>{input=node;}} value={text()} placeholder="歌曲、歌手或 / 指令" accessibilityLabel="输入歌曲、歌手或斜杠指令"
      onChange={({value})=>text.set(value)} onSubmit={({text:value})=>{text.set(value);go();}} maxLength={100} autoFocus={screen().route==="search"}
      autoCorrect={false} autoCapitalize="none" submitBehavior="blurAndSubmit" returnKeyType={command()?"go":"search"}
      style={{color:paper,backgroundColor:card,paddingHorizontal:8,flex:1,minHeight:46,borderRadius:12,fontSize:15}}/>
    {!!text()&&<View testID="clear-search" accessible={true} focusable={true} role="button" accessibilityLabel="清空输入"
     onPress={clear} style={{height:44,width:44,alignItems:"center",justifyContent:"center"}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}>
     <Icon glyph="close" size={17} tint={ash}/>
    </View>}
   </View>
   <Btn id="submit-search" label={command()?"执行":"搜索"} strong={true} shade={p.accent} run={go}/>
  </View>
  <View style={{...row,gap:8}}>
    <Btn id="commands" label={command()?"返回搜歌":"/  指令"} flat={true} shade={p.accent} run={()=>{
        text.set(command()?(screen().query||""):"/");sources.set(false);input?.focus();
    }}/>
    {!command()&&<Btn id="show-sources" label={sources()?"收起来源":"来源 · "+narrow()} flat={true} shade={p.accent} run={()=>sources.set(!sources())}/>}
  </View>
  {sources()&&!command()&&<View style={{...row,gap:6,justifyContent:"flex-start",flexWrap:"wrap"}}>
   {filters.filter(([id])=>!(screen().disabled||[]).includes(id)).map(([id,label])=><Btn id={"filter-"+id} label={label} on={filter()===id} shade={p.accent} run={()=>{
      filter.set(id); sources.set(false); if(text().trim())go();
   }}/>)}
   <Btn id="manage-sources" label="管理来源" flat={true} shade={p.accent} run={()=>nav("plugins")}/>
  </View>}
  {command()&&<View style={{gap:6}}>
   <Text style={{color:ash,fontSize:12,lineHeight:20}}>{screen().demo?"点选或按回车执行。演示模式不会联网。":"点选或按回车执行。/播放 会按当前来源搜索歌名。"}</Text>
   {!!screen().problem&&<Note text={screen().problem} kind="error"/>}
   {screen().notice==="已撤销上一步"&&<Note text={screen().notice}/>}
   {!commands().length&&!screen().problem&&<Note text="没找到这条指令。试试 /播放 歌名，或输入 / 查看全部。"/>}
   {commands().map(([name,detail])=><View testID={"cmd-"+name} role="button" focusable={true} accessible={true}
     accessibilityLabel={name+"，"+detail} onPress={()=>choose(name)} pressedStyle={{backgroundColor:card}} focusVisibleStyle={{borderWidth:1,borderColor:p.accent}}
     style={{...row,minHeight:49,gap:14,borderBottomColor:edge,borderBottomWidth:1}}>
      <Text style={{fontSize:15,fontWeight:"600",color:p.accent}}>{"/"+name}</Text>
      <Text style={{flex:1,textAlign:"right",fontSize:12,numberOfLines:1,color:ash}}>{detail}</Text>
   </View>)}
   <Text style={{color:ash,fontSize:12,lineHeight:19}}>外接键盘：Ctrl K 打开指令，Esc 返回。退出输入后可用 Ctrl Z 撤销，Ctrl 加左右方向键切歌。</Text>
  </View>}
  {!command()&&(!same()||screen().route==="search")&&<View style={{gap:12}}>
   {!!screen().problem&&!text().trim()&&<Note kind="error" text={screen().problem}/>}
   {screen().demo&&filter()!=="local"&&<View style={{gap:12}}>
    <Caption label="试着听听" end="离线演示"/>
    <View style={{...row,gap:7,justifyContent:"flex-start",flexWrap:"wrap"}}>
     {["晚潮来信","小岛失眠","日落之前"].map(q=><Btn id={"example-"+q} label={q} run={()=>{text.set(q);go();}}/>)}
    </View>
   </View>}
   <Caption label="快速前往"/>
   <View style={{...row,gap:7,justifyContent:"flex-start",flexWrap:"wrap"}}>
    <Btn label="我喜欢的音乐" run={()=>nav("likes")}/>
    <Btn label="最近播放" run={()=>nav("recent")}/>
    <Btn label="导入本地音乐" run={()=>nav("import")}/>
   </View>
  </View>}
  {!command()&&same()&&screen().route!=="search"&&<View style={{gap:10}}>
    {!!screen().problem&&<Note text={screen().problem} kind="error"/>}
    {!!screen().notice&&<Note text={screen().notice}/>}
    {screen().busy&&<Note text={entries().length?"仍在查找其他版本…":"正在查找歌曲…"} />}
    {!!screen().problem&&!screen().busy&&<View style={{...row,justifyContent:"flex-start",flexWrap:"wrap",gap:6}}>
      {!screen().configured&&!screen().demo&&filter()!=="local"?<Btn id="connect-search" label="连接服务" run={()=>nav("connection")}/>:
       <Btn id="retry-search" label="重新搜索" run={()=>action("retry-search","")}/>}
      {filter()!=="local"&&<Btn id="try-local" label="只搜本地" run={()=>{filter.set("local");go();}}/>}
    </View>}
    {!entries().length&&!screen().problem&&!screen().busy&&!screen().notice&&<View style={{gap:12,paddingVertical:12}}>
      <Text style={{fontSize:19,color:paper,fontWeight:"600",numberOfLines:2}}>{"没找到「"+screen().query+"」"}</Text>
      <Text style={{color:ash,fontSize:13,lineHeight:20}}>{filter()==="all"?"可以试试歌手名，或少输入几个字。":"这次只查了"+narrow()+"，其他来源可能有这首歌。"}</Text>
      <View style={{...row,justifyContent:"flex-start",gap:8,flexWrap:"wrap"}}>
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
 </View>;
}
