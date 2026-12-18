"""Run after guide.py. Validate the exact files distributed outside the source tree."""
from pathlib import Path
import hashlib
import json
import os
import re
import zipfile
from playwright.sync_api import sync_playwright

root=Path(__file__).resolve().parents[1]
dist=root/"dist"
version = re.search(r'^VERSION = "([0-9.]+)"', (root/"build.py").read_text(encoding="utf-8"), re.M)[1]
manifest=(dist/"SHA256SUMS").read_text(encoding="ascii").splitlines()
entries={v:k for line in manifest for k,v in [line.split("  ")]}
assert set(entries)=={f"sitepilot_{version}_{arch}.deb" for arch in ("amd64","arm64")} | {
    "SitePilot-Guide.html","SitePilot-Preview.html","SitePilot-Capacity.html","SitePilot-README.html"}
for name, digest in entries.items():
    assert hashlib.sha256((dist/name).read_bytes()).hexdigest()==digest
with zipfile.ZipFile(dist/f"SitePilot-{version}-Server.zip") as bundle:
    assert set(bundle.namelist())==set(entries)|{"SHA256SUMS"}
    for name in bundle.namelist():
        assert bundle.read(name)==(dist/name).read_bytes()
for mode in ("static","proxy"):
    rows=[json.loads(line) for line in (root/"docs"/"measurements"/f"{mode}.jsonl").read_text().splitlines()]
    assert [r["sites"] for r in rows]==[1,1,10,50,100,200]
    assert sum(r["passed"] for r in rows)==700
    assert all(r["passed"]==max(100,r["domains"]) for r in rows)
    assert all(r["loggedRequests"]==sum(x["passed"] for x in rows[:i+1]) and
               r["loggedSent"]==r["loggedRequests"]*8192 for i,r in enumerate(rows))
    assert [r["estimatedMore"] for r in rows]==[99,99,90,50,0,0]
    assert rows[-1]["limiting"]=="limit"
sizes=[json.loads(line) for line in (root/"docs"/"measurements"/"sizes.jsonl").read_text().splitlines()]
assert [r["siteMiB"] for r in sizes]==[1,10,50,99]
assert all(r["retainedMiB"]==2*r["siteMiB"] and r["bodyBytes"]==1048576*r["pageMiB"] for r in sizes)
assert sizes[-1]["sampleMiB"]==40 and sizes[-1]["limiting"]=="disk"
assert [r["estimatedMore"] for r in sizes]==[99,98,97,60]
assert all(r["loggedRequests"]==(i+1)*2 and
           r["loggedSent"]==sum(x["bodyBytes"] for x in sizes[:i+1]) for i,r in enumerate(sizes))
report=(root/"docs"/"benchmarks.md").read_text(encoding="utf-8")
for arch in ("amd64","arm64"):
    assert entries[f"sitepilot_{version}_{arch}.deb"] in report
for link in re.findall(r"\]\(([^)]+)\)",report):
    if "://" not in link and not link.startswith("#"):
        assert (root/"docs"/link).exists(),link
readme=(root/"README.md").read_text(encoding="utf-8")
assert version in readme and version in report
for expected in ["monitor-traffic.png","monitor-logs.png","sitepilot monitor","sitepilot logs","/var/lib/sitepilot/traffic.json"]:
    assert expected in readme
for link in re.findall(r"\]\(([^)]+)\)",readme):
    if "blob/packages/" in link:
        assert f"blob/packages/v{version}/" in link,link
        assert link.split("/")[-1] in set(entries)|{"SHA256SUMS"},link
    elif "://" not in link and not link.startswith("#"):
        assert (root/link).exists(),link

with sync_playwright() as pw:
    browser=pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
    page=browser.new_page(viewport={"width":1400,"height":980})
    page.goto((dist/"SitePilot-Guide.html").as_uri())
    assert page.locator("img").count()==readme.count("![")+report.count("![")>=12
    assert page.evaluate("Array.from(document.images).every(i=>i.complete && i.naturalWidth>0 && i.src.startsWith('data:image/'))")
    assert page.evaluate("""[...document.querySelectorAll('a[href^="#"]')].every(
                    n=>document.getElementById(decodeURIComponent(n.hash.slice(1)))!==null)""")
    assert page.locator("table").count()>=8
    assert page.locator("nav a").count()>=8
    assert not page.locator("article").inner_text().count("~~~")
    with page.expect_popup() as demo:
        page.locator('nav a[href="SitePilot-Preview.html#traffic"]').click(timeout=3000)
    monitor=demo.value
    monitor.locator("#trafficRows .trafficRow").first.wait_for(timeout=6000)
    assert monitor.locator("#trafficRows .trafficRow").count()==3
    assert "演示" in monitor.locator("#monitorStamp").inner_text()
    monitor.locator("#tabLogs").click()
    monitor.locator("#accessRows .logRow").first.wait_for(timeout=6000)
    monitor.close()
    for sibling, ready in [("SitePilot-Preview.html","#roomCount"), ("SitePilot-Capacity.html","#monthly"),
                           ("SitePilot-README.html","article h1")]:
        with page.expect_popup() as opening:
            page.locator(f'nav a[href="{sibling}"]').click(timeout=3500)
        linked=opening.value
        linked.locator(ready).wait_for(state="visible",timeout=6000)
        assert linked.url==(dist/sibling).as_uri()
        if sibling == "SitePilot-README.html":
            assert linked.locator("#language option").count() == 10
        linked.close()
    page.screenshot(path=str(dist/"guide-view.png"))
    for width in (1440,1024,820,390,320):
        page.set_viewport_size({"width":width,"height":840})
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth"),width
    browser.close()
print("PASS release files, checksums, route measurements, internal links, images and guide layout")
