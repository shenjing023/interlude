"""Prepare a standalone legacy gallery for comparison; never regenerate the app shell."""
from pathlib import Path
import json,re
import sys

if len(sys.argv)!=3:
    raise SystemExit('usage: adapt_design.py ORIGINAL_GALLERY.html STANDALONE_OUTPUT.html')
src,dst=map(Path,sys.argv[1:])
production=Path(__file__).resolve().parents[1]/'internal/ui'
if dst.resolve().is_relative_to(production) or dst.resolve()==src.resolve():
    raise SystemExit('refusing to overwrite original input or production UI files')
x=src.read_text(encoding='utf-8')
match=re.search(r'^const data=(.*);$',x,re.M)
data=json.loads(match.group(1))
b=data['sources']
def edit(key,old,new):
    assert old in b[key],(key,old)
    b[key]=b[key].replace(old,new,1)
def inject(key,script):
    end=b[key].rfind('</script>')
    b[key]=b[key][:end]+script+'\n'+b[key][end:]
for k in ('sun','radio'):
    edit(k,'function startAudio(){','function startAudio(){if(parent!==window&&parent.__INTERLUDE__)return;')
for k in ('back','orbit'):
    edit(k,'try{audio=audio||new','if(parent===window||!parent.__INTERLUDE__)try{audio=audio||new')
    edit(k,'if(s.p>=1)switchTo(s,s.i+1);','if(s.p>=1){if(parent!==window&&parent.__INTERLUDE__)s.p=1;else switchTo(s,s.i+1);}')
for k in ('coast','moon','catape'):
    edit(k,'if(f.pos>=1)f.change(1);','if(f.pos>=1){if(parent!==window&&parent.__INTERLUDE__)f.pos=1;else f.change(1);}')
    edit(k,"t('9:41',29,28,14,ink,'left',700);","if(parent===window||!parent.__INTERLUDE__){t('9:41',29,28,14,ink,'left',700);")
    edit(k,"rect(342.3,19.5,1.7,4.2,ink,.8)","rect(342.3,19.5,1.7,4.2,ink,.8)}")
    edit(k,"rect(123,778,128,4,ink,4)","if(parent===window||!parent.__INTERLUDE__)rect(123,778,128,4,ink,4)")
    if k=='coast':
        edit(k,"rect(123,778,128,4,'#ffefcc',5);stripe","if(parent===window||!parent.__INTERLUDE__)rect(123,778,128,4,'#ffefcc',5);stripe")
edit('radio',"document.addEventListener('visibilitychange',()=>{if(document.hidden&&playing)setPlaying(false)});","document.addEventListener('visibilitychange',()=>{if(document.hidden&&playing&&(parent===window||!parent.__INTERLUDE__))setPlaying(false)});")
edit('radio','if(sec>=songs().duration)moveTo(index+1);','if(sec>=songs().duration){if(parent!==window&&parent.__INTERLUDE__)sec=songs().duration;else moveTo(index+1);}')
# Leave the art itself intact; remove the mock phone chrome in the app.
for k in ('sun','radio','back','orbit'):
    inject(k,r'''
if(parent!==window&&parent.__INTERLUDE__){
  const physical=document.createElement('style');
  physical.textContent='.phone .status,.phone .home,.phone .handle{display:none!important}';
  document.head.append(physical);
  if(document.body.dataset.mode!==undefined){
    const svg=document.querySelector('.unit.dark > svg');
    if(svg){const cover=document.createElementNS('http://www.w3.org/2000/svg','rect');
      cover.setAttribute('x','0');cover.setAttribute('y','0');cover.setAttribute('width','390');cover.setAttribute('height','51');
      cover.setAttribute('fill','#262a29');svg.append(cover);}
  }
}
''')
# The original designs remain offline and functional outside the app shell as well.
edit('sun','if(progress>=1)replaceTrack(1,true);','if(progress>=1){if(parent!==window&&parent.__INTERLUDE__)progress=1;else replaceTrack(1,true);}')
b['sun']=b['sun'].replace('SHIYIN / 01','INTERLUDE / 01')
j=json.dumps(data,ensure_ascii=False,separators=(',',':')).replace('<','\\u003c').replace('>','\\u003e')
x=x[:match.start()]+('const data='+j+';')+x[match.end():]
x=x.replace('拾音 · 七款原版全页预览','间奏 · Interlude').replace('SHIYIN','INTERLUDE').replace('拾音','间奏')
x=x.replace("if(query.has('clean'))document.documentElement.classList.add('clean');","if(query.has('clean')||window.__INTERLUDE__)document.documentElement.classList.add('clean');")
x=x.replace("const target=location.hash.slice(1).split('/');","const target=window.__INTERLUDE__?[window.__INTERLUDE__.style,'home']:location.hash.slice(1).split('/');",1)
x=x.replace('const ref=Object.create(null);','const ref=Object.assign(Object.create(null),window.__INTERLUDE__?.preferences||{});')
x=x.replace("function base(n){","function base(n){if(window.__INTERLUDE__)document.activeElement?.blur?.();")
anchor="state:()=>({source,chosen,actual:actual(),plugins:[...record().plugins]})"
assert anchor in x
x=x.replace(anchor,anchor+''',
  nativeRead:()=>({index:actual().i,position:actual().t,playing:actual().playing,queue:[...record().queue],preferences:ref,back:fullRoute!=='home'}),
  nativeApply:(state)=>{
    const n=nativeApi();if(!n||!songAt(state.index))return false;
    const old=actual(), switched=state.index!==old.i;
    if(switched){current=state.index;source='网易云';n.select(state.index,!!state.playing,'网易云音乐');$('#playerSource').textContent='网易云 ▾'}
    else if(old.playing!==!!state.playing)n.toggle();
    if(switched||Math.abs(old.t-state.position)>.006)n.seek?.(state.position);
    lastMini='';mini();return true;
  },
  nativeBack:()=>back(),notify:toast''',1)
dst.write_text(x,encoding='utf-8')
print(dst.name,dst.stat().st_size)
