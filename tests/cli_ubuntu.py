"""Run as root immediately after a clean installation in a disposable Ubuntu VM."""
import errno
import http.client
import os
from pathlib import Path
import pty
import re
import select
import subprocess
import tempfile
import zipfile

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or os.getuid() != 0:
    raise SystemExit("Disposable VM and root required")


def run(*args, answer=""):
    return subprocess.check_output(["sitepilot", *args], input=answer, text=True, timeout=90)


def tty(text, *args):
    master, slave = pty.openpty()
    try:
        with subprocess.Popen(["sitepilot", *args], stdin=slave, stdout=slave, stderr=slave) as proc:
            os.close(slave)
            os.write(master, text.encode())
            output = bytearray()
            while True:
                if not select.select([master], [], [], 60)[0]:
                    proc.kill()
                    raise RuntimeError("CLI timeout")
                try:
                    chunk = os.read(master, 4096)
                except OSError as e:
                    if e.errno == errno.EIO:
                        break
                    raise
                if not chunk:
                    break
                output.extend(chunk)
            assert proc.wait(timeout=10) == 0
            return output.decode()
    finally:
        os.close(master)


def status(key):
    conn = http.client.HTTPConnection("127.0.0.1", 9180, timeout=8)
    try:
        conn.request("GET", "/api", headers={"Authorization": "Bearer " + key})
        return conn.getresponse().status
    finally:
        conn.close()


def pid():
    return subprocess.check_output(["systemctl", "show", "sitepilot-edge", "-p", "MainPID", "--value"])


def visit(path="/"):
    conn = http.client.HTTPConnection("127.0.0.1", 80, timeout=5)
    try:
        conn.request("GET", path, headers={"Host": "cli.test"})
        return conn.getresponse().read()
    finally:
        conn.close()


assert Path("/etc/sitepilot/token").stat().st_mode & 0o777 == 0o600
old = run("token").strip()
assert re.fullmatch("[0-9a-f]{48}", old) and status(old) == 200
assert old not in run("menu", answer="0\n")
first = tty("1\n13\n0\n")
assert old in first and "密码管理器" in first and "127.0.0.1:19180" in first
assert old not in tty("0\n", "menu")
assert old in tty("11\n0\n", "menu")
assert "已取消" in tty("12\nno\n0\n") and run("token").strip() == old
print("PASS first login, menu, SSH instructions, token disclosure and cancellation", flush=True)
for code in "zh en es fr de pt ru ja ko ar".split():
    assert "--lang" in run("--lang",code,"--help")
    assert "127.0.0.1:19180:127.0.0.1:9180" in run("--lang",code,"tunnel")
assert "Site manager" in tty("14\n2\n0\n")
assert "Site manager" in run("--help")
assert "站点管理" in run("--lang","zh","--help")
assert "Site manager" in run("--help")
assert "站点管理" in tty("14\n1\n0\n")
assert "cli.test" not in run("list")
print("PASS ten CLI locales, persistent choice and temporary override", flush=True)
with tempfile.TemporaryDirectory() as d:
    page = Path(d) / "index.html"
    page.write_text("v1")
    run("publish", "cli.test", str(page))
    assert visit() == b"v1"
    assert "Local check passed" in run("--lang","en","verify","cli.test")
    assert "2 B" in run("capacity") and "cli.test" in tty("15\n0\n")
    before = pid()
    reset = tty("12\nRESET\n1\n0\n")
    key = run("token").strip()
    assert key != old and key in reset and old not in reset and "cli.test" in reset
    assert status(old) == 401 and status(key) == 200 and visit() == b"v1"
    assert before == pid() and int(before) > 0
    output = tty("RESET\n", "reset-token")
    current = run("token").strip()
    assert current in output and current != key and status(key) == 401 and status(current) == 200
    assert Path("/etc/sitepilot/token").stat().st_mode & 0o777 == 0o600
    print("PASS reset from menu and subcommand, old token rejected, edge PID unchanged", flush=True)
    page.write_text("v2")
    run("publish", "cli.test", str(page), answer="y\n")
    assert visit() == b"v2"
    run("rollback", "cli.test", answer="y\n")
    assert visit() == b"v1"
    run("disable", "cli.test", answer="y\n")
    try:
        assert visit() != b"v1"
    except ConnectionRefusedError:
        # The final HTTP listener closes when the last route is disabled.
        assert int(pid()) > 0
    assert "已停用  http://cli.test" in run("list")
    run("enable", "cli.test", answer="y\n")
    assert "本机验证通过" in run("verify", "cli.test")
    # A full publish, a partial edit, and an archive exported into a private folder.
    folder = Path(d)
    with zipfile.ZipFile(folder/"site.zip","w") as archive:
        archive.writestr("index.html", "homepage")
        archive.writestr("docs/index.html", "a longer article")
        archive.writestr("style.css", "body{}")
    assert "替换整个网站" in run("publish", "cli.test", str(folder/"site.zip"),answer="y\n")
    assert visit("/docs/")==b"a longer article"
    page.write_text("new article")
    assert "本机验证通过" in tty(f"16\ncli.test\n1\n{page}\ny\n0\n")
    assert visit()==b"homepage" and visit("/docs/")==b"new article"
    assert visit("/style.css")==b"body{}"
    assert "docs/index.html 与上传内容一致" in run("verify","cli.test","docs/index.html")
    previous=Path.cwd()
    os.chdir(folder)
    try:
        assert "cli.test-previous-" in tty("17\ncli.test\n2\n0\n")
        run("backup","cli.test","current")
        for version,article in [("current",b"new article"),("previous",b"a longer article")]:
            archive,=folder.glob(f"cli.test-{version}-*.zip")
            assert archive.stat().st_mode & 0o777==0o600
            with zipfile.ZipFile(archive) as z:
                assert z.testzip() is None and z.read("docs/index.html")==article
                assert z.read("style.css")==b"body{}"
    finally:
        os.chdir(previous)
    assert "校验并重载配置 · 通过" in tty("18\ny\n0\n")
    assert before==pid() and visit("/docs/")==b"new article"
    assert "CPU" in tty("19\n0\n")
    assert "cli.test" in run("monitor","week")
    assert "UTC" in tty("20\ncli.test\n0\n")
    assert "UTC" in tty("20\n\n0\n")
    print("PASS menu 19 resource metrics, menu 20 site and all logs",flush=True)
    print("PASS menu single-page change, content verification, current/previous private ZIP, reload",flush=True)
    run("remove", "cli.test", answer="cli.test\n")
    assert "cli.test" not in run("list")
print("PASS CLI publish, update, rollback, disable, enable, verify and remove")
