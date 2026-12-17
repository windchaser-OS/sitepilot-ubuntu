"""Measure routing, memory and content sizes in a throwaway, initially empty Ubuntu VM."""
import concurrent.futures
import http.client
import http.server
import io
import json
import zipfile
import os
from pathlib import Path
import subprocess
import sys
import threading
import time

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or os.getuid() != 0:
    raise SystemExit("Disposable VM and root required")
if len(sys.argv) != 2 or sys.argv[1] not in ("static", "proxy", "sizes"):
    raise SystemExit("Choose static, proxy or sizes, each on a separate empty VM")
kind = sys.argv[1]
proxy = kind == "proxy"
secret = subprocess.check_output(["sitepilot", "token"], text=True).strip()
metrics = Path("/sys/fs/cgroup/system.slice")
units = [metrics / ("sitepilot" + suffix + ".service") for suffix in ("", "-edge")]
marks = (1, 10, 50, 100, 200)


def page(host):
    return ("<h1>" + host + "</h1>").encode().ljust(8192, b" ")


class App(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def reply(self):
        data = page(self.headers["Host"])
        self.send_response(200)
        self.send_header("Content-Type","text/html")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        if self.command == "GET":
            self.wfile.write(data)

    do_GET = do_HEAD = reply

    def log_message(self, *args):
        pass


def api(fields=None, upload=None, status=200, filename="index.html",query=""):
    body = None
    headers = {"Authorization": "Bearer " + secret}
    if fields is not None:
        headers["Content-Type"] = "multipart/form-data; boundary=Bench123"
        body = b'--Bench123\r\nContent-Disposition: form-data; name="change"\r\n\r\n'
        body += json.dumps(fields).encode()
        if upload:
            body += b'\r\n--Bench123\r\nContent-Disposition: form-data; name="file"; filename="' + filename.encode() + b'"\r\n\r\n'
            body += upload
        body += b"\r\n--Bench123--\r\n"
    conn = http.client.HTTPConnection("127.0.0.1", 9180, timeout=120)
    try:
        conn.request("POST" if fields else "GET", "/api"+query, body, headers)
        res = conn.getresponse()
        reply = res.read()
        assert res.status == status, (res.status, reply[:200])
        return json.loads(reply) if status == 200 else reply.decode()
    finally:
        conn.close()


def visit(work):
    conn = http.client.HTTPConnection("127.0.0.1", 80, timeout=15)
    try:
        for domain, expected in work:
            conn.request("GET", "/", headers={"Host": domain})
            result = conn.getresponse()
            assert result.status == 200 and result.read() == page(expected), domain
    finally:
        conn.close()


expected_traffic={}
def check_counters():
    count=sum(row[0] for row in expected_traffic.values())
    for _ in range(40):
        report=api(query="?monitor=1&period=week&logs=1")
        if report["Ready"] and report["Totals"]["Requests"]>=count:
            break
        time.sleep(.4)
    totals=report["Totals"]
    assert not report["Fault"] and not report["Partial"] and report["Skipped"]==0,report["Skipped"]
    assert totals==dict(Requests=count,Views=sum(v[1] for v in expected_traffic.values()),Errors=0,
                        Received=0,Sent=sum(v[2] for v in expected_traffic.values())),totals
    assert len(report["Logs"])==min(100,count)
    for row in report["Sites"]:
        assert [row["Requests"],row["Views"],row["Sent"]]==expected_traffic[row["Name"]],row
    return totals


def measure(sites):
    capacity=api(query="?capacity=1")
    assert capacity["Used"]==len(sites) and capacity["Static"]==(0 if proxy else len(sites))
    assert not capacity["Incomplete"] and 0<=capacity["Remaining"]<=200-len(sites)
    assert capacity["Sample"]["Bytes"]==(10*1048576 if proxy else 8192)
    assert len(api(query="?operations=1")["Events"])==min(capacity["Revision"],50)
    domains = [(name, name if proxy else s["Domains"][0]) for s in sites for name in s["Domains"]]
    count = max(100, len(domains))
    requests = [domains[i % len(domains)] for i in range(count)]
    time.sleep(2)
    start = time.monotonic()
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as workers:
        list(workers.map(visit, [requests[i::4] for i in range(4)]))
    elapsed = time.monotonic() - start
    mib = lambda value: round(value / 1048576, 2)
    current = [int((u / "memory.current").read_text()) for u in units]
    peak = [int((u / "memory.peak").read_text()) for u in units]
    primary={name:s["Domains"][0] for s in sites for name in s["Domains"]}
    for domain,_ in requests:
        row=expected_traffic.setdefault(primary[domain],[0,0,0])
        row[0]+=1
        row[1]+=1
        row[2]+=8192
    totals=check_counters()
    print(json.dumps(dict(kind=kind, sites=len(sites), domains=len(domains), passed=count,
                          loggedRequests=totals["Requests"], loggedSent=totals["Sent"],
                          estimatedMore=capacity["Remaining"], limiting=capacity["Reason"],
                          seconds=round(elapsed, 3), panelMiB=mib(current[0]), edgeMiB=mib(current[1]),
                          totalMiB=mib(sum(current)), panelPeakMiB=mib(peak[0]), edgePeakMiB=mib(peak[1]),
                          configBytes=Path("/var/lib/sitepilot/Caddyfile").stat().st_size)), flush=True)


def size_trials(state):
    mib = 1048576
    for index, (transfer, size) in enumerate(((0.25, 1), (1, 10), (5, 50), (20, 99)), 1):
        domain = f"size{index}.test"
        asset = b"x" * (int(transfer * mib) - 1024)
        for version in range(1, 4):
            html = f"<h1>v{version}</h1>".encode().ljust(1024, b" ")
            package = io.BytesIO()
            with zipfile.ZipFile(package, "w", zipfile.ZIP_DEFLATED, compresslevel=1) as out:
                out.writestr("index.html", html)
                out.writestr("asset.bin", asset)
                out.writestr("other.bin", b"y" * int((size - transfer) * mib))
            data = dict(Action="create" if version == 1 else "edit", Domains=domain, HTTP=True,
                        ID="" if version == 1 else state["Sites"][-1]["ID"], Revision=state["Revision"])
            state = api(data, package.getvalue(), filename="site.zip")
            site = state["Sites"][-1]
            root = Path("/var/lib/sitepilot/www") / site["ID"]
            stored = sum(p.stat().st_size for p in root.rglob("*") if p.is_file())
            assert stored == size * mib * min(version, 2), stored
            assert len(list(root.iterdir())) == min(version, 2)
        conn = http.client.HTTPConnection("127.0.0.1", 80, timeout=60)
        traffic = 0
        try:
            for target, expected in (("/", html), ("/asset.bin", asset)):
                conn.request("GET", target, headers={"Host": domain, "Accept-Encoding": "identity"})
                res = conn.getresponse()
                payload = res.read()
                assert res.status == 200 and payload == expected
                traffic += len(payload)
        finally:
            conn.close()
        assert traffic == transfer * mib
        capacity=api(query="?capacity=1")
        measured=capacity["Sizes"][site["ID"]]
        assert measured["Current"]["Bytes"]==measured["Previous"]["Bytes"]==size*mib
        assert measured["Current"]["Pages"]==1 and measured["Current"]["Files"]==3
        expected_traffic[domain]=[2,1,traffic]
        totals=check_counters()
        print(json.dumps(dict(pageMiB=transfer, siteMiB=size, uploads=3, retainedMiB=stored/mib,
                              loggedRequests=totals["Requests"], loggedSent=totals["Sent"],
                              bodyBytes=traffic, zipBytes=len(package.getvalue()),
                              diskFreeMiB=round(capacity["Host"]["Free"]/mib,2),
                              sampleMiB=capacity["Sample"]["Bytes"]/mib, estimatedMore=capacity["Remaining"],
                              limiting=capacity["Reason"])), flush=True)


state = api()
assert not state["Sites"] and state["Edge"], "Use a fresh empty disposable VM"
if kind == "sizes":
    size_trials(state)
    sys.exit(0)
if proxy:
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 3001), App)
    threading.Thread(target=server.serve_forever, daemon=True).start()
for n in range(1, 201):
    name = f"bench{n}.test"
    data = dict(Action="create", Domains=name, HTTP=True, Port=3001 if proxy else 0, Revision=state["Revision"])
    state = api(data, None if proxy else page(name))
    if n in marks:
        measure(state["Sites"])
    if n == 1:
        for total in (20, 1):
            names = [name] + [f"alias{i}.test" for i in range(1, total)]
            state = api(dict(data, Action="edit", ID=state["Sites"][0]["ID"],
                             Domains=" ".join(names), Revision=state["Revision"]))
            if total == 20:
                measure(state["Sites"])
    if n % 10 == 0:
        print("Checked", kind, n, file=sys.stderr, flush=True)
assert "200" in api(dict(data, Domains="overlimit.test", Revision=state["Revision"]),
                    None if proxy else page("overlimit.test"), status=400)
assert len(api()["Sites"]) == 200
if proxy:
    server.shutdown()
print("Limit enforced at 200 sites", file=sys.stderr)
