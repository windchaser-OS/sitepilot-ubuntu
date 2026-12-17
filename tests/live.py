"""Browser smoke test for the installed package in a disposable Ubuntu VM."""
import io
import http.client
import os
import sys
import zipfile
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
from size_panel import check_sizes
from ops_panel import try_update
from monitor_panel import panel_checks

if os.getenv("SITEPILOT_DISPOSABLE") != "yes":
    raise SystemExit("Use only with a disposable VM forwarded to 127.0.0.1:19180")

out = Path("dist")
out.mkdir(exist_ok=True)
archive = io.BytesIO()
with zipfile.ZipFile(archive, "w") as z:
    z.writestr("dist/index.html", "<h1>Blog B</h1>")
    z.writestr("dist/site.css", "body{color:teal}")

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None,
        args=["--host-resolver-rules=MAP ordinary.test 127.0.0.1, MAP www.ordinary.test 127.0.0.1"])
    page = browser.new_page(viewport={"width": 1240, "height": 960})
    page.set_default_timeout(25000)
    page.goto("http://127.0.0.1:19180/")
    loc = page.locator
    loc("#key").fill(os.environ["SITEPILOT_TEST_TOKEN"])
    loc("#login button").click()
    expect(loc("#edge")).to_have_text("网站入口已连接")
    expect(loc("#empty")).to_be_visible()
    if len(sys.argv)==2:
        assert sys.argv[1] in ("amd64","arm64")
        check_sizes(page,sys.argv[1])
        try_update(page,sys.argv[1])
        loc("#demo").click()
        expect(loc("#editSize")).to_contain_text("1 个页面")
        if sys.argv[1]=="amd64":
            loc("#editor").screenshot(path=str(out / "ubuntu-editor.png"))
        loc("#save").click()
        expect(loc("#autoCheck")).to_contain_text("本机验证通过", timeout=25000)
        expect(loc("#checkCmd")).to_contain_text("hello.test")
        if sys.argv[1]=="amd64":
            loc("#check").screenshot(path=str(out / "ubuntu-check.png"))
        loc("#check .primary").click()
        loc(".buttons").get_by_text("移除").click()
        loc("#verify").fill("hello.test")
        loc("#proceed").click()
        expect(loc("#empty")).to_be_visible()
    for domain, filename, data in [
        ("home.test", "home.html", b"<h1>Home A</h1>"),
        ("http://blog.test/", "blog.zip", archive.getvalue()),
        ("home.test", "new.html", b"<h1>Home A2</h1>"),
    ]:
        loc("#address").fill(domain)
        loc("#pageFile").set_input_files({"name": filename, "mimeType": "application/octet-stream", "buffer": data})
        if filename == "home.html" and sys.argv[1:] == ["amd64"]:
            expect(loc("#quickSize")).to_contain_text("还能新增 99 个")
            loc("#quick").screenshot(path=str(out / "ubuntu-quick.png"))
        loc("#deploy").click()
        if filename == "new.html":
            loc("#proceed").click()
        expect(loc("#autoCheck")).to_contain_text("本机验证通过", timeout=25000)
        loc("#check").screenshot(path=str(out / "verified.png"))
        loc("#check .primary").click()
    expect(loc("#total")).to_have_text("2")
    loc("#proxyMode").click()
    loc("#address").fill("api.test")
    expect(loc("#appPort")).to_have_value("3001")
    loc("#quick").screenshot(path=str(out / "proxy.png"))
    loc("#deploy").click()
    expect(loc("#details")).to_contain_text("127.0.0.1:3001")
    loc("#proceed").click()
    expect(loc("#autoCheck")).to_contain_text("本机代理入口已响应", timeout=25000)
    loc("#check").screenshot(path=str(out / "proxy-check.png"))
    loc("#check .primary").click()
    expect(loc("#proxies")).to_have_text("1")
    page.screenshot(path=str(out / "dashboard.png"), full_page=True)
    loc("#terminal").click()
    loc("#commands").screenshot(path=str(out / "commands.png"))
    loc("#commands .close").click()
    page.emulate_media(color_scheme="dark")
    expect(loc("html")).to_have_attribute("data-theme", "dark")
    page.screenshot(path=str(out / "dark.png"), full_page=True)
    page.emulate_media(color_scheme="light")
    expect(loc("html")).to_have_attribute("data-theme", "light")
    if len(sys.argv)==2:
        # Real requests pass through the second SSH forward into Caddy.
        for domain,path in [("home.test","/")]*4+[("blog.test","/"),("blog.test","/site.css")]*2+[
            ("api.test","/"),("home.test","/missing?private=redacted"),("home.test","/")]:
            conn=http.client.HTTPConnection("127.0.0.1",19080,timeout=15)
            conn.request("GET",path,headers={"Host":domain,"Accept-Encoding":"identity"})
            r=conn.getresponse()
            data=r.read()
            assert r.status==(404 if path.startswith("/missing") else 200),(domain,path,r.status)
            if domain=="home.test" and path=="/":
                assert data==b"<h1>Home A2</h1>"
            conn.close()
        panel_checks(page,sys.argv[1])
    page.set_viewport_size({"width": 390, "height": 844})
    page.screenshot(path=str(out / "mobile.png"), full_page=True)
    loc("#logout").click()
    browser.close()
print("PASS browser -> Ubuntu API -> Caddy -> verified content")
