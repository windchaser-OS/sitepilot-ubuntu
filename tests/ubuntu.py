"""Integration test for a disposable Ubuntu machine with SitePilot installed."""
import http.client
import http.server
import io
import json
import os
import pathlib
import ssl
import subprocess
import threading
import time
import zipfile

if os.getenv("SITEPILOT_DISPOSABLE") != "yes":
    raise SystemExit("Use only on a disposable machine with SITEPILOT_DISPOSABLE=yes")

auth = {"Authorization": "Bearer " + subprocess.check_output(["sitepilot", "token"], text=True).strip()}


def call(port, path="/", headers=None, body=None, ctx=None):
    conn = (http.client.HTTPSConnection("pilot.internal", 443, timeout=10, context=ctx)
            if ctx else http.client.HTTPConnection("127.0.0.1", port, timeout=75))
    if ctx:
        import socket
        conn.sock = ctx.wrap_socket(socket.create_connection(("127.0.0.1", 443), timeout=10),
                                    server_hostname="pilot.internal")
    try:
        conn.request("POST" if body else "GET", path, body, headers or {})
        res = conn.getresponse()
        return res.status, res.read()
    finally:
        conn.close()


def read():
    status, data = call(9180, "/api", auth)
    assert status == 200, data
    return json.loads(data)


def change(action, site=None, files=None, error=None, **kwargs):
    obj = {"Revision": read()["Revision"], "Action": action, "HTTP": True, **kwargs}
    if site:
        obj["ID"] = site["ID"]
    boundary = "----SitePilotTest"
    body = b'------SitePilotTest\r\nContent-Disposition: form-data; name="change"\r\n\r\n'
    body += json.dumps(obj).encode()
    if files:
        packed = io.BytesIO()
        with zipfile.ZipFile(packed, "w") as archive:
            for name, data in files.items():
                archive.writestr(name, data)
        body += b'\r\n------SitePilotTest\r\nContent-Disposition: form-data; name="file"; filename="site.zip"\r\n\r\n'
        body += packed.getvalue()
    body += b"\r\n------SitePilotTest--\r\n"
    status, data = call(9180, "/api", {**auth, "Content-Type": "multipart/form-data; boundary=" + boundary}, body)
    if error:
        assert status == 400 and error in data.decode(), (status, data)
        assert read()["Revision"] == obj["Revision"]
        return
    assert status == 200, (status, data)
    result = json.loads(data)
    assert result["Revision"] == obj["Revision"] + 1
    if action == "create":
        return result["Sites"][-1]


class Backend(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(self.path.encode())


def visit(host, path="/"):
    return call(80, path, {"Host": host})


def restart(unit):
    subprocess.run(["systemctl", "restart", unit], check=True)
    for _ in range(40):
        try:
            if read()["Edge"]:
                return
        except OSError:
            pass
        time.sleep(0.25)
    raise RuntimeError(unit)


assert call(9180, "/api")[0] == 401
assert read()["Edge"]
assert not any("pilot." in h for site in read()["Sites"] for h in site["Domains"])
a = change("create", Domains="pilot.test www.pilot.test", files={"index.html": "alpha", "assets/x": "asset"})
assert visit("www.pilot.test") == (200, b"alpha")
second = change("create", Domains="second.test", files={"site/index.html": "second", "site/assets/a.css": "style"})
assert visit("second.test") == (200, b"second")
assert visit("second.test", "/assets/a.css") == (200, b"style")
for domain in ("pilot.test", "www.pilot.test", "second.test"):
    status, payload = call(9180, "/api?verify=" + domain, auth)
    assert status == 200 and json.loads(payload)["Match"], payload
assert call(9180, "/api?verify=second.test")[0] == 401
assert call(9180, "/api?verify=unbound.test", auth)[0] == 400
change("delete", second, Domains="second.test")
print("PASS isolated sites, folder ZIP, homepage fingerprints and verification permissions", flush=True)
assert visit("pilot.test", "/assets/x") == (200, b"asset")
assert visit("pilot.test", "/absent")[0] == 404
change("create", Domains="pilot.test", Port=3001, error="已绑定")
change("edit", a, Domains="pilot.test", files={"../bad": "bad"}, error="路径")
change("edit", a, Domains="pilot.test", files={"index.html": "bravo"}, SPA=True)
assert visit("pilot.test", "/absent") == (200, b"bravo")
change("rollback", a)
assert visit("pilot.test") == (200, b"alpha")
print("PASS static, aliases, validation, SPA and rollback", flush=True)
with http.server.HTTPServer(("127.0.0.1", 443), Backend):
    change("create", Domains="pilot.internal", HTTP=False, files={"index.html": "blocked"}, error="未能加载配置")
    assert visit("pilot.test") == (200, b"alpha")
print("PASS failed reload preserves old site and revision", flush=True)
with http.server.HTTPServer(("127.0.0.1", 3001), Backend) as backend:
    threading.Thread(target=backend.serve_forever, daemon=True).start()
    proxy = change("create", Domains="api.pilot.test", Port=3001)
    assert visit("api.pilot.test", "/x?a=1") == (200, b"/x?a=1")
    change("toggle", proxy)
    assert visit("api.pilot.test", "/x?a=1")[1] != b"/x?a=1"
    assert visit("pilot.test") == (200, b"alpha")
    change("delete", proxy, Domains="api.pilot.test")
    backend.shutdown()
print("PASS reverse proxy and independent pause", flush=True)
tls = change("create", Domains="pilot.internal", HTTP=False, files={"index.html": "tls"})
root = pathlib.Path("/var/lib/sitepilot/data/caddy/pki/authorities/local/root.crt")
for _ in range(50):
    try:
        ctx = ssl.create_default_context(cafile=str(root))
        if call(443, ctx=ctx) == (200, b"tls"):
            break
    except OSError:
        pass
    time.sleep(0.3)
else:
    raise AssertionError("local TLS handshake failed")
assert visit("pilot.internal")[0] == 308
restart("sitepilot-edge")
restart("sitepilot")
assert visit("pilot.test") == (200, b"alpha")
assert call(443, ctx=ctx) == (200, b"tls")
change("delete", tls, Domains="pilot.internal")
change("delete", a, Domains="pilot.test")
print("PASS TLS, HTTPS redirect, persisted config, removal", flush=True)
records=[json.loads(line) for line in pathlib.Path("/var/lib/sitepilot/access/access.log").read_bytes().splitlines()]
assert any(r.get("host")=="pilot.internal" and r.get("status")==200 for r in records)
assert any(r.get("host")=="pilot.test" and r.get("path")=="/absent" and r.get("status")==200 for r in records)
assert not any("request" in r or "resp_headers" in r for r in records)
print("PASS HTTPS and SPA routes keep original access paths and omit raw headers")
