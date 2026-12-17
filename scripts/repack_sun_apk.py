"""Repack the signed trial losslessly, align it, and re-sign it with the same developer cert."""
import argparse
import hashlib
from pathlib import Path
import re
import shutil
import subprocess as sp
import tempfile
import zipfile


def run(*cmd):
    return sp.check_output([str(c) for c in cmd], text=True)


def certificate(signer, apk):
    output = run(signer, "verify", "--print-certs", apk)
    digests = re.findall(r"^Signer #[0-9]+ certificate SHA-256 digest: ([0-9a-f]{64})$", output, re.M)
    if len(digests) != 1:
        raise ValueError(f"{apk}: expected one successfully verified signer")
    return digests[0]


def hashes(apk):
    with zipfile.ZipFile(apk) as z:
        if len(set(z.namelist())) != len(z.infolist()):
            raise ValueError(f"{apk}: duplicate APK entries")
        return {entry.filename: hashlib.sha256(z.read(entry)).hexdigest() for entry in z.infolist()}


def repack(source, output, tools, pem, reference=None, zopfli=False):
    if source.resolve() == output.resolve():
        raise ValueError("use a separate output path")
    signer, align = tools / "apksigner", tools / "zipalign"
    expected_cert = certificate(signer, source)
    if reference and certificate(signer, reference) != expected_cert:
        raise ValueError("original application certificate does not match the candidate")
    before = hashes(source)
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="interlude-apk-", dir=output.parent) as tmp:
        tmp = Path(tmp)
        raw, aligned, final = [tmp / name for name in ("raw.apk", "aligned.apk", "signed.apk")]
        key, cert = tmp / "key.pk8", tmp / "cert.pem"
        with zipfile.ZipFile(source) as src, zipfile.ZipFile(raw, "w", allowZip64=False) as dst:
            for entry in src.infolist():
                method = entry.compress_type
                if method not in (zipfile.ZIP_DEFLATED, zipfile.ZIP_STORED):
                    raise ValueError(f"unrecognized APK compression method: {entry.filename}")
                # Keep the original Android extraction behavior and the ZIP timestamp.
                info = zipfile.ZipInfo(entry.filename, entry.date_time)
                info.compress_type = method
                info.external_attr = entry.external_attr
                dst.writestr(info, src.read(entry), compresslevel=9)
        run(align, "-f", *(["-z"] if zopfli else []), "-P", "16", "4", raw, aligned)
        run("openssl", "pkcs8", "-topk8", "-nocrypt", "-outform", "DER", "-in", pem, "-out", key)
        run("openssl", "x509", "-in", pem, "-out", cert)
        run(signer, "sign", "--key", key, "--cert", cert, "--min-sdk-version", "28",
            "--v1-signing-enabled", "false", "--v2-signing-enabled", "true",
            "--v3-signing-enabled", "false", "--v4-signing-enabled", "false",
            "--out", final, aligned)
        run(align, "-c", "-P", "16", "4", final)
        if certificate(signer, final) != expected_cert:
            raise ValueError("repacked certificate differs from the original installer")
        if hashes(final) != before:
            raise ValueError("repacked files differ from original APK bytes")
        if final.stat().st_size >= source.stat().st_size:
            raise ValueError("lossless repack did not make the APK smaller")
        shutil.copyfile(final, output)
    print(f"Same signer and APK entries, 16 KiB library/4-byte ZIP alignment check: {output}")
    print(f"{source.stat().st_size} B -> {output.stat().st_size} B")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--tools", type=Path, required=True, help="directory with zipalign and apksigner")
    parser.add_argument("--key", type=Path, default=Path(".nsgo/android/debug.pem"))
    parser.add_argument("--reference", type=Path, help="also check that the original APK's cert matches")
    parser.add_argument("--zopfli", action="store_true", help="run Google's slower lossless optimizer")
    args = parser.parse_args()
    repack(args.source, args.output, args.tools, args.key, args.reference, args.zopfli)


if __name__ == "__main__":
    main()
