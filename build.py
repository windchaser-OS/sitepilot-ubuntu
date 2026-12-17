"""Build Linux deb packages from Windows or Linux with stock Go and Python."""
import gzip
import hashlib
import io
import os
import pathlib
import subprocess
import sys
import tarfile
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent
os.chdir(ROOT)
OUT = ROOT / "dist"
OUT.mkdir(exist_ok=True)
VERSION = "1.3.0"
CADDY = "2.11.9"
DIGEST = {
    "amd64": "5b8cb7faf8726a2028ad96a66e54e6e81e8f361bc6175e5d22bbd997cc5177fb",
    "arm64": "5e377cff994fc9362a6fcf695c53f226cfca3a3ef85bd3a3687cf252d6310165",
}


def archive(files):
    stream = io.BytesIO()
    with tarfile.open(fileobj=stream, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        folders = {p.as_posix() for n in files for p in pathlib.PurePosixPath(n).parents if str(p) != "."}
        for folder in sorted(folders):
            info = tarfile.TarInfo("./" + folder + "/")
            info.type = tarfile.DIRTYPE
            info.mode = 0o755
            info.uname = info.gname = "root"
            tar.addfile(info)
        for name, (content, mode) in files.items():
            info = tarfile.TarInfo("./" + name)
            info.mode = mode
            info.size = len(content)
            info.uname = info.gname = "root"
            tar.addfile(info, io.BytesIO(content))
    return gzip.compress(stream.getvalue(), compresslevel=5, mtime=0)


def member(name, data):
    header = f"{name + '/':<16}{0:<12}{0:<6}{0:<6}{'100644':<8}{len(data):<10}`\n"
    return header.encode() + data + (b"\n" if len(data) % 2 else b"")


def build(arch):
    expected = DIGEST[arch]
    name = f"caddy_{CADDY}_linux_{arch}.tar.gz"
    path = OUT / name
    if not path.exists():
        urllib.request.urlretrieve(f"https://github.com/caddyserver/caddy/releases/download/v{CADDY}/{name}", path)
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError(f"Checksum mismatch: {path}")
    binary = OUT / f"sitepilot-{arch}"
    subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w",
                    "-o", str(binary), "."], check=True,
                   env=dict(os.environ, GOOS="linux", GOARCH=arch, CGO_ENABLED="0"))
    with tarfile.open(path) as upstream:
        data = {
            "usr/share/doc/sitepilot/x-net-LICENSE": ((ROOT / "packaging" / "x-net-LICENSE").read_bytes(), 0o644),
            "usr/bin/sitepilot": (binary.read_bytes(), 0o755),
            "usr/lib/sitepilot/caddy": (upstream.extractfile("caddy").read(), 0o755),
            "usr/share/doc/sitepilot/copyright": (upstream.extractfile("LICENSE").read(), 0o644),
        }

    def asset(name):
        return (ROOT / "packaging" / name).read_bytes().replace(b"\r\n", b"\n")

    for unit in ["sitepilot.service", "sitepilot-edge.service"]:
        data["lib/systemd/system/" + unit] = (asset(unit), 0o644)
    data["etc/sitepilot/ports"] = (asset("ports"), 0o644)
    size = sum((len(v[0]) + 1023) // 1024 for v in data.values())
    meta = f"""Package: sitepilot
Version: {VERSION}
Architecture: {arch}
Maintainer: SitePilot <windchaser-OS@users.noreply.github.com>
Section: web
Priority: optional
Installed-Size: {size}
Depends: adduser, ca-certificates, systemd (>= 249), init-system-helpers, util-linux
Homepage: https://github.com/windchaser-OS/sitepilot-ubuntu
Description: Local multi-domain website manager for Ubuntu
 Includes a loopback-only admin UI and Caddy {CADDY} for serving websites.
"""
    control = {"control": (meta.encode(), 0o644), "conffiles": (b"/etc/sitepilot/ports\n", 0o644)}
    for script in ["postinst", "prerm", "postrm"]:
        control[script] = (asset(script), 0o755)
    pkg = OUT / f"sitepilot_{VERSION}_{arch}.deb"
    pkg.write_bytes(b"!<arch>\n" + member("debian-binary", b"2.0\n")
                    + member("control.tar.gz", archive(control)) + member("data.tar.gz", archive(data)))
    print(pkg, hashlib.sha256(pkg.read_bytes()).hexdigest())
    return pkg


if __name__ == "__main__":
    packages = [build(target) for target in sys.argv[1:] or list(DIGEST)]
    with (OUT / "SHA256SUMS").open("w", encoding="ascii", newline="\n") as stream:
        for pkg in packages:
            print(hashlib.sha256(pkg.read_bytes()).hexdigest(), pkg.name, sep="  ", file=stream)
