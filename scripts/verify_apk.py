"""Inspect an Interlude APK without installing it."""
import hashlib
import json
from pathlib import Path
import sys
import zipfile

root = Path(__file__).resolve().parents[1]
apk = Path(sys.argv[1])
data = json.loads((root/'internal/catalog/demos.json').read_text(encoding='utf-8'))
tracks = sorted({t['Asset'] for m in data for t in m['Tracks']})
with zipfile.ZipFile(apk) as z:
    assert z.testzip() is None
    names = set(z.namelist())
    required = {'AndroidManifest.xml', 'classes.dex', 'lib/arm64-v8a/libnsgo.so', 'assets/notices/FONTS.txt', 'res/xml/network_security_config.xml'}
    missing = (required | {'assets/' + a for a in tracks}) - names
    assert not missing, missing
    elf = z.read('lib/arm64-v8a/libnsgo.so')[:64]
    assert elf[:4] == b'\x7fELF' and int.from_bytes(elf[18:20],'little') == 183
    def contains(blob, s):
        return s.encode() in blob or s.encode('utf-16-le') in blob
    manifest=z.read('AndroidManifest.xml')
    for value in ('com.shenjing023.interlude','android.permission.INTERNET','android.permission.FOREGROUND_SERVICE_MEDIA_PLAYBACK'):
        assert contains(manifest,value), value
    conf=z.read('res/xml/network_security_config.xml')
    assert contains(conf,'127.0.0.1'), 'cleartext must be scoped to loopback'
raw=apk.read_bytes()
assert b'APK Sig Block 42' in raw, 'missing APK signing block'
print(f'{len(tracks)} packaged demos; ARM64/manifest/loopback/ZIP/signature block verified')
print(hashlib.sha256(raw).hexdigest(), apk.name, len(raw))
