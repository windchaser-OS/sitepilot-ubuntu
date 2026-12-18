"""Build the SitePilot APT branch in an empty directory using an existing signing key."""
import argparse
from email.utils import formatdate
import gzip
import hashlib
import io
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile

ROOT = Path(__file__).resolve().parents[1]
VERSION = re.search(r'^VERSION = "([0-9.]+)"', (ROOT / "build.py").read_text("utf-8"), re.M)[1]
ARCHES = ("amd64", "arm64")
URL = "https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def control(data, arch):
    """Only read the known ar/control.tar.gz layout emitted by build.py."""
    if not data.startswith(b"!<arch>\n"):
        raise ValueError("Not a deb")
    pos = 8
    while pos + 60 <= len(data):
        head = data[pos:pos + 60]
        size = int(head[48:58])
        pos += 60
        if size < 0 or pos + size > len(data):
            raise ValueError("Invalid ar member")
        if head[:16].rstrip(b" /") == b"control.tar.gz":
            with tarfile.open(fileobj=io.BytesIO(data[pos:pos + size]), mode="r:gz") as tar:
                record = tar.extractfile("./control").read().decode("utf-8").rstrip()
            fields = dict(line.split(": ", 1) for line in record.splitlines() if not line.startswith(" "))
            if (fields["Package"], fields["Version"], fields["Architecture"]) != ("sitepilot", VERSION, arch):
                raise ValueError(f"Unexpected package or architecture for {arch}")
            return record
        pos += size + size % 2
    raise ValueError("Missing control.tar.gz")


def package_index(archive, src, arch):
    name = f"sitepilot_{VERSION}_{arch}.deb"
    data = (src / name).read_bytes()
    record = control(data, arch)
    relative = "pool/main/s/sitepilot/" + name
    package = archive / relative
    package.parent.mkdir(parents=True, exist_ok=True)
    if package.exists() and package.read_bytes() != data:
        raise ValueError(f"Cannot replace a published version: {name}")
    package.write_bytes(data)
    return (f"{record}\nFilename: {relative}\nSize: {len(data)}\nSHA256: {digest(data)}\n\n").encode()


def build_indexes(archive, src):
    dist = archive / "dists/stable"
    lines = [
        "Origin: SitePilot", "Label: SitePilot", "Suite: stable", "Codename: stable",
        "Date: " + formatdate(usegmt=True), "Architectures: " + " ".join(ARCHES),
        "Components: main", "Acquire-By-Hash: yes", "SHA256:",
    ]
    for arch in ARCHES:
        plain = package_index(archive, src, arch)
        folder = dist / "main" / ("binary-" + arch)
        by_hash = folder / "by-hash/SHA256"
        by_hash.mkdir(parents=True, exist_ok=True)
        for filename, data in [("Packages", plain), ("Packages.gz", gzip.compress(plain, mtime=0))]:
            target = folder / filename
            target.write_bytes(data)
            (by_hash / digest(data)).write_bytes(data)
            lines.append(f" {digest(data)} {len(data)} {target.relative_to(dist).as_posix()}")
    release = dist / "Release"
    release.write_bytes(("\n".join(lines) + "\n").encode("ascii"))
    return release


def sign(archive, release, fingerprint, use_stdin):
    # A fingerprint selects the exact key. GnuPG handles storage and pinentry.
    def gpg(*args, data=None):
        return subprocess.run(["gpg", "--batch", *args], input=data, stdout=subprocess.PIPE,
                              cwd=release.parent, check=True).stdout

    password = None
    options = ["--local-user", fingerprint + "!", "--digest-algo", "SHA256", "--armor"]
    if use_stdin:
        password = sys.stdin.buffer.readline()
        if not password.strip():
            raise ValueError("Expected passphrase on stdin")
        options.extend(["--pinentry-mode", "loopback", "--passphrase-fd", "0"])
    for output, mode in [("InRelease", "--clearsign"), ("Release.gpg", "--detach-sign")]:
        result = gpg(*options, "--output", "-", mode, "Release", data=password)
        release.with_name(output).write_bytes(result.replace(b"\r\n", b"\n"))
    export = ["--export-options", "export-minimal", "--export", fingerprint]
    binary = gpg(*export)
    armored = gpg("--armor", *export).decode("ascii").splitlines()
    if not binary or not armored or armored[0] != "-----BEGIN PGP PUBLIC KEY BLOCK-----":
        raise ValueError("Failed to export the public key")
    (archive / "sitepilot-archive-keyring.gpg").write_bytes(binary)
    sources = ["Types: deb", "URIs: " + URL, "Suites: stable", "Components: main",
               "Architectures: " + " ".join(ARCHES), "Signed-By:"]
    sources.extend(" " + (s or ".") for s in armored)
    target = archive / "sitepilot.sources"
    target.write_bytes(("\n".join(sources) + "\n").encode("ascii"))
    print(digest(target.read_bytes()), target.name)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--key", required=True, help="full signing key fingerprint")
    parser.add_argument("--dist", type=Path, default=ROOT / "dist")
    parser.add_argument("--previous", type=Path, help="previous apt branch to retain immutable downloads")
    parser.add_argument("--passphrase-stdin", action="store_true", help="read one passphrase line from a pipe")
    opts = parser.parse_args()
    if not re.fullmatch(r"[A-Fa-f0-9]{40}", opts.key):
        parser.error("--key needs the complete signing key fingerprint")
    archive = opts.output.resolve()
    archive.mkdir(parents=True, exist_ok=True)
    if any(archive.iterdir()):
        parser.error("output directory must be empty")
    if opts.previous:
        for pattern in ["pool/main/s/sitepilot/sitepilot_*_*.deb", "dists/stable/main/binary-*/by-hash/SHA256/*"]:
            for source in opts.previous.glob(pattern):
                target = archive / source.relative_to(opts.previous)
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, target)
    release = build_indexes(archive, opts.dist)
    sign(archive, release, opts.key.upper(), opts.passphrase_stdin)


if __name__ == "__main__":
    main()
