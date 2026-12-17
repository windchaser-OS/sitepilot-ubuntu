"""Watch a real transfer change both the uplink graph and a single site's totals."""
import concurrent.futures
import http.client
import json
import os
import re
import time
from playwright.sync_api import sync_playwright, expect

if os.getenv("SITEPILOT_DISPOSABLE")!="yes":
    raise SystemExit("Use tests/tunnel.py with a disposable sizes fixture")

key=os.environ["SITEPILOT_TEST_TOKEN"]
size=20*1024**2
domain="size4.test"


def report():
    c=http.client.HTTPConnection("127.0.0.1",19180,timeout=20)
    try:
        c.request("GET","/api?monitor=1&period=week",headers={"Authorization":"Bearer "+key})
        r=c.getresponse()
        assert r.status==200
        return json.loads(r.read())
    finally:
        c.close()


def download():
    c=http.client.HTTPConnection("127.0.0.1",19080,timeout=90)
    try:
        for path,length in (("/",1024),("/asset.bin",size-1024)):
            c.request("GET",path,headers={"Host":domain,"Accept-Encoding":"identity"})
            r=c.getresponse()
            data=r.read()
            assert r.status==200 and len(data)==length
            assert (path=="/" and b"<h1>v3</h1>" in data) or data==b"x"*length
    finally:
        c.close()


before=report()
assert {s["Name"] for s in before["Sites"]}=={f"size{i}.test" for i in range(1,5)}
with sync_playwright() as pw:
    browser=pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
    page=browser.new_page(viewport={"width":1300,"height":1110})
    loc=page.locator
    page.goto("http://127.0.0.1:19180/")
    loc("#key").fill(key)
    loc("#login button").click()
    loc("#maintenance").click()
    loc("#tabTraffic").click()
    loc("#trafficPeriod").select_option("week")
    row=loc("#trafficRows .trafficRow").filter(has_text=domain)
    expect(row).to_be_visible(timeout=12000)
    loc("#monitorInfo summary").click()
    loc("#upLimit").fill("100")
    loc("#downLimit").fill("200")
    loc("#monitorInfo summary").click()
    first=loc("#monitorStamp").inner_text()
    peak=0
    with concurrent.futures.ThreadPoolExecutor(max_workers=1) as pool:
        transfer=pool.submit(download)
        start=time.monotonic()
        while time.monotonic()-start<95:
            page.wait_for_timeout(300)
            load=loc("#loadPercent").inner_text()
            match=re.search(r"↑\s+(\d+(?:\.\d+)?)%",load)
            if match and float(match[1])>peak:
                peak=float(match[1])
                if peak>=1:
                    loc("#ops").screenshot(path="dist/monitor-transfer.png")
            if transfer.done() and time.monotonic()-start>10 and peak>=1:
                break
        transfer.result(timeout=90)
    assert peak>=1,"no visible increase in network rate"
    assert loc("#monitorStamp").inner_text()!=first
    old=next(s for s in before["Sites"] if s["Name"]==domain)
    expect(row.locator("span").nth(1)).to_have_text(str(old["Requests"]+2),timeout=16000)
    expect(row.locator("span").first).to_have_text(str(old["Views"]+1))
    expect(row.locator("span").last).to_have_text(f'{(old["Sent"]+size)//1048576} MiB')
    after=report()
    for a,b in zip(before["Sites"],after["Sites"]):
        assert a["ID"]==b["ID"]
        if a["Name"]==domain:
            assert b["Sent"]-a["Sent"]==size and b["Requests"]-a["Requests"]==2 and b["Views"]-a["Views"]==1
        else:
            assert a==b
    assert after["Totals"]["Sent"]-before["Totals"]["Sent"]==size
    print("PASS live 20 MiB transfer, one more view, two more requests, other sites unchanged. Peak on a 100 Mbps reference",peak,"%")
    browser.close()
