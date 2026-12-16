#!/usr/bin/env python3
"""Generate original ambient demo tracks; needs Python 3 and FFmpeg."""
from array import array
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import hashlib
import json
import math
import subprocess
import sys
import tempfile
import wave

ROOT = Path(__file__).resolve().parents[1]
RATE = 22050
LOOP = 16
CHORDS = ((0, 4, 7, 11), (-3, 0, 4, 7), (-5, -1, 2, 7), (-7, -3, 0, 4))
WAVE = [math.sin(i * math.tau / 4096) for i in range(4096)]


def synth(name, shape):
    seed = hashlib.sha256(shape.encode()).digest()
    key = [45, 48, 50, 53, 55][seed[0] % 5]
    offset = seed[1] % 4
    data = array('h')
    steps = []
    for j in range(32):
        chord = CHORDS[(offset + j // 8) % 4]
        notes = [key + chord[0] - 12, key + chord[(j + seed[2]) % 4] + 12, key + chord[2] + 19]
        steps.append([440 * 2 ** ((n - 69) / 12) * 4096 / RATE for n in notes])
    half = RATE // 2
    for n in range(LOOP * RATE):
        step = n // half
        phase = n % half
        fades = min(1, n/800, (LOOP * RATE - n)/1600)
        s = 0
        for lag in range(4):
            if lag > step:
                continue
            sample = phase + lag * half
            x = sample / RATE
            f0, f1, f2 = steps[step-lag]
            env = min(1, x * 35) * math.exp(-x*2.4)
            x0 = WAVE[int(f0 * sample) & 4095] * (.34 if (step-lag)%4 == 0 else .12)
            x1 = WAVE[int(f1 * sample) & 4095] * .19
            x2 = WAVE[int(f2 * sample) & 4095] * .035
            s += (x0 + x1 + x2) * env
        data.append(round(18200 * fades * max(-1., min(1., s))))
    if sys.byteorder != 'little':
        data.byteswap()
    with wave.open(str(name),'wb') as f:
        f.setparams((1,2,RATE,len(data),'NONE','not compressed'))
        f.writeframes(data.tobytes())


def run(item):
    name, t = item
    asset = ROOT / 'resources' / name
    asset.parent.mkdir(parents=True, exist_ok=True)
    duration = t['Seconds']
    with tempfile.TemporaryDirectory() as tmp:
        raw = Path(tmp) / 'loop.wav'
        synth(raw, name)
        subprocess.run([
            'ffmpeg','-hide_banner','-loglevel','error','-y','-stream_loop','-1','-i',str(raw),
            '-t',str(duration),'-af',f'afade=t=out:st={duration-.5}:d=0.5',
            '-map_metadata','-1','-c:a','libmp3lame','-b:a','24k',str(asset)
        ], check=True)
    print(asset.name, duration, flush=True)


if __name__ == '__main__':
    data = json.loads((ROOT/'internal/catalog/demos.json').read_text(encoding='utf-8'))
    tracks = {t['Asset']:t for variant in data for t in variant['Tracks']}
    with ThreadPoolExecutor(max_workers=4) as pool:
        list(pool.map(run, sorted(tracks.items())))
