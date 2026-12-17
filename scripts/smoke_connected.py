"""Browser interaction test for the actual bundled page with test-native replies.

Does not contact any platform, install the APK, or claim the test account exists.
"""
import os
import subprocess
import sys
from playwright.sync_api import sync_playwright

THEMES=("sun","back","orbit","radio","coast","moon","catape")
WIRE="""if(parent===window){
 window.messages=[];window.errors=[];
 let auth='signed-out', active=null;
 window.nsgo={postMessage:text=>{
  const m=JSON.parse(text);messages.push(m);
  const emit=o=>queueMicrotask(()=>window.dispatchEvent(new MessageEvent('message',{data:JSON.stringify({token:m.token,...o})})));
  if(m.type==='ready'){emit({type:'state',index:window.full.nativeRead().index,position:0,playing:false,force:true});return}
  if(m.type!=='provider')return;
  const p=m.provider;
  let resp={ok:true,type:'provider',request:p.request};
  if(p.action==='config')resp={...resp,configured:true,server:'https://fixture.example'};
  if(p.action==='capabilities')resp.result={neteaseEnabled:true,youtubeEnabled:true};
  if(p.action==='auth-start'){auth='waiting';resp.result={authStatus:auth,expiresAt:9999999999};resp.qr='data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/uSoAAAAASUVORK5CYII='}
  if(p.action==='auth-status')resp.result={authStatus:auth};
  if(p.action==='netease-my')resp.result={authStatus:'connected',playlists:[{id:'fixture1',name:'我创建的歌单',count:1}]};
  if(p.action==='netease-recommend')resp.result={authStatus:'connected',playlists:[{id:'fixture2',name:'官方测试替身 · 雷达',count:1}]};
  if(p.action==='netease-playlist'||p.action==='netease-daily')resp.result={authStatus:'connected',tracks:[{title:'测试替身单曲',artist:'测试艺人'}]};
  if(p.action==='youtube-search')resp.result={videos:[{id:'M7lc1UVf-VE',title:'<img src=x onerror=boom()> ambient',channel:'Fixture'}]};
  if(p.action==='local-play'||p.action==='local-toggle')active={id:'fixturetrack',title:'本地原素材',positionMs:475,durationMs:1200,playing:p.action==='local-play'};
  if(p.action.startsWith('local-')){resp.songs=[{id:'fixturetrack',title:'本地原素材',lengthMs:1200}];resp.local=active}
  emit(resp);
 }};
 window.addEventListener('securitypolicyviolation',e=>errors.push(e.violatedDirective));
}"""

def smoke(browser,binary,key):
    h=subprocess.Popen([binary,"-style",key],stdout=subprocess.PIPE,text=True)
    try:
        p=browser.new_page(viewport={"width":390,"height":820},has_touch=True,is_mobile=True)
        p.add_init_script(WIRE)
        page_errors=[]
        p.on("pageerror",lambda e:page_errors.append(str(e)))
        p.goto(h.stdout.readline().strip())
        p.wait_for_function("messages.some(m=>m.type==='ready')")
        p.locator('#home-quick [data-full=hub]').tap()
        p.locator('#stack h2').get_by_text('我的曲库',exact=True).wait_for()
        p.locator('#stack [data-full=login]').tap()
        p.locator('#stack-box [data-full=prov-login]').tap()
        p.locator('#stack-box .p-qr').wait_for()
        p.locator('#stack-box [data-full=close]').tap()
        p.locator('#stack [data-full=cloud]').tap()
        p.get_by_text('我创建的歌单',exact=True).wait_for()
        p.locator('#stack [data-full=prov-cloud-list]').tap()
        p.get_by_text('测试替身单曲',exact=True).wait_for()
        p.locator('#stack [data-full=prov-alt]').tap()
        p.locator('#provider-search-form button').tap()
        p.locator('#stack .p-result strong').wait_for()
        assert p.locator('#stack .p-result strong').inner_text()=='<img src=x onerror=boom()> ambient'
        assert p.locator('#stack .p-result [onerror]').count()==0
        p.locator('#stack [data-full=prov-video]').tap()
        p.wait_for_function("messages.some(m=>m.provider?.action==='video'&&m.provider?.text==='M7lc1UVf-VE')")
        p.locator('#stack [data-provider=bilibili]').tap()
        p.locator('#provider-search-form input').fill('晚风')
        p.locator('#provider-search-form button').tap()
        p.locator('[data-full=prov-official]').tap()
        p.wait_for_function("messages.some(m=>m.provider?.action==='official-search'&&m.provider?.text==='晚风')")
        p.evaluate("full.providers.open('local')")
        p.locator('[data-full=prov-local-play]').tap()
        p.locator('#local-toggle').tap()
        p.wait_for_function("messages.some(m=>m.provider?.action==='local-toggle')")
        p.evaluate("full.providers.open('local-extract')")
        p.locator('#extract-form input').check()
        p.locator('#extract-form button').tap()
        p.wait_for_function("messages.some(m=>m.provider?.action==='local-import'&&m.provider?.onlyVideo&&m.provider?.confirmed)")
        assert not page_errors,page_errors
        assert not p.evaluate('errors'),p.evaluate('errors')
        p.close()
        print(key,'connected pages, sandboxed results and local import paths',flush=True)
    finally:
        h.terminate()
        h.wait(timeout=5)

if __name__=='__main__':
    with sync_playwright() as pw:
        b=pw.chromium.launch(executable_path=os.environ.get('INTERLUDE_CHROMIUM'),headless=True,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu'])
        for key in THEMES:smoke(b,sys.argv[1],key)
        b.close()
