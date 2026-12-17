"""Bake the bounded compositor texture assets offline from app-owned artwork."""
import argparse
import base64
import io
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
from PIL import Image
from playwright.sync_api import sync_playwright

args=argparse.ArgumentParser(description=__doc__)
args.add_argument("--only",help="comma-separated atlas names; defaults to all")
opts=args.parse_args()
subset=set(opts.only.split(",")) if opts.only else set()
root=Path(__file__).resolve().parents[1]
images=root/"resources/perf"
images.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory(prefix="interlude-atlas-") as tmp:
    script=Path(tmp)/"recipe.js"
    subprocess.run(["go","run","./cmd/perf-artwork",str(script)],cwd=root,check=True)
    with sync_playwright() as pw:
        b=pw.chromium.launch(executable_path=os.environ.get("INTERLUDE_CHROMIUM") or shutil.which("chromium"),headless=True,
                             args=["--no-sandbox","--disable-dev-shm-usage","--single-process"])
        p=b.new_page()
        p.add_script_tag(path=script)
        for kind,size,count in [("orbit",(1312,984),3),("sun",(576,564),3),("moon",(748,530),1),("dials",(1312,984),1),("moon-figure",(314,285),1),("catape",(1110,332),1),("rewind",(1080,304),1),("radio",(360,762),1),("coast",(1200,652),1)]:
            if subset and kind not in subset:
                continue
            for i in range(count):
                data=p.evaluate("""([kind,w,h,i])=>{
                 const canvas=document.createElement('canvas');canvas.width=w;canvas.height=h;
                 InterludePlate.bake(canvas.getContext('2d'),kind,i);return canvas.toDataURL('image/png').split(',')[1];
                }""",[kind,*size,i])
                im=Image.open(io.BytesIO(base64.b64decode(data)))
                name=images/f"{kind}-{i}.webp"
                draft=name.with_suffix(".tmp")
                im.save(draft,"WEBP",quality=86,method=4,exact=True)
                draft.replace(name)
                print(name.relative_to(root),name.stat().st_size)
        b.close()
