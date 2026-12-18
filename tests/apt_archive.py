"""Verify a staged or checked-out APT branch with Python, gpg and gpgv."""
import argparse
from email.parser import BytesParser
import gzip
import hashlib
from pathlib import Path
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
VERSION = re.search(r'^VERSION = "([0-9.]+)"', (ROOT / "build.py").read_text("utf-8"), re.M)[1]
SOURCE_SHA256 = "3b82454dbc115965ce89d70ee677311a59cba4b4ead419cd3f99f3847251b918"
FINGERPRINT = "4B76723C235047BEBF6617C051DDC26E48C32640"
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("archive", type=Path)
parser.add_argument("--dist", type=Path, default=ROOT / "dist")
args = parser.parse_args()
archive = args.archive.resolve()
dist = archive / "dists/stable"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def verify(*files, valid=True, directory=archive):
    result = subprocess.run(["gpgv", "--status-fd=1", "--keyring", "./sitepilot-archive-keyring.gpg", *files],
                            cwd=directory, capture_output=True)
    if valid:
        assert result.returncode == 0, result.stderr
        assert f"[GNUPG:] VALIDSIG {FINGERPRINT} ".encode() in result.stdout
    else:
        assert result.returncode != 0 and b"[GNUPG:] BADSIG" in result.stdout, result.stdout


sources = (archive / "sitepilot.sources").read_bytes()
assert digest(sources) == SOURCE_SHA256
assert b"Signed-By:\n -----BEGIN PGP PUBLIC KEY BLOCK-----\n .\n" in sources
assert b"trusted:" not in sources.lower()
public = subprocess.run(["gpg", "--batch", "--dearmor"], input=sources.split(b"Signed-By:\n")[1]
                        .replace(b"\n .\n", b"\n\n").replace(b"\n ", b"\n").lstrip(),
                        check=True, capture_output=True).stdout
assert public == (archive / "sitepilot-archive-keyring.gpg").read_bytes()
verify("dists/stable/InRelease")
verify("dists/stable/Release.gpg", "dists/stable/Release")
release = (dist / "Release").read_bytes()
assert release in (dist / "InRelease").read_bytes()
with tempfile.TemporaryDirectory() as tmp:
    testdir = Path(tmp)
    for name in ["sitepilot-archive-keyring.gpg", "dists/stable/Release.gpg"]:
        (testdir / Path(name).name).write_bytes((archive / name).read_bytes())
    (testdir / "Release").write_bytes(release.replace(b"stable", b"broken"))
    verify("Release.gpg", "Release", valid=False, directory=testdir)

hashes = release.decode().split("SHA256:\n")[1].splitlines()
assert len(hashes) == 4
indexed = set()
for line in hashes:
    sha, size, name = line.split()
    index = dist / name
    raw = index.read_bytes()
    assert digest(raw) == sha and len(raw) == int(size)
    assert (index.parent / "by-hash/SHA256" / sha).read_bytes() == raw
    indexed.add(name)
for arch in ("amd64", "arm64"):
    prefix = f"main/binary-{arch}/Packages"
    assert {prefix, prefix + ".gz"} <= indexed
    data = (dist / prefix).read_bytes()
    assert gzip.decompress((dist / (prefix + ".gz")).read_bytes()) == data
    record = BytesParser().parsebytes(data)
    assert record["Package"] == "sitepilot" and record["Version"] == VERSION and record["Architecture"] == arch
    filename = f"sitepilot_{VERSION}_{arch}.deb"
    assert record["Filename"] == "pool/main/s/sitepilot/" + filename
    package = (archive / record["Filename"]).read_bytes()
    assert len(package) == int(record["Size"]) and digest(package) == record["SHA256"]
    assert package == (args.dist / filename).read_bytes()
    assert digest(package[:-1] + bytes([package[-1] ^ 1])) != record["SHA256"]
print("PASS signed InRelease, Release.gpg, tamper rejection, embedded key, by-hash and both debs", VERSION)
