"""Drive the actual browser preview with a 390×844 touch viewport.

All catalog data and media are offline project fixtures. No HTTP requests to
NetEase, Bilibili or YouTube are needed.
"""
import os
import subprocess
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

THEMES = ('sun', 'back', 'orbit', 'radio', 'coast', 'moon', 'catape')

def button(pg,name):
    return pg.get_by_role('button',name=name,exact=True)

def smoke(browser, binary, theme, screenshot=None):
    process=subprocess.Popen([binary,'-style',theme,'-assets',str(Path('resources').resolve())],
        stdout=subprocess.PIPE,text=True)
    try:
        url=process.stdout.readline().strip()
        assert url
        p=browser.new_page(viewport={'width':390,'height':844},is_mobile=True,has_touch=True)
        p.set_default_timeout(6500)
        p.add_init_script("window.faults=[]; addEventListener('securitypolicyviolation',e=>faults.push(e.violatedDirective));")
        errors,media,external,failed=[],[],[],[]
        p.on('requestfailed',lambda x:failed.append((x.url,x.failure)))
        p.on('pageerror',lambda e:errors.append(str(e)))
        p.on('console',lambda m:print('browser-console',m.type,m.text[:320]) if m.type in ('warning','error') else None)
        p.on('response',lambda r:media.append((r.url,r.status)) if '/demo-audio/' in r.url else None)
        p.on('request',lambda r:external.append(r.url) if r.url.startswith('https://') else None)
        p.goto(url)
        assert p.locator('#device').evaluate('(el)=>[el.clientWidth,el.clientHeight]')==[390,844]
        button(p,'我的曲库').tap()
        p.get_by_role('button',name='试跑完整流程 用演示账号、三来源和内置试听，不连外部平台 ›').tap()
        p.get_by_role('heading',name='流程演示',exact=True).wait_for()
        p.get_by_role('button',name='我的歌单 已创建、收藏和空歌单 ›').tap()
        button(p,'获取演示二维码').tap()
        p.locator('.p-qr').wait_for()
        button(p,'模拟二维码过期').tap()
        p.get_by_text('二维码已过期',exact=True).wait_for()
        button(p,'重新获取二维码').tap()
        button(p,'模拟扫码').tap()
        button(p,'拒绝授权').tap()
        p.get_by_text('未授予权限',exact=True).wait_for()
        button(p,'获取演示二维码').tap()
        button(p,'模拟扫码').tap()
        button(p,'确认演示授权').tap()
        p.get_by_role('heading',name='我的歌单',exact=True).wait_for()
        p.get_by_role('button',name='留给下一首 空歌单演示 · 0 首 ›').tap()
        p.get_by_text('这里还没有歌',exact=True).wait_for()
        button(p,'返回').tap()
        p.get_by_role('button',name='海岸录音册 演示账号创建 · 逐首查找同曲来源 · 5 首 ›').tap()
        p.get_by_role('heading',name='海岸录音册',exact=True).wait_for()
        p.get_by_role('button',name='晚潮来信，网易云需会员',exact=True).tap()
        p.get_by_text('当前演示账号需会员',exact=True).wait_for()
        if screenshot:
            p.screenshot(path=str(screenshot/'flow-source-vip.jpg'),type='jpeg',quality=90)
        p.get_by_role('button',name='B 站 可播 · 原创样例 ›').tap()
        try:
            p.wait_for_function("flowState=>window.interludeDemoFlow.summary().active?.id===flowState&&window.interludeDemoFlow.summary().playing&&window.interludeDemoFlow.summary().seconds>.1",arg='letter')
        except Exception as error:
            print("PLAY DIAGNOSTICS",p.evaluate("({state:interludeDemoFlow.summary(),route:full.which(),browser:__INTERLUDE__.browser,root:__INTERLUDE__.mediaRoot,mp3:new Audio().canPlayType('audio/mpeg'),notice:document.querySelector('#prototype-toast').textContent,violations:faults,media:[...document.querySelectorAll('audio')].map(a=>({src:a.src,state:a.networkState,err:a.error?.message,current:a.currentSrc}))})"),media,failed,errors,flush=True)
            p.screenshot(path='/tmp/interlude-flow-failure.jpg',type='jpeg')
            raise error
        assert p.evaluate('interludeDemoFlow.summary().active.source')=='bilibili'
        p.wait_for_function('interludeDemoFlow.visual()')
        assert any('/demo-audio/letter' in u and status in [200,206] for u,status in media),media
        if screenshot:
            p.screenshot(path=str(screenshot/'flow-playing.jpg'),type='jpeg',quality=90)
        button(p,'歌词').tap()
        button(p.locator('#stack'),'暂停').tap()
        p.wait_for_function('!interludeDemoFlow.summary().playing')
        paused=p.evaluate('interludeDemoFlow.summary().seconds')
        button(p,'回到播放页').tap()
        p.get_by_role('button',name='B 站 · 换源',exact=True).tap()
        p.get_by_role('button',name='YouTube 可播 · 原创样例 ›').tap()
        p.wait_for_function("interludeDemoFlow.summary().active?.source==='youtube'")
        t=p.evaluate('interludeDemoFlow.summary().seconds')
        assert t>0 and abs(t-paused)<.5 and not p.evaluate('interludeDemoFlow.summary().playing'),(paused,t)
        button(p,'歌词').tap()
        button(p.locator('#stack'),'播放').tap()
        p.wait_for_function('interludeDemoFlow.summary().playing')
        assert button(p,'我们也慢一点').count()==0 # independent tracks do not share lyrics
        button(p,'天色渐渐安静').tap()
        p.wait_for_function("interludeDemoFlow.summary().seconds>90")
        button(p,'回到播放页').tap()
        button(p,'队列').tap()
        assert p.get_by_text('YouTube · 原创样例').is_visible()
        p.evaluate("full.providers.open('flow-search')")
        region=p.get_by_role('region',name='音乐应用')
        button(p,'演示一次搜索错误').tap()
        p.get_by_text('暂时没拿到搜索结果').wait_for()
        button(p,'重试搜索').tap()
        p.get_by_role('searchbox',name='歌曲或歌手').fill('没有这首')
        button(p.locator('#flow-search-form'),'搜索').tap()
        p.get_by_text('没有找到这首歌').wait_for()
        p.get_by_role('searchbox',name='歌曲或歌手').fill('小岛失眠')
        p.get_by_role('searchbox',name='歌曲或歌手').press('Enter')
        button(p,'小岛失眠，网易云未收录').wait_for()
        button(region,'B 站').tap()
        p.get_by_text('没有找到这首歌').wait_for()
        button(region,'YouTube').tap()
        button(p,'小岛失眠，YouTube · 样例').wait_for()
        button(p,'加入队列：小岛失眠').tap()
        assert p.evaluate("interludeDemoFlow.summary().queue.some(q=>q.id==='island'&&q.source==='youtube')")
        button(region,'全部').tap()
        p.get_by_role('searchbox',name='歌曲或歌手').fill('远处的灯')
        p.get_by_role('searchbox',name='歌曲或歌手').press('Enter')
        try:
            p.get_by_role('button',name='远处的灯，网易云需会员',exact=True).tap()
        except Exception as error:
            print('SEARCH DIAGNOSTICS',p.evaluate('full.which()'),p.locator('#stack').inner_text(),flush=True)
            raise error
        p.get_by_text('没有可用来源',exact=True).wait_for()
        button(p,'跳过这首').tap()
        p.evaluate("full.providers.open('flow-start')")
        p.get_by_role('button',name='推荐歌单 雷达歌单 · 模拟结果 ›').tap()
        p.get_by_role('button',name='傍晚雷达 模拟网易云推荐 · 含可换源曲目 · 3 首 ›').wait_for()
        p.evaluate("full.providers.open('flow-start')")
        p.get_by_role('button',name='每日推荐 模拟日推单曲 ›').tap()
        p.get_by_role('heading',name='每日推荐',exact=True).wait_for()
        p.evaluate("full.providers.open('flow-start')")
        p.get_by_role('button',name='海边来客 演示授权已开，不会读取真实数据 ›').tap()
        assert p.evaluate("interludeDemoFlow.summary().signedIn===false&&interludeDemoFlow.summary().active===null&&interludeDemoFlow.summary().queue.length===0")
        assert not external,external
        assert not errors,errors
        assert not p.evaluate('faults'),p.evaluate('faults')
        p.close()
        print(theme,'authorized, found cases, played offline fixture, switched, lyrics, queue, logged out',flush=True)
    finally:
        process.terminate()
        process.wait(timeout=5)

if __name__=='__main__':
    with sync_playwright() as pw:
        b=pw.chromium.launch(executable_path=os.environ.get('INTERLUDE_CHROMIUM'),headless=True,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu','--autoplay-policy=no-user-gesture-required'])
        screenshots=Path(os.environ['INTERLUDE_FLOW_SHOTS']) if os.environ.get('INTERLUDE_FLOW_SHOTS') else None
        if screenshots: screenshots.mkdir(parents=True,exist_ok=True)
        for theme in sys.argv[2:] or THEMES:smoke(b,sys.argv[1],theme,screenshots if theme=='sun' else None)
        b.close()
