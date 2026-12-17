"""Exercise Caddy's own 8 MiB rotation in an isolated guest with no sites."""
import http.client
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time

if os.getenv("SITEPILOT_DISPOSABLE")!="yes" or os.getuid()!=0:
    raise SystemExit("Only run on an initially empty disposable guest")
headers={"Authorization":"Bearer "+Path("/etc/sitepilot/token").read_text().strip()}
name="rotation.test"
folder=Path("/var/lib/sitepilot/access")
count=3000
marker="query-must-not-be-recorded"


def read(query=""):
    conn=http.client.HTTPConnection("127.0.0.1",9180,timeout=60)
    try:
        conn.request("GET","/api"+query,headers=headers)
        response=conn.getresponse()
        assert response.status==200
        return json.loads(response.read())
    finally:
        conn.close()


def check():
    for _ in range(50):
        try:
            info=read("?monitor=1&logs=1&period=week")
            if info["Ready"] and info["Totals"]["Requests"]>=count:
                break
        except OSError:
            pass
        time.sleep(.5)
    assert not info["Fault"] and not info["Partial"] and not info["Skipped"],(info["Fault"],info["Partial"],info["Skipped"])
    assert info["Totals"]==dict(Requests=count,Views=0,Errors=count,Received=0,Sent=0),info["Totals"]
    assert info["Matches"]==len(info["Logs"])==100
    assert info["Logs"][0]["Path"].startswith(f"/assets/{count-1}/")
    assert info["Logs"][-1]["Path"].startswith(f"/assets/{count-100}/")
    assert marker not in str(info)
    print("PASS exact counters and last 100 entries",info["Totals"],flush=True)


assert not read()["Sites"]
old=set(folder.glob("access-*.log"))
with tempfile.TemporaryDirectory() as work:
    page=Path(work)/"index.html"
    page.write_bytes(b"Rotation fixture")
    subprocess.run(["sitepilot","publish",name,str(page)],check=True,stdout=subprocess.DEVNULL)
# A full directory path makes the log reach the configured limit quickly.
conn=http.client.HTTPConnection("127.0.0.1",80,timeout=15)
try:
    for i in range(count):
        path=f"/assets/{i}/"+("sample-folder/"*210)+"absent.css?x="+marker
        conn.request("GET",path,headers={"Host":name,"Cookie":"x="+marker})
        res=conn.getresponse()
        data=res.read()
        assert res.status==404 and not data,(i,res.status)
        if i%500==499:
            print("Checked",i+1,"requests",flush=True)
finally:
    conn.close()
rolled=set(folder.glob("access-*.log"))-old
assert rolled, [p.name for p in folder.iterdir()]
for p in [folder/"access.log",*rolled]:
    assert p.stat().st_mode&0o777==0o600 and marker.encode() not in p.read_bytes()
print("PASS real Caddy rollover",[(p.name,p.stat().st_size) for p in rolled],flush=True)
check()
subprocess.run(["systemctl","restart","sitepilot"],check=True)
check()
subprocess.run(["sitepilot","remove",name],input=(name+"\n").encode(),check=True,stdout=subprocess.DEVNULL)
assert not read()["Sites"]
print("PASS no loss or double counting after restart",flush=True)
