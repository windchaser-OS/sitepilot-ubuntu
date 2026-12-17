"""Measure isolated 8 KiB HTTP sites in a throwaway, initially empty Ubuntu VM."""
import concurrent.futures
import http.client
import http.server
import json
import os
from pathlib import Path
import subprocess
import sys
import threading
import time

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or os.getuid() != 0:
    raise SystemExit("Disposable VM and root required")
if len(sys.argv) != 2 or sys.argv[1] not in ("static", "proxy"):
    raise SystemExit("Choose static or proxy, each on a separate empty VM")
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
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        if self.command == "GET":
            self.wfile.write(data)

    do_GET = do_HEAD = reply

    def log_message(self, *args):
        pass


def api(fields=None, upload=None, status=200):
    body = None
    headers = {"Authorization": "Bearer " + secret}
    if fields is not None:
        headers["Content-Type"] = "multipart/form-data; boundary=Bench123"
        body = b'--Bench123\r\nContent-Disposition: form-data; name="change"\r\n\r\n'
        body += json.dumps(fields).encode()
        if upload:
            body += b'\r\n--Bench123\r\nContent-Disposition: form-data; name="file"; filename="index.html"\r\n\r\n'
            body += upload
        body += b"\r\n--Bench123--\r\n"
    conn = http.client.HTTPConnection("127.0.0.1", 9180, timeout=120)
    try:
        conn.request("POST" if fields else "GET", "/api", body, headers)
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


def measure(sites):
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
    print(json.dumps(dict(kind=kind, sites=len(sites), domains=len(domains), passed=count,
                          seconds=round(elapsed, 3), panelMiB=mib(current[0]), edgeMiB=mib(current[1]),
                          totalMiB=mib(sum(current)), panelPeakMiB=mib(peak[0]), edgePeakMiB=mib(peak[1]),
                          configBytes=Path("/var/lib/sitepilot/Caddyfile").stat().st_size)), flush=True)


state = api()
assert not state["Sites"] and state["Edge"], "Use a fresh empty disposable VM"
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
