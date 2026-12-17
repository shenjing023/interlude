"""Matched active-playback traces of the NSGo browser renderer, not Android GPU."""
import argparse
from contextlib import contextmanager
from functools import partial
from http.server import ThreadingHTTPServer
import json
import math
import os
from pathlib import Path
import shutil
import threading

from playwright.sync_api import expect, sync_playwright
from smoke_native_sun import AppHandler

INSTRUMENT = """(() => {
 const trace={on:false,paint:[],ticks:[],mask:null};
 window.__interludePerf=trace;
 const desc=Object.getOwnPropertyDescriptor(HTMLCanvasElement.prototype,"width");
 Object.defineProperty(HTMLCanvasElement.prototype,"width",{
  configurable:desc.configurable, enumerable:desc.enumerable, get:desc.get,
  set(n) {
   if(!trace.on) return desc.set.call(this,n);
   if(!trace.mask || !trace.mask.isConnected) trace.mask=document.querySelector('[data-testid^="art-"] canvas,canvas[data-testid^="art-"]');
   if(this!==trace.mask) return desc.set.call(this,n);
   const at=performance.now();desc.set.call(this,n);
   // NSGo resets width and synchronously replays the complete drawing. The
   // next microtask is after this JavaScript task (not after GPU presentation).
   queueMicrotask(()=>{if(trace.on)trace.paint.push([at,performance.now()-at]);});
  },
 });
 const pulse=t=>{if(trace.on)trace.ticks.push(t);requestAnimationFrame(pulse)};
 requestAnimationFrame(pulse);
})()"""
SKINS=("sun","back","orbit","radio","coast","moon","catape")

@contextmanager
def serve(path):
    with ThreadingHTTPServer(("127.0.0.1",0),partial(AppHandler,directory=Path(path).resolve())) as s:
        threading.Thread(target=s.serve_forever,daemon=True).start()
        try:
            yield "http://127.0.0.1:%d/"%s.server_port
        finally:
            s.shutdown()

def pct(values,f):
    seq=sorted(values)
    at=max(0,min(len(seq)-1,math.ceil(f*len(seq))-1))
    return round(seq[at],3)

def measure(page, root, theme, span):
    page.goto(root)
    loc=page.get_by_test_id
    expect(loc("page-home")).to_be_visible(timeout=22000)
    loc("tab-settings").tap()
    loc("row-"+theme).tap()
    loc("mini-open").tap()
    expect(loc("art-"+theme)).to_be_visible()
    loc("player-play").tap()
    expect(loc("player-play")).to_have_attribute("aria-label","暂停")
    # Warm decode/caches and verify that the common Go playback clock advances.
    expect(loc("player-elapsed")).not_to_have_text("00:00",timeout=7000)
    page.wait_for_timeout(600)
    data=page.evaluate("""seconds=>new Promise(done=>{
      const q=window.__interludePerf;
      const begin=performance.now();
      q.paint=[];q.ticks=[];q.mask=null;q.on=true;
      setTimeout(()=>{q.on=false;done({p:q.paint,t:q.ticks,span:performance.now()-begin});},seconds*1000);
    })""",span)
    p,t=data["p"],data["t"]
    assert len(p)>=int(span*5), (theme,len(p), "no artwork replay captured")
    # A struggling baseline can legitimately present fewer than 15 rAF
    # callbacks per second; report its gaps instead of filtering them out.
    assert len(t)>=5,(theme,len(t),"not enough browser callbacks to summarize")
    intervals=[b-a for a,b in zip(t,t[1:])]
    return {
      "actual_trace_ms":round(data["span"],2),"art_frames":len(p),"art_updates_hz":round((len(p)-1)/((p[-1][0]-p[0][0])/1000),2),
      "canvas_replay_p50_ms":pct([x[1] for x in p],.50),
      "canvas_replay_p95_ms":pct([x[1] for x in p],.95),
      "raf_p95_ms":pct(intervals,.95),
      "raf_gaps_over_25ms":sum(i>25 for i in intervals),
      "raf_intervals":len(intervals),
    }

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--base",required=True,type=Path)
    p.add_argument("--optimized",required=True,type=Path)
    p.add_argument("--seconds",type=float,default=3)
    p.add_argument("--themes",default=",".join(SKINS))
    p.add_argument("--output",type=Path,required=True)
    a=p.parse_args()
    with serve(a.base) as base,serve(a.optimized) as opt,sync_playwright() as pw:
        browser=pw.chromium.launch(executable_path=os.environ.get("INTERLUDE_CHROMIUM") or shutil.which("chromium"),headless=True,
           args=["--no-sandbox","--disable-dev-shm-usage","--single-process","--autoplay-policy=no-user-gesture-required"])
        page=browser.new_page(viewport={"width":390,"height":844},device_scale_factor=1,is_mobile=True,has_touch=True)
        page.add_init_script(INSTRUMENT)
        results={"viewport":"390x844, DPR 1","seconds":a.seconds,"chromium":browser.version,"results":{}}
        for i,theme in enumerate(a.themes.split(",")):
            arms=[("0.6.0",base),("0.6.1",opt)]
            if i%2: arms.reverse()
            results["results"][theme]={name:measure(page,address,theme,a.seconds) for name,address in arms}
            print(theme,results["results"][theme],flush=True)
        browser.close()
    a.output.write_text(json.dumps(results,ensure_ascii=False,indent=2)+"\n")

if __name__=="__main__":
    main()
