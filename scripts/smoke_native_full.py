"""Exercise the actual NSGo web target at phone sizes and export visual evidence."""
import argparse
from functools import partial
from http.server import ThreadingHTTPServer
import os
from pathlib import Path
import shutil
import threading
from urllib.parse import urlparse

from playwright.sync_api import expect, sync_playwright
from smoke_native_sun import AppHandler, move_touch

THEMES = {
    "sun": "逐日", "back": "倒带", "orbit": "星环", "radio": "调频",
    "coast": "海风", "moon": "月轨", "catape": "磁带",
}

def run(browser, url, evidence):
    ctx = browser.new_context(viewport={"width":390,"height":844}, is_mobile=True, has_touch=True, device_scale_factor=1, reduced_motion="reduce")
    page = ctx.new_page()
    page.set_default_timeout(10000)
    page.add_init_script("""(() => {
      window.__nativeMedia=[];
      const play=HTMLMediaElement.prototype.play;
      HTMLMediaElement.prototype.play=function(){
        if(!window.__nativeMedia.includes(this))window.__nativeMedia.push(this);
        return play.call(this);
      };
    })()""")
    errors, external, views = [], [], set()
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: external.append(r.url) if urlparse(r.url).scheme in {"http","https"} and not r.url.startswith(url) else None)
    root = page.get_by_test_id
    show = lambda id: expect(root(id)).to_be_visible()
    tap = lambda id: root(id).tap()
    def capture(name, save=True):
        show("native-player" if name=="player" else "page-"+name)
        views.add(name)
        if evidence and save:
            page.screenshot(path=str(evidence / ("page-"+name+".jpg")), quality=91)
    def search(text):
        tap("tab-search")
        root("search-input").fill(text)
        tap("submit-search")
    def settings():
        tap("tab-settings")
        show("page-settings")
    def back():
        tap("back")
    def elapsed_near(seconds):
        page.wait_for_function("""target=>{
          const p=document.querySelector('[data-testid=player-elapsed]')?.textContent?.trim().split(':');
          return p?.length===2&&Math.abs(Number(p[0])*60+Number(p[1])-target)<=2;
        }""",arg=seconds)
    page.goto(url)
    capture("home")
    page.wait_for_function("() => document.fonts.status === 'loaded'")
    initial = page.get_by_test_id("home-hero").get_attribute("aria-label")
    tap("home-hero")
    capture("list")
    tap("tab-search")
    capture("search")
    search("晚潮来信")
    capture("result")
    tap("track-d:letter")
    capture("source")
    tap("row-bilibili")
    capture("fallback")
    tap("row-player")
    capture("player")
    expect(root("player-title")).to_have_text("晚潮来信")
    expect(root("player-source-label")).to_contain_text("B 站 · 演示试听")
    page.wait_for_function("() => window.__nativeMedia.some(m=>!m.paused&&m.currentTime>1.3)")
    tap("player-lyrics")
    capture("lyrics")
    tap("lyric-1")
    page.wait_for_function("() => window.__nativeMedia.some(m=>m.currentTime>=62.9)")
    back()
    tap("player-play")
    page.wait_for_function("() => window.__nativeMedia.every(m=>m.paused)")
    tap("player-like")
    tap("player-queue")
    capture("queue")
    show("track-d:letter")
    # Verify automatic dismissal, and keep later captures free of stale feedback.
    expect(root("feedback")).to_have_count(0,timeout=12000)
    tap("tab-home")
    tap("row-likes")
    capture("likes")
    show("track-d:letter")
    tap("tab-home")
    tap("row-recent")
    capture("recent")
    show("track-d:letter")
    search("完全不存在的曲目423")
    capture("empty")
    search("远处的灯")
    tap("track-d:lights")
    capture("blocked")
    search("晚潮来信")
    tap("more-d:letter")
    capture("song")
    tap("row-add")
    capture("add")
    tap("add-create")
    capture("create")
    root("playlist-name").fill("随身试音")
    tap("create-playlist")
    show("track-d:letter")
    settings()
    capture("settings")
    tap("row-plugins")
    capture("plugins")
    tap("row-bilibili")
    search("晚潮来信")
    tap("track-d:letter")
    show("page-source")
    expect(root("row-bilibili")).to_have_count(0)
    show("row-youtube")
    settings()
    tap("row-login")
    capture("login",False)
    tap("auth-start")
    show("demo-qr")
    capture("login")
    tap("auth-scan")
    tap("auth-approve")
    tap("auth-playlists")
    capture("cloud")
    show("row-d:created")
    tap("tab-home")
    tap("row-recommend")
    capture("recommend")
    show("row-d:radar")
    tap("tab-home")
    tap("row-daily")
    capture("daily")
    tap("tab-local")
    capture("local")
    tap("row-import")
    capture("import")
    expect(root("import-video")).to_have_count(0)
    tap("video-options")
    tap("import-consent")
    show("import-video")
    settings()
    tap("mode-live")
    tap("row-connection")
    capture("connection")
    assert len(views)==25,views
    cdp = page.context.new_cdp_session(page)
    for key,label in THEMES.items():
        settings()
        tap("row-"+key)
        tap("mini-open")
        expect(root("player-theme")).to_contain_text(label)
        art=root("art-"+key)
        expect(art).to_be_visible()
        box=art.bounding_box()
        assert box["width"]==390 and box["height"]>=800, (key,box)
        if evidence:
            page.screenshot(path=str(evidence / ("theme-"+str(list(THEMES).index(key)+1)+"-"+label+".jpg")),quality=92)
        coords=lambda x,y:(box["x"]+x*box["width"]/360,box["y"]+y*box["height"]/740)
        if key=="moon":
            move_touch(cdp,[coords(180,115),coords(280,160),coords(320,255)])
            elapsed_near(63)
        elif key=="orbit":
            move_touch(cdp,[coords(180,123),coords(288,165),coords(337,280)])
            elapsed_near(63)
        elif key=="radio":
            move_touch(cdp,[coords(107,380),coords(106,239),coords(180,213)])
            elapsed_near(126)
            move_touch(cdp,[coords(180,312)])
            expect(root("player-play")).to_have_attribute("aria-label","暂停")
            tap("player-play")
        elif key=="catape":
            move_touch(cdp,[coords(74,330),coords(142,330),coords(180,330)])
            elapsed_near(126)
        elif key=="sun":
            # Use the universal slider first; grab the sun on its newly known arc.
            slider=root("player-seek").bounding_box()
            move_touch(cdp,[(slider["x"]+slider["width"]*.25,slider["y"]+slider["height"]/2)])
            move_touch(cdp,[coords(116,209),coords(155,186),coords(180,181)])
            elapsed_near(126)
        else:
            slider=root("player-seek").bounding_box()
            move_touch(cdp,[(slider["x"]+slider["width"]*.5,slider["y"]+slider["height"]/2)])
            elapsed_near(126)
        # Layout for the next theme begins with the same Go audio session.
        expect(root("player-title")).to_have_text("晚潮来信")
        tap("player-back")

    frames=page.locator("iframe").evaluate_all("(items)=>items.filter(e=>e.offsetWidth>32&&e.offsetHeight>32).map(e=>e.src)")
    assert not frames,frames
    assert not external,external
    assert not errors,errors

    small=ctx.new_page()
    small.set_viewport_size({"width":320,"height":568})
    small.goto(url)
    expect(small.get_by_test_id("page-home")).to_be_visible()
    small.get_by_test_id("mini-open").tap()
    rect=lambda id:small.get_by_test_id(id).bounding_box()
    seek,play,queue=rect("player-seek"),rect("player-play"),rect("player-queue")
    assert seek["y"]+seek["height"]<=play["y"]+8,(seek,play)
    assert play["y"]+play["height"]<=queue["y"]+8,(play,queue)
    small.close()
    ctx.close()
    print("PASS 25 routes, 7 artwork/gesture checks, 390×844 flow and media decode, 320×568 actions; no visible iframe and no network traffic off-origin")
    print("First cold-start playlist:",initial)

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("web",type=Path)
    parser.add_argument("--evidence",type=Path)
    opts=parser.parse_args()
    if opts.evidence:
        opts.evidence.mkdir(parents=True,exist_ok=True)
    with ThreadingHTTPServer(("127.0.0.1",0),partial(AppHandler,directory=opts.web)) as server:
        threading.Thread(target=server.serve_forever,daemon=True).start()
        try:
            with sync_playwright() as pw:
                browser=pw.chromium.launch(executable_path=os.environ.get("INTERLUDE_CHROMIUM") or shutil.which("chromium"),headless=True,
                 args=["--no-sandbox","--disable-dev-shm-usage","--single-process"])
                run(browser,f"http://127.0.0.1:{server.server_port}/",opts.evidence)
                browser.close()
        finally:
            server.shutdown()
if __name__=="__main__":
    main()
