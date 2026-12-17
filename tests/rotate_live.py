"""Prove a real CLI rotation invalidates an active dashboard in a disposable local VM."""
import os
from pathlib import Path
import subprocess
import sys
from playwright.sync_api import sync_playwright, expect

if os.getenv("SITEPILOT_DISPOSABLE") != "yes" or len(sys.argv) != 4:
    raise SystemExit("Disposable localhost VM only. Arguments: SSH_PORT TEST_KEY KNOWN_HOSTS")
port = int(sys.argv[1])
if not 1024 <= port <= 65535:
    raise SystemExit("Use the high loopback port forwarded to the VM")
identity, hosts = (str(Path(f).resolve(strict=True)) for f in sys.argv[2:])
options = ["-o","BatchMode=yes","-o","StrictHostKeyChecking=yes","-o","ConnectTimeout=10",
           "-o","UserKnownHostsFile="+hosts, "-i", identity,"-p",str(port), os.getenv("SITEPILOT_TEST_USER","vmtest")+"@127.0.0.1"]


def read_key():
    return subprocess.check_output(["ssh",*options,"sudo sitepilot token"], text=True, timeout=25).strip()


with subprocess.Popen(["ssh", "-NT", "-o", "ExitOnForwardFailure=yes",
                       "-L", "127.0.0.1:19180:127.0.0.1:9180", *options]) as tunnel:
    try:
        old = read_key()
        with sync_playwright() as pw:
            browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
            page = browser.new_page()
            page.set_default_timeout(15000)
            loc = page.locator
            assert tunnel.poll() is None
            page.goto("http://127.0.0.1:19180/")
            loc("#key").fill(old)
            loc("#login button").click()
            expect(loc("#edge")).to_have_text("网站入口已连接")
            old_total = loc("#total").inner_text()
            loc("#maintenance").click()
            loc("#tabLogs").click()
            expect(loc("#monitorStamp")).to_contain_text("实时更新",timeout=20000)
            expect(loc("#logCount")).to_contain_text("匹配",timeout=20000)
            if int(old_total):
                expect(loc("#accessRows .logRow").first).to_be_visible()
            proc = subprocess.run(["ssh", "-tt", *options, "sudo sitepilot reset-token"],
                                  input="RESET\n", capture_output=True, text=True,
                                  encoding="utf-8", timeout=90, check=True)
            new = read_key()
            assert new != old and new in proc.stdout and old not in proc.stdout
            # The running monitor should invalidate itself on its next request.
            expect(loc("#auth")).to_be_visible(timeout=20000)
            expect(loc("#loginError")).to_contain_text("令牌已失效")
            expect(loc("#accessRows")).to_be_empty()
            expect(loc("#logSite")).to_be_empty()
            assert not page.evaluate("sessionStorage.getItem('sitepilot')")
            loc("#key").fill(new)
            loc("#login button").click()
            expect(loc("#edge")).to_have_text("网站入口已连接")
            expect(loc("#total")).to_have_text(old_total)
            loc("#logout").click()
            browser.close()
    finally:
        tunnel.terminate()
print("PASS live SSH CLI rotation, automatic monitor revocation, cleared logs and new login")
