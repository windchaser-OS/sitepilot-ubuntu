"""Opt-in installed 1.2.0 -> 1.3.0 test. Run only on a dedicated VM."""
import http.client
import json
import os
from pathlib import Path
import subprocess
import sys

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or os.getuid() != 0:
    raise SystemExit("Disposable VM and root required")
package = Path(sys.argv[1]).resolve(strict=True)
assert subprocess.check_output(["dpkg-query", "-W", "-f=${Version}", "sitepilot"]) == b"1.2.0"
assert subprocess.check_output(["dpkg-deb", "-f", str(package), "Version"]).strip() == b"1.3.0"
key = Path("/etc/sitepilot/token").read_bytes()
headers = {"Authorization": "Bearer " + key.decode().strip()}
conn = http.client.HTTPConnection("127.0.0.1", 9180, timeout=60)
conn.request("GET", "/api", headers=headers)
st = json.loads(conn.getresponse().read())
assert not st["Sites"]
change = dict(Action="create", Domains="upgrade.test www.upgrade.test", HTTP=True, Revision=st["Revision"])
headers["Content-Type"] = "multipart/form-data; boundary=SitePilotUpgrade"
body = b'--SitePilotUpgrade\r\nContent-Disposition: form-data; name="change"\r\n\r\n'
body += json.dumps(change).encode()
body += b'\r\n--SitePilotUpgrade\r\nContent-Disposition: form-data; name="file"; filename="index.html"\r\n\r\n'
body += b'upgrade retained\r\n--SitePilotUpgrade--\r\n'
conn.request("POST", "/api", body, headers)
response = conn.getresponse()
assert response.status == 200
response.read()
conn.close()
config = Path("/var/lib/sitepilot/Caddyfile").read_bytes()
subprocess.run(["apt-get", "install", "-y", str(package)], check=True, stdout=subprocess.DEVNULL)
subprocess.run(["sitepilot", "doctor"], check=True)
assert Path("/etc/sitepilot/token").read_bytes() == key
assert Path("/var/lib/sitepilot/Caddyfile").read_bytes() == config
conn = http.client.HTTPConnection("127.0.0.1",9180,timeout=30)
conn.request("GET","/api?capacity=1",headers=headers)
room=json.loads(conn.getresponse().read())
assert room["Static"]==room["Used"]==1 and room["Sample"]["Bytes"]==len(b"upgrade retained")
assert room["Remaining"] is not None and not room["Incomplete"]
conn.close()
assert b"upgrade.test" in subprocess.check_output(["sitepilot","capacity"])
for host in ["upgrade.test", "www.upgrade.test"]:
    conn = http.client.HTTPConnection("127.0.0.1", 80, timeout=8)
    conn.request("GET", "/", headers={"Host":host})
    assert conn.getresponse().read() == b"upgrade retained"
    conn.close()
subprocess.run(["sitepilot", "verify", "www.upgrade.test"], check=True)
subprocess.run(["sitepilot", "remove", "upgrade.test"], input=b"upgrade.test\n", check=True)
print("PASS 1.2.0 -> 1.3.0 retains routes, aliases, files and token and measures an existing release")
