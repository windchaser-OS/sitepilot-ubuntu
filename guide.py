"""Build an offline HTML guide and the x64 Windows starter archive after build.py."""
import base64
import pathlib
import zipfile
import markdown
from markdown.extensions.toc import slugify_unicode

root = pathlib.Path(__file__).resolve().parent
dist = root / "dist"
doc = markdown.Markdown(extensions=["fenced_code", "tables", "toc"], extension_configs={
    "toc": {"toc_depth": "2-2", "slugify": slugify_unicode}
})
content = doc.convert((root / "README.md").read_text(encoding="utf8"))
for path in (root / "docs").glob("*.png"):
    img = base64.b64encode(path.read_bytes()).decode()
    content = content.replace(f'src="docs/{path.name}"', f'src="data:image/png;base64,{img}"')
content = content.replace('href="examples/README.md"', 'href="https://github.com/windchaser-OS/sitepilot-ubuntu/tree/main/examples"')
html = """<!doctype html><html lang="zh-CN"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>SitePilot · 安装与使用手册</title>
<style>
*{box-sizing:border-box}body{margin:0;font:16px/1.85 system-ui,"Microsoft YaHei",sans-serif;background:#f4f7fa;color:#1c3544}
header{background:#112835;color:white;padding:17px 6vw;font-weight:650;font-size:21px}
header span{color:#85dfc8;font-size:14px;margin-left:20px}
main{max-width:1190px;margin:30px auto;display:grid;grid-template-columns:245px minmax(0,1fr);gap:22px;padding:0 20px;align-items:start}
nav,article{border:1px solid #dbe7eb;border-radius:15px;background:white;padding:20px}
nav{position:sticky;top:15px}ul,ol{padding-left:23px}nav ul{padding:0;list-style:none;margin:0}
nav li{margin:12px 0;font-size:14px}article{padding:26px 5%;overflow-wrap:anywhere}
a{color:#026a5a;text-decoration-thickness:1px;text-underline-offset:4px}
nav a{text-decoration:none}nav a:hover{text-decoration:underline}
h1,h2,h3{line-height:1.5}h1{margin-top:0;font-size:28px}h2{border-top:1px solid #dce7ee;padding-top:30px;margin-top:36px;color:#056d5c}
h3{margin-top:27px}li{margin:8px 0}pre{padding:14px 17px;background:#112835;border-radius:8px;color:#d9fff5;white-space:pre-wrap;overflow-wrap:anywhere;font-size:14px}
img{max-width:100%;display:block;margin:20px auto;border:1px solid #e1e7ea;border-radius:14px}
table{width:100%;border-collapse:collapse;font-size:14px}th,td{border:1px solid #dae3ea;text-align:left;padding:9px}th{background:#edf7f4}
@media(max-width:840px){main{display:block;padding:0 10px}nav{position:static;margin-bottom:20px}article{padding:18px}}
@media print{main{display:block}nav,header{display:none}article{border:none}pre{background:white;color:black}img{max-height:450px}}
</style><header>SitePilot<span>安装与使用手册　1.0.0</span></header>
<main><nav><strong>目录</strong>""" + doc.toc + "</nav><article>" + content + "</article></main></html>"
guide = dist / "SitePilot-Guide.html"
guide.write_text(html, encoding="utf8")
with zipfile.ZipFile(dist / "SitePilot-1.0.0-WSL.zip", "w", compression=zipfile.ZIP_DEFLATED) as z:
    for item in [root / "Install-WSL.cmd", root / "setup.sh", guide, dist / "SHA256SUMS", dist / "sitepilot_1.0.0_amd64.deb"]:
        raw = item.read_bytes()
        if item.suffix == ".cmd":
            raw = raw.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")
        z.writestr(item.name, raw)
