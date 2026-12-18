"""Build the offline guide, preview, sizing page and optional local server bundle."""
import base64
import hashlib
import io
from pathlib import Path
import re
import subprocess
import sys
import zipfile

import markdown
from markdown.extensions.toc import slugify_unicode
from build import VERSION
import offline

root = Path(__file__).resolve().parent
dist = root / "dist"
repository = "https://github.com/windchaser-OS/sitepilot-ubuntu"
offline.build()
subprocess.run([sys.executable, str(root / "docs" / "reader" / "build.py")], check=True)
doc = markdown.Markdown(extensions=["fenced_code", "tables", "toc", "sane_lists"], extension_configs={
    "toc": {"toc_depth": "2-2", "slugify": slugify_unicode}
})
source = (root / "README.md").read_text(encoding="utf-8")
# Keep the two practice files available even when only the guide was saved.
practice = root / "examples" / "update"
archive = io.BytesIO()
with zipfile.ZipFile(archive, "w") as z:
    for name in ("index.html", "news/index.html", "site.css"):
        z.writestr(zipfile.ZipInfo(name), (practice/"site"/name).read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
downloads = []
for name, mime, data in [
    ("garden-v1.zip", "application/zip", archive.getvalue()),
    ("news-v2.html", "text/html", (practice/"news-v2.html").read_bytes()),
]:
    (dist/name).write_bytes(data)
    encoded = base64.b64encode(data).decode("ascii")
    downloads.append(f'<a download="{name}" href="data:{mime};base64,{encoded}">保存 {name}</a>')
heading = "### 先用示例练一次"
source = source.replace(heading, heading+'\n\n<div class="samples">'+" ".join(downloads)+'</div>', 1)
measurements = (root / "docs" / "benchmarks.md").read_text(encoding="utf-8")
measurements = re.sub(r'(!\[[^\]]*\]\()([^/)]+\.png\))', r'\1docs/\2', measurements)
# Include the benchmark report in the local document, even when disconnected.
source = source.replace("](docs/benchmarks.md)", "](#measurements)")
measurements = measurements.replace("](apt.md)", "](docs/apt.md)")
source += "\n\n<div id=\"measurements\"></div>\n\n"
source += re.sub(r"^#", "##", measurements, flags=re.M).replace("](../README.md)", "](#top)")
source = source.replace("](measurements/", "](docs/measurements/").replace("](../tests/", "](tests/")
content = doc.convert(source)
for path in (root / "docs").glob("*.png"):
    if f'src="docs/{path.name}"' not in content:
        continue
    image = base64.b64encode(path.read_bytes()).decode()
    content = content.replace(f'src="docs/{path.name}"', f'src="data:image/png;base64,{image}"')


def repo_link(match):
    value = match.group(1)
    if value.startswith(("https://", "http://", "#", "data:application/zip;base64,", "data:text/html;base64,")):
        return match.group(0)
    path = root / value
    if not path.exists():
        raise ValueError(f"Missing reference: {path}")
    kind = "tree" if path.is_dir() else "blob"
    return f'href="{repository}/{kind}/main/{value}"'


content = re.sub(r'href="([^"]+)"', repo_link, content)
content = content.replace("<table>", '<div class="scroll"><table>').replace("</table>", "</table></div>")
html = """<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>SitePilot · Ubuntu Server 安装与使用手册</title>
<style>
*{box-sizing:border-box}html{scroll-padding-top:20px}
body{margin:0;font:16px/1.82 -apple-system,"BlinkMacSystemFont","PingFang SC","Microsoft YaHei",sans-serif;background:#f2f4f9;color:#20212a}
header{background:linear-gradient(107deg,#172f66,#234fa8 55%,#633fa3);color:#fff;padding:24px 5vw;font-weight:650;font-size:22px}
header span{font-size:15px;font-weight:400;margin-left:14px;color:#e2efff}
main{max-width:1330px;margin:27px auto;display:grid;grid-template-columns:260px minmax(0,1fr);gap:21px;padding:0 18px;align-items:start}
nav,article{background:white;border:1px solid #1c355415;border-radius:17px;box-shadow:0 2px 8px #16376606}
nav{position:sticky;top:16px;max-height:calc(100vh - 32px);overflow:auto;padding:17px}
ul,ol{padding-left:25px}nav ul{padding:0;list-style:none;margin:5px 0 0}
nav li{margin:6px 0;font-size:13px}article{padding:27px 4%;overflow-wrap:anywhere}
a{color:#0066cc;text-decoration-thickness:1px;text-underline-offset:4px}
nav a{display:block;text-decoration:none;line-height:1.5;padding:7px 9px;border-radius:8px}
nav a:hover{background:#e7f0ff}
.local{padding-bottom:13px;margin-bottom:12px;border-bottom:1px solid #e4e9ef}
.local a{background:#eaf2ff;font-size:14px;font-weight:600;margin:0 0 6px;text-align:center}
.local a:first-child{background:#096ad9;color:white}.local a:first-child:hover{background:#075fc2}
.local small{display:block;font-size:12px;line-height:1.55;color:#596272}
.samples{display:flex;flex-wrap:wrap;gap:9px}
.samples a{border-radius:10px;padding:9px 14px;font-size:14px;font-weight:600;background:#eaf2ff;text-decoration:none}
.samples a:hover{background:#dbeaff}
h1,h2,h3{line-height:1.48}h1{margin-top:0;font-size:28px}
h2{border-top:1px solid #e3e6ee;padding-top:23px;margin-top:38px;font-size:23px;letter-spacing:-.3px}
h3{margin-top:26px;font-size:18px}li{margin:8px 0}
pre{padding:15px 17px;background:#172039;border-radius:12px;color:#e4efff;white-space:pre;overflow:auto;font-size:14px;line-height:1.65}
code{font-family:Consolas,"SFMono-Regular",monospace}
:not(pre)>code{font-size:.92em;background:#eef2f9;padding:2px 4px;border-radius:4px}
img{max-width:100%;display:block;margin:19px auto;border:1px solid #151b4019;border-radius:12px}
.scroll{width:100%;overflow:auto}
table{min-width:560px;width:100%;border-collapse:collapse;font-size:14px;line-height:1.55}
th,td{border:1px solid #dce2eb;text-align:start;padding:10px}th{background:#edf3ff}td:first-child{min-width:95px}
@media(max-width:920px){main{display:block;padding:0 10px}nav{position:static;margin-bottom:19px;max-height:none}article{padding:18px}h1{font-size:23px}h2{font-size:21px}}
@media(max-width:500px){header span{display:block;margin:5px 0 0}article{font-size:15px}}
@media print{main{display:block;padding:0}nav,header{display:none}article{border:none;padding:0}pre{background:white;color:black;white-space:pre-wrap}img{max-height:450px}h2,h3{break-after:avoid}table{font-size:11px;min-width:0}th,td{padding:4px}td:first-child{min-width:0}tr{break-inside:avoid}}
</style>
</head><body id="top"><header>SitePilot<span>Ubuntu Server · 安装与使用手册　""" + VERSION + """</span></header>
<main><nav><div class="local">
<a href="SitePilot-Preview.html" target="_blank" rel="noopener">打开离线面板 ↗</a>
<a href="SitePilot-Preview.html#traffic" target="_blank" rel="noopener">试用实时监控与访问日志 ↗</a>
<a href="SitePilot-Capacity.html" target="_blank" rel="noopener">打开配置估算器 ↗</a>
<a href="SitePilot-README.html" target="_blank" rel="noopener">十语手册 · Languages ↗</a>
<small>解压后请将四个 HTML 放在同一目录。缺少文件时，可从正文的 GitHub 链接下载。</small>
</div><strong>目录</strong>""" + doc.toc + "</nav><article>" + content + "</article></main></body></html>"
guide = dist / "SitePilot-Guide.html"
guide.write_text(html, encoding="utf-8")
files = [dist / f"sitepilot_{VERSION}_{arch}.deb" for arch in ("amd64","arm64")]
files += [guide, dist / "SitePilot-Preview.html", dist / "SitePilot-Capacity.html", dist / "SitePilot-README.html"]
manifest = dist / "SHA256SUMS"
with manifest.open("w", encoding="ascii", newline="\n") as stream:
    for path in files:
        print(hashlib.sha256(path.read_bytes()).hexdigest(), path.name, sep="  ", file=stream)
bundle = dist / f"SitePilot-{VERSION}-Server.zip"
with zipfile.ZipFile(bundle, "w", compression=zipfile.ZIP_DEFLATED) as z:
    for path in files+[manifest]:
        z.write(path, path.name)
print(guide)
print(bundle)
