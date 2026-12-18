"""Upgrade a disposable VM from 1.3.0 or 1.4.0 via a local deb or the signed APT feed."""
import http.client
import json
import os
from pathlib import Path
import subprocess
import sys
import time

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or os.getuid() != 0:
    raise SystemExit("Disposable VM and root required")
def installed():
    return subprocess.check_output(["dpkg-query", "-W", "-f=${Version}", "sitepilot"], text=True)


previous = installed()
assert previous in ("1.3.0", "1.4.0"), previous
target = "1.4.1"
package = f"sitepilot={target}"
if sys.argv[1:] != ["--apt"]:
    package = str(Path(sys.argv[1]).resolve(strict=True))
    assert subprocess.check_output(["dpkg-deb", "-f", package, "Version"], text=True).strip() == target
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
subprocess.run(["apt-get", "install", "-y", package], check=True, stdout=subprocess.DEVNULL)
assert installed() == target
subprocess.run(["sitepilot", "doctor"], check=True)
assert Path("/etc/sitepilot/token").read_bytes() == key
generated=Path("/var/lib/sitepilot/Caddyfile").read_bytes()
assert config.splitlines()[0]==generated.splitlines()[0]
assert b"log_append <site_id" in generated
if previous == "1.3.0":
    assert b"log_append <site_id" not in config
else:
    assert config == generated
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
for _ in range(30):
    conn=http.client.HTTPConnection("127.0.0.1",9180,timeout=10)
    conn.request("GET","/api?monitor=1&logs=1&period=week",headers=headers)
    stats=json.loads(conn.getresponse().read())
    conn.close()
    if stats["Totals"]["Requests"]>=2:
        break
    time.sleep(.3)
assert stats["Totals"]["Requests"] == stats["Totals"]["Views"] == 2,stats["Totals"]
assert {r["Host"] for r in stats["Logs"]}=={"upgrade.test","www.upgrade.test"}
subprocess.run(["sitepilot", "remove", "upgrade.test"], input=b"upgrade.test\n", check=True)
print(f"PASS {previous} -> {target} retains routes, aliases, files, metadata and token, verifies traffic logs")
