"""Pass a known payload through a disposable guest's NIC in both directions."""
import http.client
import json
import os
import shlex
import subprocess
import time


def check_rates(options,key):
    assert os.getenv("SITEPILOT_DISPOSABLE")=="yes"
    assert options[-1]=="pilot@127.0.0.1"
    def report():
        conn=http.client.HTTPConnection("127.0.0.1",19180,timeout=15)
        try:
            conn.request("GET","/api?monitor=1&period=week",headers={"Authorization":"Bearer "+key})
            r=conn.getresponse()
            assert r.status==200
            return json.loads(r.read())
        finally:
            conn.close()
    first=report()
    before=first["Samples"][-1]
    assert before["Interfaces"]==1 and before["RAM"] and before["Disk"]
    probe="awk '/^MemTotal:/ {printf \"%.0f\\n\", $2*1024}' /proc/meminfo; stat -fc '%b %S' /var/lib/sitepilot/www"
    ram,blocks,block_size=subprocess.check_output(["ssh",*options,"sudo sh -c "+shlex.quote(probe)],
                                                 text=True,timeout=25).split()
    assert before["RAM"]==int(ram) and before["Disk"]==int(blocks)*int(block_size),before
    payload=os.urandom(4*1024*1024)
    result=subprocess.run(["ssh","-o","Compression=no",*options,"cat"],input=payload,stdout=subprocess.PIPE,timeout=50,check=True)
    assert result.stdout==payload
    # Wait for a sample after the transfer, even if it spanned multiple intervals.
    stamp=report()["Now"]
    for _ in range(40):
        final=report()
        if final["Samples"][-1]["At"]>stamp:
            break
        time.sleep(.35)
    points=[s for s in final["Samples"] if s["At"]>before["At"]]
    assert points and points[-1]["At"]>stamp
    for p in points:
        assert 0<=p["CPU"]<=100 and 0<p["UsedRAM"]<=p["RAM"] and 0<p["UsedDisk"]<=p["Disk"]
    approx=[round(sum(p[name]*3 for p in points)) for name in ("RX","TX")]
    # Estimate using the nominal interval. SSH, TCP and sampling jitter add overhead.
    assert all(len(payload)*.85<n<len(payload)*1.5 for n in approx),approx
    assert final["Totals"]==first["Totals"],"SSH and monitoring must not generate site hits"
    print("PASS /proc memory and statfs totals, 4 MiB each way via SSH, integrated RX/TX bytes",
          approx,"site totals unchanged",flush=True)
