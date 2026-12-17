"""Check a populated capacity.py guest via SSH without submitting any changes."""
import os
import re
import sys
from playwright.sync_api import sync_playwright, expect
from size_panel import bundle

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or len(sys.argv) != 2:
    raise SystemExit("Use tests/tunnel.py only for isolated capacity.py guests")
mode = sys.argv[1]
assert mode in ("static", "proxy-down", "proxy-up", "sizes")

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
    page = browser.new_page(viewport={"width": 1240, "height": 920})
    loc = page.locator
    errors, posts = [], []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: posts.append(r.url) if r.method == "POST" else None)
    page.goto("http://127.0.0.1:19180/")
    loc("#key").fill(os.environ["SITEPILOT_TEST_TOKEN"])
    loc("#login button").click()
    expect(loc("#edge")).to_have_text("网站入口已连接", timeout=20000)
    if mode == "sizes":
        expect(loc("#total")).to_have_text("4")
        expect(loc("#roomBasis")).to_contain_text("40 MiB")
        expect(loc("#roomCount")).to_have_text(re.compile(r"^[1-9]\d?$"))
        expect(loc("#roomReason")).to_contain_text("磁盘")
        baseline = int(loc("#roomCount").inner_text())
        page.screenshot(path="dist/disk-limit.png", full_page=True)
        loc("#address").fill("extra.test")
        file = loc("#pageFile")
        file.set_input_files(bundle({"index.html": b"x", "asset.bin": b"x"*(99*1048576-1)}))
        expect(loc("#quickSize")).to_contain_text("99 MiB")
        expect(loc("#quickSize")).to_contain_text("磁盘")
        large = int(re.search(r"还能新增 (\d+)", loc("#quickSize").inner_text())[1])
        file.set_input_files({"name":"tiny.html", "mimeType":"text/html", "buffer":b"tiny"})
        expect(loc("#quickSize")).to_contain_text("还能新增 95 个")
        file.set_input_files(bundle({"index.html":b"1", "asset.bin":b"x"*(100*1048576)}))
        expect(loc("#quickSize")).to_contain_text("100 MiB")
        assert 0 < large < baseline < 95
        print(f"PASS 4 real sites, average 40 MiB -> {baseline}, after 99 MiB -> {large}, after tiny HTML -> 95, oversize detected")
    else:
        expect(loc("#total")).to_have_text("200", timeout=15000)
        expect(loc("#roomCount")).to_have_text("0", timeout=25000)
        expect(loc("#roomReason")).to_contain_text("站点上限")
        loc("#maintenance").click()
        expect(loc("#opsSites .opsSite")).to_have_count(200)
        expect(loc("#opsEvents .event")).to_have_count(50)
        loc("#tabTraffic").click()
        loc("#trafficPeriod").select_option("week")
        expect(loc("#trafficRows .trafficRow")).to_have_count(200,timeout=18000)
        expect(loc("#trafficTotals div").nth(1)).to_contain_text("700")
        expect(loc("#trafficTotals div").nth(2).locator("strong")).to_have_text("0")
        loc("#trafficRows .trafficRow").filter(has_text="bench200.test").locator("button").click()
        expect(loc("#accessRows .logRow")).to_have_count(1,timeout=16000)
        expect(loc("#accessRows")).to_contain_text("bench200.test")
        loc("#logReset").click()
        expect(loc("#accessRows .logRow")).to_have_count(100,timeout=18000)
        loc("#tabSites").click()
        loc("#scanSites").click()
        loc("#scanSites").click()
        expect(loc("#scanProgress")).to_contain_text("取消")
        loc("#scanSites").click()
        failed = mode == "proxy-down"
        passed = 0 if failed else 200
        expect(loc("#scanProgress")).to_have_text(f"200 / 200 · 通过 {passed}", timeout=150000)
        expect(loc("#opsSites .siteResult.passed")).to_have_count(passed)
        expect(loc("#opsSites .siteResult.issue")).to_have_count(200-passed)
        if failed:
            expect(loc("#opsSites .opsChecks .issue")).to_have_count(200)
            expect(loc("#opsSites .opsChecks .issue").first).to_contain_text("502")
        loc("#tabTraffic").click()
        expect(loc("#trafficTotals div").nth(1)).to_contain_text("700")
        expect(loc("#trafficTotals div").nth(2).locator("strong")).to_have_text("0")
        print("PASS monitor with 200 sites, 700 requests, 100 recent rows and single-site logs")
        print(f"PASS {mode}, 50 history entries, cancel, restart, verified {passed}/200, failures {200-passed}")
    assert not errors and not posts, (errors, posts)
    browser.close()
