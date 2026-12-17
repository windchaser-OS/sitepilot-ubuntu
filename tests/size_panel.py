"""Browser contract shared by a disposable test store and a real Ubuntu tunnel."""
import io
import sys
import zipfile
from playwright.sync_api import expect


def bundle(files):
    stream = io.BytesIO()
    with zipfile.ZipFile(stream, "w", zipfile.ZIP_DEFLATED) as z:
        for name, body in files.items():
            z.writestr(name, body)
    return {"name":"site.zip", "mimeType":"application/zip", "buffer":stream.getvalue()}


def example():
    return bundle({"dist/index.html":b'<img src="hero.jpg">' + b" " * (2048-20),
                   "dist/help/page.htm":b'<img src="../hero.jpg">' + b" " * (1024-23),
                   "dist/hero.jpg":b"j"*1048576,
                   "dist/assets/archive.bin":b"z"*(1048576-3072)})


def check_sizes(page, live=False):
    loc = page.locator
    requests = []
    def watch(r):
        if r.method=="POST":
            requests.append(r.url)
    page.on("request",watch)
    expect(loc("#roomBasis")).to_contain_text("10 MiB")
    if live:
        expect(loc("#roomCount")).to_have_text("100" if live=="amd64" else "10")
        expect(loc("#roomCPU")).to_contain_text("2 vCPU")
    elif not sys.platform.startswith("linux"):
        expect(loc("#roomCount")).to_have_text("—")
        expect(loc("#roomReason")).to_contain_text("无法")
    loc("#address").fill("size.test")
    loc("#pageFile").set_input_files(bundle({"../index.html":"secret"}))
    expect(loc("#quickSize")).to_contain_text("不安全")
    loc("#pageFile").set_input_files({"name":"not.zip","mimeType":"application/zip","buffer":b"oops"})
    expect(loc("#quickSize")).to_contain_text("ZIP")
    loc("#pageFile").set_input_files(bundle({"x.html":"not index"}))
    expect(loc("#quickSize")).to_contain_text("index.html")
    loc("#pageFile").set_input_files(example())
    expect(loc("#quickSize")).to_contain_text("2 MiB")
    expect(loc("#quickSize")).to_contain_text("2 个页面")
    if live:
        expect(loc("#quickSize")).to_contain_text("99" if live=="amd64" else "9")
    loc("#quickSize summary").click()
    expect(loc("#quickSize .fileLine")).to_have_count(2)
    expect(loc("#quickSize .fileLine").first).to_contain_text("2 KiB")
    expect(loc("#quickSize .fileLine").last).to_contain_text("help/page.htm")
    # Results from a later file or server refresh must not restore stale details.
    loc("#appLanguage").select_option("en")
    expect(loc("#quickSize")).to_contain_text("Pages · 2")
    loc("#appLanguage").select_option("zh")
    expect(loc("#quickSize .fileLine").last).to_contain_text("help/page.htm")
    assert not requests,requests
    if live=="amd64":
        page.screenshot(path="dist/size-upload.png",full_page=True)
    loc("#deploy").click()
    expect(loc("#check")).to_be_visible()
    expect(loc("#sizeReceipt")).to_contain_text("2 MiB")
    loc("#check .primary").click()
    expect(loc("#quickSize")).not_to_be_visible()
    expect(loc("#roomBasis")).to_contain_text("2 MiB")
    expect(loc("#rows .sizeLink")).to_contain_text("2 MiB")
    loc("#rows .sizeLink").click()
    expect(loc("#pageSizes .fileLine")).to_have_count(2)
    expect(loc("#pageSizes .fileLine").first).to_contain_text("1.002 MiB")
    expect(loc("#pageSizes .fileLine").last).to_contain_text("1.001 MiB")
    if live=="amd64":
        loc("#pageSizes").screenshot(path="dist/size-pages.png")
    loc("#pageSizes .close").click()
    loc("#roomDetails").click()
    expect(loc("#roomSheet")).to_contain_text("2 MiB")
    if live=="amd64":
        loc("#roomSheet").screenshot(path="dist/size-server.png")
    loc("#roomSheet .close").click()
    loc(".buttons").get_by_text("编辑").click()
    loc("#upload").set_input_files({"name":"file.htm","mimeType":"text/html","buffer":b"one two"})
    expect(loc("#editTarget")).to_have_value("index.html")
    loc("#editTarget").select_option("")
    expect(loc("#editSize")).to_contain_text("7 B")
    if live:
        expect(loc("#editSize")).to_contain_text("99" if live=="amd64" else "9")
    loc("#save").click()
    expect(loc("#rows .sizeLink")).to_contain_text("7 B")
    loc("#rows .sizeLink").click()
    expect(loc("#sizeHistory")).to_contain_text("2 MiB")
    loc("#pageSizes .close").click()
    loc(".buttons").get_by_text("回退").click()
    loc("#proceed").click()
    expect(loc("#rows .sizeLink")).to_contain_text("2 MiB")
    page.reload()
    expect(loc("#rows .sizeLink")).to_contain_text("2 MiB")
    loc(".buttons").get_by_text("移除").click()
    loc("#verify").fill("size.test")
    loc("#proceed").click()
    expect(loc("#empty")).to_be_visible()
    expect(loc("#roomBasis")).to_contain_text("10 MiB")
    page.remove_listener("request",watch)
