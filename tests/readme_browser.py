"""Run after python docs/reader/build.py. No live server or GitHub access needed."""
import json
import os
from pathlib import Path

from playwright.sync_api import sync_playwright


ROOT = Path(__file__).resolve().parents[1]
URL = (ROOT / "dist/SitePilot-README.html").as_uri()
LANGS = {file.stem: json.loads(file.read_text(encoding="utf-8"))["language"]
         for file in (ROOT / "locales").glob("*.json")}


def verify(page, lang, part):
    guide = part == "guide"
    page.wait_for_selector(f'html[lang="{lang}"] #{part}[aria-current="page"]')
    assert page.locator("html").get_attribute("dir") == ("rtl" if lang == "ar" else "ltr")
    assert page.locator("#language").input_value() == lang
    assert page.locator("article h1").count() == 1
    assert page.locator("article h2").count() == page.locator("#index a").count() == (12 if guide else 5)
    assert page.locator("article pre code").count() == (16 if guide else 4)
    assert page.locator("article table").count() == (13 if guide else 1)
    assert page.locator("article figure img").count() == (21 if guide else 0)
    assert page.locator("article pre").evaluate_all(
        "blocks => blocks.every(b => getComputedStyle(b).direction === 'ltr')")
    assert page.locator('article a[href^="#"]').count() == 1
    assert page.locator("article a").evaluate_all("""links => links.every(a =>
        a.hash && a.getAttribute('href').startsWith('#') ||
        a.target === '_blank' && /^(https:|http:)/.test(a.protocol))""")
    assert page.locator("article td").evaluate_all("cells => cells.every(c => !!c.dataset.label)")
    assert not any(v in page.locator("article").inner_text() for v in ("\u00a7", "**", "~~~", "@1"))
    if guide:
        page.wait_for_function("""[...document.images].every(i =>
            i.complete && i.naturalWidth > 0 && i.src.startsWith('data:image/png;base64,'))""")
        if lang == "ar":
            field = page.get_by_text(":authority", exact=True).first
            assert field.evaluate("x => getComputedStyle(x).direction") == "ltr"
    for width in (1440, 1024, 820, 390, 320):
        page.set_viewport_size({"width": width, "height": 860})
        assert page.evaluate("""() => document.documentElement.scrollWidth <= innerWidth &&
            document.querySelector('.bar').scrollHeight <= document.querySelector('header').offsetHeight &&
            (innerWidth > 680 || [...document.querySelectorAll('.wide')].every(e =>
                e.scrollWidth <= e.clientWidth + 1))"""), (lang, part, width)


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROME_PATH") or None)
    page = browser.new_page(offline=True)
    page.set_default_timeout(6000)
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("console", lambda e: errors.append(e.text) if e.type == "error" else None)
    page.on("request", lambda req: errors.append(req.url[:160]) if req.url.startswith("http") else None)
    # Exercise copying without touching the system clipboard.
    page.add_init_script("""Object.defineProperty(navigator,'clipboard',{
        value:{writeText: async text => { window.copied = text; }}})""")
    page.goto(URL)
    assert page.locator("#language").input_value() == "zh"
    options = page.locator("#language option").evaluate_all("els => els.map(e => [e.value,e.textContent])")
    assert dict(options) == LANGS
    for lang in LANGS:
        page.locator("#language").select_option(lang)
        verify(page, lang, "guide")
        page.locator('article a[href^="#"]').click()
        verify(page, lang, "manual")
        page.locator('article a[href^="#"]').click()
        page.wait_for_selector(f'html[lang="{lang}"] #guide[aria-current]')
    # The same chapter should remain selected across all language changes.
    page.emulate_media(color_scheme="dark")
    page.locator("#mobile").click()
    page.locator("#index a").nth(8).click()
    for lang in LANGS:
        page.locator("#language").select_option(lang)
        page.wait_for_selector(f'html[lang="{lang}"] #index a:nth-child(9)[aria-current]', state="attached")
        top = page.locator("article h2").nth(8).bounding_box()["y"]
        assert 100 <= top <= 135, (lang, top, page.url)
        assert not page.locator("#index").is_visible()
    page.locator("#manual").click()
    page.locator("article .line button").first.click()
    assert page.evaluate("window.copied") == page.locator("article pre code").first.text_content()
    page.go_back()
    page.wait_for_selector("#guide[aria-current]")
    page.wait_for_selector("#index a:nth-child(9)[aria-current]", state="attached")
    page.go_forward()
    page.wait_for_selector("#manual[aria-current]")
    page.evaluate("() => { navigator.clipboard.writeText = async () => { throw Error('denied') } }")
    page.locator("article .line button").first.click()
    selected = page.evaluate("getSelection().toString()")
    assert selected.strip() == page.locator("article pre code").first.text_content().strip()
    page.locator("#mobile").click()
    page.keyboard.press("Escape")
    assert not page.locator("#index").is_visible()
    assert not errors, errors
    browser.close()
print("PASS offline reader, both pages in", len(LANGS), "languages, 5 widths, chapter navigation,",
      "code direction, copy, embedded images and no network activity")
