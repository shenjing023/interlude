"""Check the real NSGo WASM app in two touch browser sizes, using local MP3 fixtures."""
import argparse
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import os
import re
from pathlib import Path
import shutil
import threading
from urllib.parse import urlparse

from playwright.sync_api import expect, sync_playwright


class AppHandler(SimpleHTTPRequestHandler):
    remaining = None

    def log_message(self, *_):
        pass

    def send_head(self):
        # Chromium seeks on an MP3 through HTTP byte ranges. Python's
        # default SimpleHTTPRequestHandler ignores Range and restarts it at 0.
        wanted = self.headers.get("Range")
        path = Path(self.translate_path(self.path))
        if not wanted or path.suffix != ".mp3" or not path.is_file():
            return super().send_head()
        match = re.fullmatch(r"bytes=(\d+)-(\d*)", wanted)
        size = path.stat().st_size
        if not match:
            self.send_error(416)
            return None
        lo = int(match[1])
        hi = min(size - 1, int(match[2]) if match[2] else size - 1)
        if lo > hi:
            self.send_error(416)
            return None
        self.remaining = hi - lo + 1
        self.send_response(206)
        self.send_header("Content-Type", "audio/mpeg")
        self.send_header("Content-Range", f"bytes {lo}-{hi}/{size}")
        self.send_header("Accept-Ranges", "bytes")
        self.send_header("Content-Length", str(self.remaining))
        self.end_headers()
        f = path.open("rb")
        f.seek(lo)
        return f

    def copyfile(self, source, outputfile):
        left = self.remaining
        if left is None:
            return super().copyfile(source, outputfile)
        try:
            while left > 0 and (part := source.read(min(left, 65536))):
                outputfile.write(part)
                left -= len(part)
        except (BrokenPipeError, ConnectionResetError):
            pass


def move_touch(session, points):
    for i, (x, y) in enumerate(points):
        session.send("Input.dispatchTouchEvent", {
            "type": "touchStart" if i == 0 else "touchMove",
            "touchPoints": [{"x": round(x), "y": round(y), "id": 0}],
        })
    session.send("Input.dispatchTouchEvent", {"type": "touchEnd", "touchPoints": []})


def run(browser, url, evidence):
    page = browser.new_page(viewport={"width": 390, "height": 844}, is_mobile=True, has_touch=True, device_scale_factor=1)
    page.set_default_timeout(12000)
    page.add_init_script("""(() => {
        window.__sunMedia = [];
        const play = HTMLMediaElement.prototype.play;
        HTMLMediaElement.prototype.play = function() {
            if (!window.__sunMedia.includes(this)) window.__sunMedia.push(this);
            return play.call(this);
        };
    })()""")
    ext = []
    audio = []
    errors = []

    def request(req):
        if urlparse(req.url).scheme in {"http", "https"} and not req.url.startswith(url):
            ext.append(req.url)
    def response(res):
        if "/audio/sun-" in res.url and 200 <= res.status < 300:
            audio.append(res.url)
    page.on("request", request)
    page.on("response", response)
    page.on("pageerror", lambda err: errors.append(str(err)))

    control = lambda name: page.get_by_test_id("sun-" + name)
    page.goto(url)
    expect(control("title")).to_have_text("日落之前")
    page.wait_for_function("() => [...document.fonts].some(f => f.family.includes('Noto Serif') && f.status === 'loaded')")
    expect(control("elapsed")).to_have_text("00:00")
    expect(control("play")).to_have_attribute("aria-label", "播放")
    visible_frames = page.locator("iframe").evaluate_all(
        "(items) => items.map(e=>({src:e.src,w:e.offsetWidth,h:e.offsetHeight})).filter(e=>e.w>32 && e.h>32)"
    )
    assert not visible_frames, {"unexpected frames": visible_frames}
    canvas = control("landscape")
    box = canvas.bounding_box()
    assert box["width"] == 390, box
    assert box["height"] >= 815, box
    cdp = page.context.new_cdp_session(page)
    x = box["x"] + box["width"] * .145
    y = box["y"] + box["height"] * 278 / 740
    cue = box["x"] + box["width"] * (.145 + .71 * (82 / 228))
    move_touch(cdp, [(x, y), (x + 25, y - 10), (cue, y - 83)])
    page.wait_for_function(
        """() => /^01:2[12]$/.test(document.querySelector('[data-testid=sun-elapsed]')?.textContent?.trim() || '')"""
    )
    if evidence:
        page.screenshot(path=str(evidence / "Interlude-逐日-原生TSX网页播放器.jpg"), quality=92)
    assert not audio, "paused seek must not fetch or start an MP3"
    control("play").tap()
    expect(control("play")).to_have_attribute("aria-label", "暂停")
    page.wait_for_function(
        """() => /^01:2[45-9]$/.test(document.querySelector('[data-testid=sun-elapsed]')?.textContent?.trim() || '')""",
        timeout=12000,
    )
    assert any("sun-00" in path for path in audio), audio
    assert page.evaluate("window.__sunMedia.some(m => !m.paused && m.currentTime >= 83 && m.currentTime < 95)")
    control("play").tap()
    expect(control("play")).to_have_attribute("aria-label", "播放")
    page.wait_for_function("() => window.__sunMedia.every(m => m.paused)")
    slider = control("seek").bounding_box()
    y = slider["y"] + slider["height"] / 2
    move_touch(cdp, [(slider["x"] + slider["width"] * .4, y),
                     (slider["x"] + slider["width"] * .72, y),
                     (slider["x"] + slider["width"] * .75, y)])
    page.wait_for_function(
        """() => /^02:5[01]$/.test(document.querySelector('[data-testid=sun-elapsed]')?.textContent?.trim() || '')"""
    )
    control("next").tap()
    expect(control("title")).to_have_text("小岛失眠")
    expect(control("play")).to_have_attribute("aria-label", "播放")
    move_touch(cdp, [(340, 127), (290, 127), (180, 129), (85, 130)])
    expect(control("title")).to_have_text("晚潮来信")
    expect(control("elapsed")).to_have_text("00:00")
    assert not any("sun-01" in path or "sun-02" in path for path in audio), audio
    control("queue-open").tap()
    expect(control("queue")).to_be_visible()
    if evidence:
        page.screenshot(path=str(evidence / "Interlude-逐日-原生TSX网页歌单.jpg"), quality=92)
    control("track-0").tap()
    expect(control("title")).to_have_text("日落之前")
    expect(control("play")).to_have_attribute("aria-label", "暂停")
    control("play").tap()
    expect(control("play")).to_have_attribute("aria-label", "播放")
    assert not ext and not errors, {"external": ext, "errors": errors}
    page.close()

    small = browser.new_page(viewport={"width": 320, "height": 568}, is_mobile=True, has_touch=True)
    small.goto(url)
    for name in ("play", "seek", "queue-open"):
        v = small.get_by_test_id("sun-" + name)
        expect(v).to_be_in_viewport()
    small.get_by_test_id("sun-queue-open").tap()
    expect(small.get_by_test_id("sun-mini")).to_be_in_viewport()
    small.get_by_test_id("sun-player-open").tap()
    expect(small.get_by_test_id("sun-title")).to_have_text("日落之前")
    small.close()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("web", type=Path, help="directory produced by go tool nsgo build -target web")
    parser.add_argument("--evidence", type=Path)
    args = parser.parse_args()
    assert (args.web / "nsgo.json").is_file(), args.web
    if args.evidence:
        args.evidence.mkdir(exist_ok=True, parents=True)
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(AppHandler, directory=args.web)) as server:
        serving = threading.Thread(target=server.serve_forever, daemon=True)
        serving.start()
        try:
            with sync_playwright() as pw:
                browser = pw.chromium.launch(
                    executable_path=os.environ.get("INTERLUDE_CHROMIUM") or shutil.which("chromium"),
                    headless=True,
                    args=["--no-sandbox", "--disable-dev-shm-usage"],
                )
                run(browser, f"http://127.0.0.1:{server.server_port}/", args.evidence)
                browser.close()
        finally:
            server.shutdown()
    print("NSGo WASM · 390×844 touch flow, sampled MP3, pause-to-skip, 320×568 layout verified")


if __name__ == "__main__":
    main()
