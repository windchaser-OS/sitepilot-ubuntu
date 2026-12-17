"""Observe two real 60-second refreshes on the sizes fixture, without clicking."""
import os
import shlex
import subprocess
import time

from playwright.sync_api import sync_playwright, expect

# Allocate only an anonymous temporary file, on the specific disposable guest.
# The OS releases its space on close, including when the test is interrupted.
RESERVE = """
import os, shutil, sys, tempfile, signal
signal.alarm(135)
assert shutil.disk_usage('/tmp').free > 2 * 1024**3
with tempfile.TemporaryFile(dir='/tmp') as f:
    os.posix_fallocate(f.fileno(), 0, 192 * 1024**2)
    print('ready', flush=True)
    sys.stdin.readline()
"""


def check_auto_refresh(options, key):
    assert os.getenv("SITEPILOT_DISPOSABLE") == "yes"
    assert options[-1] == "pilot@127.0.0.1"
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
        page = browser.new_page()
        loc = page.locator
        page.goto("http://127.0.0.1:19180/")
        loc("#key").fill(key)
        loc("#login button").click()
        expect(loc("#total")).to_have_text("4")
        expect(loc("#roomBasis")).to_contain_text("40 MiB")
        expect(loc("#roomReason")).to_contain_text("磁盘")
        assert not page.evaluate("document.hidden")
        start = time.monotonic()
        baseline = int(loc("#roomCount").inner_text())
        assert baseline >= 10
        cmd = ["ssh", *options, "python3 -c " + shlex.quote(RESERVE)]
        with subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as reserved:
            try:
                assert reserved.stdout.readline().strip() == "ready"
                print(f"Initial {baseline} sites. 192 MiB reserved on test guest.", flush=True)
                page.wait_for_function("n=>Number(document.querySelector('#roomCount').textContent)<n",
                                       arg=baseline, timeout=82000)
                reduced = int(loc("#roomCount").inner_text())
                assert 1 <= baseline-reduced <= 4
                print(f"Automatic decrease to {reduced} after {time.monotonic()-start:.1f}s", flush=True)
            finally:
                reserved.stdin.close()
                reserved.wait(timeout=15)
        assert reserved.returncode == 0
        page.wait_for_function("n=>Number(document.querySelector('#roomCount').textContent)===n",
                               arg=baseline, timeout=82000)
        print(f"PASS automatic capacity recovery to {baseline} after {time.monotonic()-start:.1f}s", flush=True)
        browser.close()
