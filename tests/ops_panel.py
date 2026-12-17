"""Ordinary update, backup, failure, rollback and maintenance via the panel."""
import http.client
import io
import zipfile
from playwright.sync_api import expect
from size_panel import bundle


def try_update(page, live=False):
    loc=page.locator
    host="ordinary.test"
    alias="www.ordinary.test"
    def visit(expected):
        if not live:
            return
        for name in (host,alias):
            for path,data in expected.items():
                conn=http.client.HTTPConnection("127.0.0.1",19080,timeout=12)
                conn.request("GET",path,headers={"Host":name})
                res=conn.getresponse()
                actual=res.read()
                assert res.status==200 and actual==data,(res.status,actual[:80],name,path)
                conn.close()
    def backup(which,want):
        with page.expect_download() as info:
            loc("#ops "+which).click()
        result=info.value
        assert result.suggested_filename.endswith(".zip") and host in result.suggested_filename
        with zipfile.ZipFile(result.path()) as z:
            assert set(z.namelist())==set(want)
            for path,data in want.items():
                assert z.read(path)==data
        archive=result.path().read_bytes()
        result.delete()
        return {"name":result.suggested_filename,"mimeType":"application/zip","buffer":archive}
    # Baseline includes an alias. Quick update must preserve both hostnames.
    loc("#add").click()
    loc("#names").fill(host+", "+alias)
    loc("#proto").select_option("http")
    old=b"<h1>version A</h1>"
    new=b"<h1>version B</h1>"
    loc("#upload").set_input_files({"name":"old.html","mimeType":"text/html","buffer":old})
    loc("#save").click()
    expect(loc("#check")).to_be_visible()
    if live:
        expect(loc("#autoCheck")).to_contain_text("本机验证通过")
    loc("#check .primary").click()
    visit({"/":old})
    if live:
        visitor=page.context.browser.new_page()
        visitor.goto("http://ordinary.test:19080/")
        expect(visitor.locator("h1")).to_have_text("version A")
    loc("#address").fill(alias)
    loc("#pageFile").set_input_files({"name":"new.html","mimeType":"text/html","buffer":new})
    expect(loc("#deploy")).to_have_text("更新网页")
    loc("#deploy").click()
    expect(loc("#details")).to_contain_text(host)
    loc("#confirm .close").click()
    visit({"/":old})
    loc("#deploy").click()
    loc("#proceed").click()
    expect(loc("#check")).to_be_visible()
    if live:
        expect(loc("#autoCheck")).to_contain_text("本机验证通过")
    loc("#check .primary").click()
    expect(loc("#total")).to_have_text("1")
    expect(loc("#domains")).to_have_text("2")
    visit({"/":new})
    if live:
        visitor.reload()
        expect(visitor.locator("h1")).to_have_text("version B")
    # Invalid replacement must leave the last known good website online.
    loc("#address").fill(host)
    loc("#pageFile").set_input_files(bundle({"styles/site.css":"bad"}))
    loc("#deploy").click()
    loc("#proceed").click()
    expect(loc("#confirmError")).to_contain_text("index.html")
    loc("#confirm .close").click()
    visit({"/":new})
    loc("#maintenance").click()
    expect(loc("#opsEvents .event").first).to_contain_text("未完成")
    expect(loc("#opsEvents")).to_contain_text(host)
    backup(".backupCurrent",{"index.html":new})
    backup(".backupPrevious",{"index.html":old})
    loc("#scanSites").click()
    expect(loc("#scanProgress")).to_contain_text("2 / 2",timeout=30000)
    if live:
        expect(loc("#opsSites .siteResult")).to_contain_text("2 / 2")
    if live=="amd64":
        expect(loc("#metricCPU")).to_contain_text("%",timeout=12000)
        loc("#ops").screenshot(path="dist/operations.png")
    for width in (1280,736,375,320):
        page.set_viewport_size({"width":width,"height":890})
        assert loc("#ops").evaluate("e=>e.scrollWidth<=e.clientWidth+1")
    page.set_viewport_size({"width":1240,"height":960})
    loc("#reloadRoutes").click()
    expect(loc("#confirm")).to_be_visible()
    loc("#proceed").click()
    expect(loc("#ops")).to_be_visible()
    expect(loc("#opsEvents .event").first).to_contain_text("重载")
    visit({"/":new})
    loc("#ops .siteRollback").click()
    loc("#proceed").click()
    expect(loc("#confirm")).not_to_be_visible()
    visit({"/":old})
    if live:
        visitor.reload()
        expect(visitor.locator("h1")).to_have_text("version A")
    loc("#maintenance").click()
    backup(".backupCurrent",{"index.html":old})
    loc("#ops .siteUpdate").click()
    expect(loc("#address")).to_have_value(host)
    expect(loc("#filename")).not_to_have_text("site.zip")
    page_v3=b'<link href="main.css" rel="stylesheet"><h1>third</h1>'
    assets={"index.html":page_v3,"main.css":b"body{color:navy}","docs/index.html":b"article"}
    loc("#pageFile").set_input_files(bundle(assets))
    loc("#deploy").click()
    loc("#proceed").click()
    expect(loc("#check")).to_be_visible()
    if live:
        expect(loc("#autoCheck")).to_contain_text("本机验证通过")
    loc("#check .primary").click()
    visit({"/":page_v3,"/main.css":assets["main.css"]})
    loc("#maintenance").click()
    backup(".backupCurrent",assets)
    loc("#ops .siteUpdate").click()
    loc("#pageFile").set_input_files({"name":"article.html","mimeType":"text/html","buffer":b"new article"})
    expect(loc("#quickTarget")).to_have_value("index.html")
    expect(loc("#quickTarget")).to_contain_text("docs/index.html")
    loc("#quickTarget").select_option("docs/index.html")
    expect(loc("#quickSize")).to_contain_text("2 个页面")
    if live=="amd64":
        loc("#quick").screenshot(path="dist/page-update.png")
    loc("#deploy").click()
    expect(loc("#details")).to_contain_text("docs/index.html")
    loc("#proceed").click()
    expect(loc("#check")).to_be_visible()
    expect(loc("#siteAddress")).to_contain_text("/docs/")
    if live:
        expect(loc("#autoCheck")).to_contain_text("docs/index.html 与上传内容一致")
    loc("#check .primary").click()
    visit({"/":page_v3,"/main.css":assets["main.css"],"/docs/":b"new article"})
    if live:
        visitor.reload()
        expect(visitor.locator("h1")).to_have_text("third")
        expect(visitor.locator("body")).to_have_css("color","rgb(0, 0, 128)")
        visitor.goto("http://www.ordinary.test:19080/docs/")
        expect(visitor.locator("body")).to_have_text("new article")
        visitor.close()
        print("PASS independent visitor reload A -> B -> A, ZIP styles and single-page update via alias")
    loc("#maintenance").click()
    saved=backup(".backupPrevious",assets)
    backup(".backupCurrent",{**assets,"docs/index.html":b"new article"})
    loc("#ops .siteToggle").click()
    loc("#proceed").click()
    expect(loc("#active")).to_have_text("0")
    loc("#maintenance").click()
    loc("#ops .siteToggle").click()
    loc("#proceed").click()
    expect(loc("#active")).to_have_text("1")
    visit({"/":page_v3})
    # Restore the downloaded ZIP from the website list, without using the CLI.
    loc(".buttons").get_by_text("更新网页",exact=True).click()
    expect(loc("#address")).to_have_value(host)
    loc("#pageFile").set_input_files(saved)
    expect(loc("#quickSize")).to_contain_text("2 个页面")
    loc("#deploy").click()
    loc("#proceed").click()
    expect(loc("#check")).to_be_visible()
    if live:
        expect(loc("#autoCheck")).to_contain_text("本机验证通过")
    loc("#check .primary").click()
    visit({"/":page_v3,"/main.css":assets["main.css"],"/docs/":b"article"})
    loc("#maintenance").click()
    backup(".backupCurrent",assets)
    loc("#ops .close").click()
    print("PASS dashboard update button restores downloaded ZIP, resources and aliases")
    loc(".buttons").get_by_text("移除").click()
    loc("#verify").fill(host)
    loc("#proceed").click()
    expect(loc("#empty")).to_be_visible()
    print("PASS ordinary HTML, ZIP, aliases, cancellation, failed update, backups, inspection, reload, rollback, disable and enable")
