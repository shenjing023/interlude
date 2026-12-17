"""Check the signed ARM64 trial package. Does not verify running on Android."""
import hashlib
import re
import json
from pathlib import Path
import sys
import zipfile

root = Path(__file__).resolve().parents[1]
file = Path(sys.argv[1])
catalog = json.loads((root / "internal/catalog/demos.json").read_text())
tracks = {f'assets/{t["Asset"]}' for t in catalog[0]["Tracks"]}
with zipfile.ZipFile(file) as z:
    assert z.testzip() is None
    required = {
        "AndroidManifest.xml", "classes.dex", "lib/arm64-v8a/libnsgo.so",
        "assets/notices/FONTS.txt",
    } | tracks
    assert required <= set(z.namelist()), required - set(z.namelist())
    assert {n for n in z.namelist() if n.startswith("assets/audio/")} == tracks
    elf = z.read("lib/arm64-v8a/libnsgo.so")
    assert elf[:4] == b"\x7fELF" and int.from_bytes(elf[18:20], "little") == 183
    # Compile-time font import embeds an OpenType (OTTO) data payload.
    # Check that the release's copy is present without the duplicate asset.
    assert b"Noto Serif CJK SC" in elf and re.search(rb'registerFont\("T1RUTw', elf)
    assert "assets/fonts/sun-ink.woff" not in z.namelist()
    assert b"github.com/Eyevinn/mp4ff" not in elf and b"rsc.io/qr" not in elf
    manifest = z.read("AndroidManifest.xml")
    for value in ("com.shenjing023.interlude.pilot", "android.permission.FOREGROUND_SERVICE_MEDIA_PLAYBACK"):
        assert value.encode() in manifest or value.encode("utf-16-le") in manifest, value
    assert "res/xml/network_security_config.xml" not in z.namelist(), "pilot should not enable the old loopback policy"
raw = file.read_bytes()
assert b"APK Sig Block 42" in raw, "missing APK signature block"
print(f"{len(tracks)} sample recordings, font, ARM64, isolated package ID, media service, ZIP, signature block OK")
print(hashlib.sha256(raw).hexdigest(), file.name, len(raw))
