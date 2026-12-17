"""Run after python offline.py. Fail if a preview tries any HTTP request."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

dist = Path("dist").resolve()

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
    page = browser.new_page(viewport={"width": 1250, "height": 880})
    page.set_default_timeout(4500)
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.on("request", lambda request: errors.append(request.url) if request.url.startswith("http") else None)
    page.on("console", lambda msg: errors.append(msg.text) if msg.type == "error" else None)
    loc = page.locator
    page.goto((dist / "SitePilot-Capacity.html").as_uri())
    expect(loc("#monthly")).to_have_text("58.59 GiB")
    loc("#addGroup").click()
    expect(loc("#monthly")).to_have_text("59.33 GiB")
    loc("#resetGroups").click()
    loc("#loginLanguage").select_option("en")
    expect(loc("#budgetTitle")).to_have_text("Server sizing")
    loc("#loginLanguage").select_option("zh")
    page.screenshot(path=str(dist / "calculator.png"))
    page.goto((dist / "SitePilot-Preview.html").as_uri())
    expect(loc("#edge")).to_contain_text("离线演示")
    expect(loc("#total")).to_have_text("3")
    page.screenshot(path=str(dist / "preview.png"))
    loc("#address").fill("preview.test")
    loc("#pageFile").set_input_files({"name": "home.html","mimeType":"text/html","buffer":b"test"})
    loc("#deploy").click()
    expect(loc("#autoCheck")).to_contain_text("离线演示")
    loc("#check .primary").click()
    expect(loc("#total")).to_have_text("4")
    loc("#appLanguage").select_option("en")
    loc("#proxyMode").click()
    loc("#address").fill("demo.test")
    expect(loc("#appPort")).to_have_value("3001")
    loc("#deploy").click()
    loc("#proceed").click()
    loc("#check .primary").click()
    expect(loc("#total")).to_have_text("5")
    page.reload()
    expect(loc("#total")).to_have_text("3")
    for locale in ["en","es","fr","pt","de","ru","ko","ja","ar","zh"]:
        loc("#appLanguage").select_option(locale)
        loc("#calculator").click()
        for width in [1240, 375, 320]:
            page.set_viewport_size({"width":width,"height":850})
            assert page.evaluate("document.querySelector('#budget').scrollWidth <= document.querySelector('#budget').clientWidth+1"), locale
        loc("#budget .close").click()
    assert not errors,errors
    browser.close()
print("PASS self-contained preview, sizing, languages, reset and no HTTP requests")
