"""Collect Android HWUI frame timings from an already prepared, authorized device.

Install each APK yourself; choose the same theme, start its built-in audio,
and leave its player open. Run this script separately on each version.
This reads only that app's frame timing; it will not install or drive any app.
"""
import argparse
import csv
import json
import math
from pathlib import Path
import re
import shutil
import subprocess
import time

def frame_rows(buffer):
    chunks=buffer.split("---PROFILEDATA---")
    items={}
    for k in range(1,len(chunks),2):
        rows=csv.DictReader(chunks[k].strip().splitlines())
        for r in rows:
            try:
                if int(r["Flags"])!=0:
                    continue
                a=int(r["IntendedVsync"])
                b=int(r["FrameCompleted"])
                deadline=int(r.get("FrameDeadline") or 0)
            except (KeyError,ValueError,TypeError):
                continue
            if a<=0 or b<=a or (b-a)>30_000_000_000:
                continue
            items[(a,b)]=(b-a,deadline>0 and deadline<2**62 and b>deadline)
    return list(items.values())

def pctl(values,x):
    vals=sorted(values)
    return vals[max(0,math.ceil(x*len(vals))-1)]

def summarize(rows):
    if len(rows)<30:
        raise ValueError("Fewer than 30 valid frames. Keep the same active player visible, with reduced motion off.")
    ms=[ns/1e6 for ns,_ in rows]
    return {
        "frames":len(rows),
        "p50_ms":round(pctl(ms,.50),3),
        "p95_ms":round(pctl(ms,.95),3),
        "over_16_67_ms":sum(x>16.67 for x in ms),
        "over_33_33_ms":sum(x>33.33 for x in ms),
        "reported_deadline_misses":sum(bool(x) for _,x in rows),
    }

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--adb",default=shutil.which("adb"),help="adb binary")
    p.add_argument("--serial",help="device serial if multiple devices are connected")
    p.add_argument("--package",default="com.shenjing023.interlude.native")
    p.add_argument("--theme",required=True,choices=["sun","back","orbit","radio","coast","moon","catape"])
    p.add_argument("--label",required=True,help="0.6.0-baseline or 0.6.1-optimized")
    p.add_argument("--seconds",default=8,type=float)
    p.add_argument("--output",required=True,type=Path)
    a=p.parse_args()
    if not a.adb:
        p.error("adb is not installed")
    if a.seconds<3 or a.seconds>30 or not re.fullmatch(r"[A-Za-z][A-Za-z0-9_.]+",a.package):
        p.error("use a valid package and 3–30 seconds")
    cmd=[a.adb]+(["-s",a.serial] if a.serial else [])
    def adb(*args):
        return subprocess.check_output([*cmd,*args],text=True)
    if adb("get-state").strip()!="device":
        p.error("no online, authorized ADB device")
    # Each poll retains the newest window's sample, deduplicated; HWUI's ring is bounded.
    device=adb("shell","getprop","ro.product.model").strip()
    sdk=adb("shell","getprop","ro.build.version.sdk").strip()
    adb("shell","dumpsys","gfxinfo",a.package,"reset")
    rows={}
    began=time.monotonic()
    while time.monotonic()-began<a.seconds:
        time.sleep(min(1.2,max(.05,a.seconds-(time.monotonic()-began))))
        raw=adb("shell","dumpsys","gfxinfo",a.package,"framestats")
        for chunk in raw.split("---PROFILEDATA---")[1::2]:
            for r in csv.DictReader(chunk.strip().splitlines()):
                if r.get("Flags")=="0" and r.get("IntendedVsync") and r.get("FrameCompleted"):
                    rows[(r["IntendedVsync"],r["FrameCompleted"])]=r
    # Reuse the single parser for real and synthetic captures.
    if not rows:
        p.error("HWUI reported no frames for this package")
    import io
    built=io.StringIO()
    first=next(iter(rows.values()))
    cols=[k for k in first if k is not None]
    w=csv.DictWriter(built,fieldnames=cols,extrasaction="ignore")
    w.writeheader();w.writerows(rows.values())
    try:
        timing=summarize(frame_rows("---PROFILEDATA---\n"+built.getvalue()+"---PROFILEDATA---"))
    except ValueError as e:
        p.error(str(e))
    o={"label":a.label,"theme":a.theme,"device_model":device,"api":sdk,"seconds":a.seconds,
       "metric":"Android HWUI IntendedVsync to FrameCompleted, not input ready-to-photon",**timing}
    a.output.write_text(json.dumps(o,ensure_ascii=False,indent=2)+"\n")
    print(json.dumps(o,ensure_ascii=False))

if __name__=="__main__":
    main()
