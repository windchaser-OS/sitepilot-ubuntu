"""Only run as root in an empty, disposable Ubuntu guest after installing SitePilot."""
import http.client
import http.server
import io
import json
import os
from pathlib import Path
import subprocess
import threading
import time
import zipfile

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or os.getuid()!=0:
    raise SystemExit("Disposable empty guest required.")

auth={"Authorization":"Bearer "+Path("/etc/sitepilot/token").read_text().strip()}
home=b"<h1>Test page</h1>"
css=b"body{color:navy}"
other=b"second home"
post=b"sample data"
reply=b"accepted"
probe_marker="private-must-never-be-recorded"


def api(query="",change=None,files=None):
    headers=auth.copy()
    body=None
    if change:
        headers["Content-Type"]="multipart/form-data; boundary=TrafficTest"
        body=b'--TrafficTest\r\nContent-Disposition: form-data; name="change"\r\n\r\n'
        body+=json.dumps({"Revision":api()["Revision"],"HTTP":True,**change}).encode()
        if files:
            buf=io.BytesIO()
            with zipfile.ZipFile(buf,"w") as z:
                for name,content in files.items():
                    z.writestr(name,content)
            body+=b'\r\n--TrafficTest\r\nContent-Disposition: form-data; name="file"; filename="site.zip"\r\n\r\n'+buf.getvalue()
        body+=b"\r\n--TrafficTest--\r\n"
    conn=http.client.HTTPConnection("127.0.0.1",9180,timeout=65)
    try:
        conn.request("POST" if change else "GET","/api"+query,body,headers)
        r=conn.getresponse()
        data=r.read()
        assert r.status==200,(r.status,data[:180])
        assert probe_marker.encode() not in data
        return json.loads(data)
    finally:
        conn.close()


def visit(host,path,expected,code=200,method="GET"):
    headers={"Host":host,"X-Example":probe_marker,"Cookie":"s="+probe_marker,
             "Authorization":"Bearer "+probe_marker,"Accept-Encoding":"identity"}
    conn=http.client.HTTPConnection("127.0.0.1",80,timeout=10)
    try:
        conn.request(method,path,post if method=="POST" else None,headers)
        r=conn.getresponse()
        data=r.read()
        assert (r.status,data)==(code,expected),(host,path,r.status,len(data))
    finally:
        conn.close()


def report(count,**params):
    query="?monitor=1&period=week&logs=1"+"".join("&"+k+"="+str(v) for k,v in params.items())
    for _ in range(60):
        r=api(query)
        if r["Ready"] and r["Totals"]["Requests"]>=count and len(r["Samples"])>1:
            break
        time.sleep(.25)
    assert r["Ready"] and not r["Fault"] and r["Totals"]["Requests"]==count,r["Totals"]
    assert not r["Skipped"] and not r["Partial"],(r["Skipped"],r["Partial"])
    return r


class Backend(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        assert self.rfile.read(int(self.headers["content-length"]))==post
        self.send_response(200)
        self.send_header("Content-Type","text/plain")
        self.send_header("X-Example",probe_marker)
        self.end_headers()
        self.wfile.write(reply)
    def log_message(self,*args):
        pass


assert not api()["Sites"],"Requires empty guest"
one=api(change=dict(Action="create",Domains="number.test www.number.test"),
        files={"index.html":home,"site.css":css})["Sites"][-1]
two=api(change=dict(Action="create",Domains="other.test"),files={"index.html":other})["Sites"][-1]
proxy=api(change=dict(Action="create",Domains="api.number.test",Port=3001))["Sites"][-1]
visit("number.test","/?token="+probe_marker,home)
visit("www.number.test","/",home)
visit("www.number.test","/site.css?key="+probe_marker,css)
visit("number.test","/missing?key="+probe_marker,b"",404)
visit("number.test","/",b"",method="HEAD")
visit("other.test","/",other)
with http.server.HTTPServer(("127.0.0.1",3001),Backend) as backend:
    thread=threading.Thread(target=backend.handle_request,daemon=True)
    thread.start()
    visit("api.number.test","/submit",reply,method="POST")
    thread.join(10)
visit("api.number.test","/failure?secret="+probe_marker,b"",502)
# A first rate sample takes two ticks. Verification probes must not be counted.
for name in ("number.test","www.number.test","other.test","api.number.test"):
    api("?verify="+name)
r=report(8)
rows={s["ID"]:s for s in r["Sites"]}
assert (rows[one["ID"]]["Views"],rows[one["ID"]]["Requests"],rows[one["ID"]]["Errors"])==(2,5,1),rows
assert rows[one["ID"]]["Sent"]==2*len(home)+len(css)
assert rows[two["ID"]]["Views"]==1 and rows[two["ID"]]["Sent"]==len(other)
assert rows[proxy["ID"]]["Received"]==len(post)
assert rows[proxy["ID"]]["Sent"]==len(reply)
assert r["Totals"]==dict(Requests=8,Views=3,Errors=2,Received=len(post),Sent=2*len(home)+len(css)+len(other)+len(reply)),r["Totals"]
print("PASS known HTTP requests and bytes",r["Totals"],flush=True)
assert len(report(8,site=one["ID"],q="www.num")["Logs"])==2
assert report(8,code=5)["Logs"][0]["Status"]==502
assert report(8,code=404)["Logs"][0]["Path"]=="/missing"
assert all(h["Peer"]=="127.0.0.0/24" and "?" not in h["Path"] for h in r["Logs"])
pt=r["Samples"][-1]
assert 0<=pt["CPU"]<=100 and 0<pt["UsedRAM"]<=pt["RAM"] and 0<pt["UsedDisk"]<=pt["Disk"]
assert pt["Interfaces"]>=1 and min(pt["RX"],pt["TX"])>=0,pt
print("PASS resource sample",pt,flush=True)
def cli(*args):
    result=subprocess.check_output(["sitepilot",*args],text=True,timeout=20)
    assert probe_marker not in result
    return result
stats=cli("monitor","week")
assert "CPU" in stats and "number.test" in stats and "71 B" in stats
only=cli("logs","www.number.test")
assert "404" in only and "/missing" in only and "www.number.test" in only
assert "api.number.test" not in only and "other.test" not in only
assert "502" in cli("--lang","en","logs")
print("PASS CLI totals, masked logs and filtering by alias",flush=True)
logs=Path("/var/lib/sitepilot/access/access.log")
assert logs.stat().st_mode&0o777==0o600
assert probe_marker not in logs.read_text()
subprocess.run(["systemctl","stop","sitepilot"],check=True)
try:
    visit("other.test","/",other)
    visit("number.test","/",home)
finally:
    subprocess.run(["systemctl","start","sitepilot"],check=True)
for _ in range(50):
    try:
        api()
        break
    except OSError:
        time.sleep(.25)
r=report(10)
assert r["Totals"]["Views"]==5 and len(r["Logs"])==10
assert Path("/var/lib/sitepilot/traffic.json").stat().st_mode&0o777==0o600
print("PASS access filtering, privacy, permissions and 2 hits during panel downtime",flush=True)
for s in (one,two,proxy):
    api(change=dict(Action="delete",ID=s["ID"],Domains=s["Domains"][0]))
assert not api()["Sites"] and not api("?monitor=1&logs=1")["Logs"]
