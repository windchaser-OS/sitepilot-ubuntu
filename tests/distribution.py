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
    "SitePilot-Guide.html","SitePilot-Preview.html","SitePilot-Capacity.html"}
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
report=(root/"docs"/"benchmarks.md").read_text(encoding="utf-8")
assert entries[f"sitepilot_{version}_amd64.deb"] in report
readme=(root/"README.md").read_text(encoding="utf-8")
for link in re.findall(r"\]\(([^)]+)\)",readme):
    if "blob/packages/" in link:
        assert link.split("/")[-1] in set(entries)|{"SHA256SUMS"},link
    elif "://" not in link and not link.startswith("#"):
        assert (root/link).exists(),link

with sync_playwright() as pw:
    browser=pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
    page=browser.new_page(viewport={"width":1400,"height":980})
    page.goto((dist/"SitePilot-Guide.html").as_uri())
    assert page.locator("img").count()>=8
    assert page.evaluate("Array.from(document.images).every(i=>i.complete && i.naturalWidth>0 && i.src.startsWith('data:image/'))")
    assert page.evaluate("""[...document.querySelectorAll('a[href^="#"]')].every(
                    n=>document.getElementById(decodeURIComponent(n.hash.slice(1)))!==null)""")
    assert page.locator("table").count()>=8
    assert page.locator("nav a").count()>=8
    assert not page.locator("article").inner_text().count("~~~")
    page.screenshot(path=str(dist/"guide-view.png"))
    for width in (1440,1024,820,390,320):
        page.set_viewport_size({"width":width,"height":840})
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth"),width
    browser.close()
print("PASS release files, checksums, route measurements, internal links, images and guide layout")
