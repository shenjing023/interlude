"""Check the app's bundled UI through its real localhost entry point.

Requires Python + Playwright. INTERLUDE_CHROMIUM may name a Chromium binary.
Pass a compiled cmd/preview binary as the only command-line argument.
"""
import os
import subprocess
import sys
import time
from playwright.sync_api import sync_playwright

THEMES = ["sun", "back", "orbit", "radio", "coast", "moon", "catape"]
STUB = """if(window===parent){window.wire=[];window.cspFailures=[];
 window.addEventListener('securitypolicyviolation', e=>cspFailures.push(e.violatedDirective+':'+e.blockedURI));
 setTimeout(()=>{window.nsgo={postMessage:s=>{const m=JSON.parse(s);window.wire.push(m);
 if(m.type==='ready')queueMicrotask(()=>window.dispatchEvent(
 new MessageEvent('message',{data:JSON.stringify({type:'state',token:m.token,index:window.full.nativeRead().index,position:0,playing:false,force:true})})));
 }}} ,420);}"""


def until(pg, expression, timeout=8):
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        if pg.evaluate(expression):
            return
        pg.wait_for_timeout(70)
    raise AssertionError({"failed":expression,"route":pg.evaluate("full.which()"),"state":pg.evaluate("full.nativeRead()"),"wire":pg.evaluate("wire.slice(-5)")})


def smoke(br, binary, key):
    h=subprocess.Popen([binary, "-style", key], stdout=subprocess.PIPE, stdin=subprocess.DEVNULL, text=True)
    try:
        url=h.stdout.readline().strip()
        if not url:
            raise AssertionError("preview server did not start")
        pg=br.new_page(viewport={'width':390,'height':820},has_touch=True,is_mobile=True)
        pg.add_init_script(STUB)
        errors=[]
        pg.on('pageerror',lambda e:errors.append(str(e)))
        pg.goto(url)
        until(pg,"window.wire.some(m=>m.type==='ready')")
        assert pg.evaluate("full.which()")==[key,'home']
        assert pg.locator('html.clean').count()==1
        assert pg.evaluate('document.documentElement.scrollWidth<=innerWidth+1')
        if key=='sun':
            original=pg.frame_locator('#original')
            original.locator('#hero').tap()
            original.locator('.list-play').tap()
        else:
            pg.locator('#home .feature').tap()
            pg.locator('#list .list-run').tap()
        until(pg,"wire.some(m=>m.type==='transport'&&m.playing)")
        token=pg.evaluate('window.__INTERLUDE__.token')
        state=pg.evaluate("full.nativeRead()")
        pg.evaluate("""m=>window.dispatchEvent(new MessageEvent('message',{data:JSON.stringify(m)}))""",dict(type='state',token=token,index=state['index'],playing=False,position=.62,force=True))
        until(pg,"Math.abs(full.nativeRead().position-.62)<.04&&!full.nativeRead().playing")
        pg.locator('.player-options').tap()
        pg.locator('#stack-box [data-full=lyrics]').tap()
        assert pg.locator('#stack .songlines button').count()==8
        pg.locator('#stack [data-line="4"]').tap()
        assert .51<pg.evaluate('full.nativeRead().position')<.55
        # Deactivating Bilibili in the real settings cannot resurrect the prototype path.
        pg.evaluate("full.providers.open('plugins')")
        disabled=pg.locator('#stack [data-full=prov-enable][data-provider=bilibili]')
        disabled.tap()
        assert disabled.get_attribute('aria-pressed')=='false'
        pg.evaluate("full.providers.open('source',{i:2})")
        assert pg.locator('#stack-box h2').inner_text()=='本地示例'
        assert pg.locator('#stack-box [data-full=pick-source]').count()==0
        pg.evaluate("full.providers.open('fallback',{i:2})")
        assert pg.evaluate("full.which()[1]")=='source'
        assert pg.locator('#stack-box [data-full=pick-source]').count()==0
        # Render all product routes through the real app shell.
        for route in pg.evaluate('full.pages.map(([k])=>k)'):
            pg.evaluate("([key,route])=>full.jump(key,route)",[key,route])
            assert pg.evaluate('full.which()')==[key,route]
        assert not errors,errors
        assert not pg.evaluate("window.cspFailures"), pg.evaluate("window.cspFailures")
        pg.close()
        print(key, "product routes + offline source label + native transport contract", flush=True)
    finally:
        h.terminate()
        h.wait(timeout=5)

if __name__=='__main__':
    with sync_playwright() as pw:
        br=pw.chromium.launch(executable_path=os.environ.get('INTERLUDE_CHROMIUM'),headless=True,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu'])
        for k in THEMES:smoke(br,sys.argv[1],k)
        br.close()
