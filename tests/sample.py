"""Download the guide's practice files and try a full page change and rollback."""
import io
import os
from pathlib import Path
import sys
import zipfile
from playwright.sync_api import expect, sync_playwright

dist = Path(__file__).resolve().parents[1] / "dist"
live = sys.argv[1:] == ["live"]
if live and os.getenv("SITEPILOT_DISPOSABLE") != "yes":
    raise SystemExit("Use tests/tunnel.py sample for a disposable VM")

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None,
          args=["--host-resolver-rules=MAP garden.test 127.0.0.1"])
    page = browser.new_page(viewport={"width":1220,"height":900})
    page.set_default_timeout(12000 if live else 3500)
    loc = page.locator
    page.goto((dist/"SitePilot-Guide.html").as_uri())
    inputs=[]
    for name, kind in (("garden-v1.zip","application/zip"),("news-v2.html","text/html")):
        with page.expect_download() as item:
            loc(f'a[download="{name}"]').click()
        d = item.value
        assert d.suggested_filename == name
        data = d.path().read_bytes()
        assert data == (dist/name).read_bytes()
        inputs.append({"name":name,"mimeType":kind,"buffer":data})
        d.delete()
    with zipfile.ZipFile(io.BytesIO(inputs[0]["buffer"])) as z:
        assert z.testzip() is None and sorted(z.namelist()) == ["index.html","news/index.html","site.css"]
        assert "周六" in z.read("news/index.html").decode()
    assert "周日" in inputs[1]["buffer"].decode()
    if live:
        page.goto("http://127.0.0.1:19180/")
        loc("#key").fill(os.environ["SITEPILOT_TEST_TOKEN"])
        loc("#login button").click()
        expect(loc("#edge")).to_have_text("网站入口已连接")
        visitor = browser.new_page(viewport={"width":980,"height":700})
    else:
        page.goto((dist/"SitePilot-Preview.html").as_uri())
        expect(loc("#edge")).to_contain_text("离线演示")
    row=loc("#rows .row").filter(has_text="garden.test")
    expect(row).to_have_count(0)
    loc("#address").fill("garden.test")
    loc("#pageFile").set_input_files(inputs[0])
    expect(loc("#quickSize")).to_contain_text("2 个页面")
    loc("#deploy").click()
    expect(loc("#check")).to_be_visible()
    if live:
        expect(loc("#autoCheck")).to_contain_text("本机验证通过",timeout=20000)
        visitor.goto("http://garden.test:19080/")
        visitor.locator("a").click()
        expect(visitor.locator("h1")).to_contain_text("周六")
    loc("#check .primary").click()
    expect(row.locator(".sizeLink")).to_contain_text("2 个页面")
    row.get_by_text("更新网页",exact=True).click()
    loc("#pageFile").set_input_files(inputs[1])
    loc("#quickTarget").select_option("news/index.html")
    loc("#deploy").click()
    expect(loc("#details")).to_contain_text("news/index.html")
    loc("#proceed").click()
    expect(loc("#check")).to_be_visible()
    if live:
        expect(loc("#autoCheck")).to_contain_text("news/index.html 与上传内容一致",timeout=20000)
        visitor.reload()
        expect(visitor.locator("h1")).to_contain_text("周日")
        visitor.screenshot(path=str(dist/"garden-preview.png"))
        for width in [375,320]:
            visitor.set_viewport_size({"width":width,"height":840})
            assert visitor.evaluate("document.documentElement.scrollWidth<=innerWidth")
    loc("#check .primary").click()
    row.get_by_text("回退",exact=True).click()
    loc("#proceed").click()
    expect(loc("#confirm")).not_to_be_visible()
    if live:
        visitor.reload()
        expect(visitor.locator("h1")).to_contain_text("周六")
    row.get_by_text("移除",exact=True).click()
    loc("#verify").fill("garden.test")
    loc("#proceed").click()
    expect(row).to_have_count(0)
    browser.close()
    print("PASS guide downloads, 2-page garden example, update and rollback", "Ubuntu" if live else "offline")
