"""Inspect content and playback manifest of the complete ARM64 Android APK."""
import hashlib
import json
from pathlib import Path
import struct
import sys
import zipfile

root = Path(__file__).resolve().parents[1]
file = Path(sys.argv[1])
catalog = json.loads((root / "internal/catalog/demos.json").read_text())
tracks = {t["Asset"] for theme in catalog for t in theme["Tracks"]}
with zipfile.ZipFile(file) as zip:
    assert zip.testzip() is None
    names = set(zip.namelist())
    expected = {"assets/"+t for t in tracks}
    assert {a for a in names if a.startswith("assets/audio/")} == expected
    for t in tracks:
        assert zip.read("assets/"+t) == (root/"resources"/t).read_bytes(), t
    for notice in ("FONTS","MP4FF","QR"):
        assert "assets/notices/"+notice+".txt" in names
    assert "assets/fonts/sun-ink.woff" not in names
    assert not any(n.endswith(".html") for n in names)
    manifest=zip.read("AndroidManifest.xml")
    for value in ("com.shenjing023.interlude.native","android.permission.INTERNET","android.permission.FOREGROUND_SERVICE_MEDIA_PLAYBACK"):
        assert value.encode() in manifest or value.encode("utf-16-le") in manifest,value
    elf=zip.read("lib/arm64-v8a/libnsgo.so")
    assert elf[:4]==b"\x7fELF" and int.from_bytes(elf[18:20],"little")==183
    # Go explicitly links Android shared object segments at 16 KiB or more.
    start=struct.unpack_from("<Q",elf,32)[0]
    entsize,count=struct.unpack_from("<HH",elf,54)
    loads=[struct.unpack_from("<IIQQQQQQ",elf,start+entsize*i) for i in range(count) if struct.unpack_from("<I",elf,start+entsize*i)[0]==1]
    assert loads and all(x[-1]>=16384 and (x[2]-x[3])%16384==0 for x in loads),loads
    assert b"github.com/Eyevinn/mp4ff" in elf and b"rsc.io/qr" in elf
    assert b"nativeui/FullApp.tsx" in elf
    atlas={a.name:a for a in (root/"resources/perf").glob("*.webp")}
    if atlas:
        assert len(atlas)==13, len(atlas)
        assert {n for n in names if n.startswith("assets/perf/")} == {"assets/perf/"+a for a in atlas}
        for name, local in atlas.items():
            assert zip.read("assets/perf/"+name)==local.read_bytes(), name

raw=file.read_bytes()
assert b"APK Sig Block 42" in raw
print(f"PASS {len(tracks)} byte-identical audio assets, native entry, QR/AAC tools, ARM64 16 KiB ELF, package/permissions and ZIP contents.")
print(hashlib.sha256(raw).hexdigest(),len(raw),file.name)
