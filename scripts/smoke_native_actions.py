"""Phone-sized, same-source NSGo Web acceptance for Android UX changes.

This does not install an APK or emulate an Android keyboard. Exercising the
actual field's Enter/press paths here complements the nsgotest input checks.
"""
import argparse
from functools import partial
from http.server import ThreadingHTTPServer
import os
from pathlib import Path
import shutil
import threading
from urllib.parse import urlparse

from playwright.sync_api import expect, sync_playwright
from smoke_native_sun import AppHandler


def run(browser, url, evidence):
    ctx = browser.new_context(viewport={"width":390,"height":844}, is_mobile=True,
                              has_touch=True, device_scale_factor=1, reduced_motion="reduce")
    page=ctx.new_page()
    page.set_default_timeout(8000)
    errors, external=[],[]
    page.on("pageerror",lambda e:errors.append(str(e)))
    page.on("request",lambda r:external.append(r.url) if urlparse(r.url).scheme in {"http","https"} and not r.url.startswith(url) else None)
    get=page.get_by_test_id
    tap=lambda id:get(id).tap()
    def shot(id):
        if evidence:
            page.screenshot(path=str(evidence/("ux-"+id+".jpg")),quality=93)
    def enter(text):
        get("search-input").fill(text)
        get("search-input").press("Enter")
    def visible(id):
        expect(get(id)).to_be_visible()
    try:
        page.goto(url)
        visible("page-home")
        page.wait_for_function("() => document.fonts.status === 'loaded'")
        # Hardware shortcuts are delivered through NSGo scope bindings, with
        # no app-level DOM key listener. Enter is a native Input submission.
        page.keyboard.press("Control+k")
        visible("cmd-队列")
        expect(get("search-input")).to_be_focused()
        shot("commands")
        enter("／播放 日落之前")
        visible("native-player")
        expect(get("player-title")).to_have_text("日落之前")
        tap("player-like")
        visible("undo")
        bar=get("feedback").bounding_box()
        like=get("player-like").bounding_box()
        assert bar["x"]+bar["width"]<=like["x"]+1, (bar,like)
        assert bar["y"]+bar["height"]<844*110/740,bar
        shot("player-undo")
        page.keyboard.press("Control+z")
        expect(get("undo")).to_have_count(0)
        expect(get("player-like")).to_have_attribute("aria-label","喜欢此曲")
        tap("player-back")
        visible("page-result")
        expect(get("search-input")).to_have_value("日落之前")
        enter("晚潮来信")
        tap("more-d:letter")
        visible("row-play-next")
        shot("next-action")
        tap("row-play-next")
        tap("mini-queue")
        expect(page.get_by_text("下一首 · 晚潮来信",exact=True)).to_be_visible()
        shot("queued")
        tap("undo")
        expect(get("track-d:letter")).to_have_count(0)
        # Delete a non-current item and restore its precise position.
        before=page.locator('[data-testid^="track-"]').evaluate_all("(nodes)=>nodes.map(n=>n.dataset.testid)")
        page.locator('[data-testid^="drop-"]').first.tap()
        expect(page.locator('[data-testid^="track-"]')).to_have_count(len(before)-1)
        shot("queue-undo")
        tap("undo")
        after=page.locator('[data-testid^="track-"]').evaluate_all("(nodes)=>nodes.map(n=>n.dataset.testid)")
        assert before==after,(before,after)
        tap("tab-home")
        tap("row-recent")
        tap("clear-history")
        visible("empty-state")
        shot("history-undo")
        tap("undo")
        visible("track-d:sunset")
        tap("tab-search")
        tap("show-sources")
        shot("filters")
        enter("不存在的歌")
        visible("page-empty")
        tap("show-sources")
        tap("filter-local")
        visible("try-all")
        shot("local-empty")
        tap("try-all")
        visible("edit-search")
        tap("tab-settings")
        expect(get("row-connection")).to_have_count(0)
        tap("mode-live")
        visible("row-connection")
        tap("row-login")
        visible("login-connect")
        shot("login-unconfigured")
        tap("tab-search")
        enter("听海")
        visible("try-local")
        visible("connect-search")
        shot("service-error")
        tap("try-local")
        visible("try-all")
        tap("tab-local")
        tap("row-import")
        expect(get("import-consent")).to_have_count(0)
        tap("video-options")
        expect(get("import-video")).to_have_count(0)
        tap("import-consent")
        visible("import-video")
        shot("video-consent")
        tap("back")
        tap("row-import")
        expect(get("import-video")).to_have_count(0)
        expect(get("import-consent")).to_have_count(0)
        # A short device makes the home scroll independent of random theme.
        page.set_viewport_size({"width":320,"height":568})
        tap("tab-home")
        visible("home-hero")
        title=get("page-title")
        initial=title.bounding_box()["y"]
        page.mouse.move(180,290)
        page.mouse.wheel(0,205)
        expect(title).not_to_be_in_viewport()
        page.wait_for_function("""()=>{const y=document.querySelector('[data-testid=page-title]').getBoundingClientRect().y;
          window.__stableY=window.__oldY===y?(window.__stableY||0)+1:0; window.__oldY=y;
          return window.__stableY>=6&&y< -50}""")
        y=title.bounding_box()["y"]
        assert initial-y>100,(initial,y)
        shot("small-scrolled")
        tap("mini-open")
        visible("native-player")
        tap("player-back")
        visible("page-home")
        page.wait_for_function("""y=>Math.abs(document.querySelector('[data-testid=page-title]').getBoundingClientRect().y-y)<3""",arg=y)
        shot("small-return")
        got=title.bounding_box()["y"]
        print(f"PASS 320×568 scroll retained: {initial:.1f} → {y:.1f} → {got:.1f} CSS px")
        tap("tab-search")
        tap("commands")
        visible("cmd-队列")
        # IME candidates must not trigger actions until the user submits.
        get("search-input").fill("/队列")
        visible("page-search")
        get("search-input").press("Enter")
        visible("page-queue")
        assert not external,external
        assert not errors,errors
        print("PASS Ctrl+K, Enter, Ctrl+Z, focused palette, intent, player-to-results, next without interruption, queue/history undo, filters, local recovery, progressive login and consent. No external requests.")
    except Exception:
        shot("failure")
        print(page.locator("body").inner_text()[:450], errors[:3])
        raise
    finally:
        ctx.close()


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("web",type=Path)
    p.add_argument("--evidence",type=Path)
    args=p.parse_args()
    if args.evidence:
        args.evidence.mkdir(parents=True,exist_ok=True)
    with ThreadingHTTPServer(("127.0.0.1",0),partial(AppHandler,directory=args.web)) as server:
        threading.Thread(target=server.serve_forever,daemon=True).start()
        try:
            with sync_playwright() as pw:
                browser=pw.chromium.launch(executable_path=os.environ.get("INTERLUDE_CHROMIUM") or shutil.which("chromium"),
                    headless=True,args=["--no-sandbox","--disable-dev-shm-usage","--single-process"])
                run(browser,f"http://127.0.0.1:{server.server_port}/",args.evidence)
                browser.close()
        finally:
            server.shutdown()


if __name__=="__main__":
    main()
