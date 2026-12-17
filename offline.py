"""Build the self-contained sizing page and local-only simulated dashboard."""
import base64
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parent
WEB = ROOT / "web"
OUT = ROOT / "dist"
OUT.mkdir(exist_ok=True)

def read(file):
    return (WEB / file).read_text(encoding="utf-8")


def between(text, start, stop):
    pos = text.index(start)
    return text[pos:text.index(stop, pos) + len(stop)]


def html_page(name, head, body, scripts):
    flags = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; " \
            "connect-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'"
    html = f'''<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="{flags}">
{head}</head><body>{body}
'''
    for script in scripts:
        if "</script" in script.lower():
            raise ValueError("Embedded script contains a closing tag")
        html += "<script>\n" + script + "\n</script>\n"
    path = OUT / f"SitePilot-{name}.html"
    path.write_text(html + "</body></html>\n", encoding="utf-8")
    print(path)


def build():
    source = read("index.html")
    image = base64.b64encode((WEB / "wallpaper.svg").read_bytes()).decode()
    css = read("style.css").replace("/wallpaper.svg", "data:image/svg+xml;base64," + image)
    labels = {p.stem: json.loads(p.read_text(encoding="utf-8")) for p in sorted((ROOT / "locales").glob("*.json"))}
    warnings = {
        "zh":"离线演示 · 操作仅模拟，文件不会上传。刷新页面可还原示例。",
        "en":"Offline demo · Simulated actions. No uploads. Reload to reset.",
        "es":"Demo sin conexión · Acciones simuladas, sin subidas. Recarga para restablecer.",
        "fr":"Démo hors ligne · Actions simulées, aucun envoi. Rechargez pour réinitialiser.",
        "de":"Offline-Demo · Simulation ohne Upload. Neu laden zum Zurücksetzen.",
        "pt":"Demo offline · Ações simuladas, sem envios. Recarregue para restaurar.",
        "ru":"Офлайн-демо · Действия имитируются. Файлы не отправляются. Обновите для сброса.",
        "ja":"オフラインデモ · 操作は模擬で、ファイルは送信されません。再読み込みでリセット。",
        "ko":"오프라인 데모 · 모의 동작이며 파일은 전송되지 않습니다. 새로 고치면 초기화됩니다.",
        "ar":"تجربة دون اتصال · العمليات محاكاة ولا تُرفع الملفات. أعد التحميل للاستعادة."
    }
    for code, msg in labels.items():
        msg["offline"] = msg["edgeOK"] = warnings[code]
        msg["signOut"] = msg["resetExample"]
        msg["pageTitle"] = "SitePilot · " + msg["tryLocal"]
        msg["tryHTTP"] = msg["tryHTTPS"] = msg["checkApp"] = msg["checkDemo"] = msg["checkUpload"] = ""
    scripts = [
        "const sitepilotLocales=" + json.dumps(labels, ensure_ascii=False).replace("<", r"\u003c") + ";",
        read("language.js"), read("capacity.js")
    ]
    picker = between(source, '<label class="language">', '</label>')
    symbols = between(source, '<svg class="symbols"', '</svg>')
    budget = between(source, '<dialog id="budget"', '</dialog>')
    budget = budget.replace('<dialog id="budget"', '<section id="budget" class="window"').replace("</dialog>", "</section>")
    budget = re.sub(r'<button class="close".*?</button>', picker, budget)
    html_page("Capacity", '<title data-msg="capacity">配置估算</title><style>' + css +
              '#budget{background:var(--sheet);margin:auto;padding:clamp(15px,3vw,30px);overflow-wrap:anywhere}'
              '#budget .language{max-width:48%}#budget input{background:var(--field)}</style>',
              symbols+'<div class="wallpaper"></div><main>'+budget+'</main>', scripts)
    body = source.split("<body>", 1)[1].split("</body>", 1)[0].replace('id="auth"', 'id="auth" hidden')
    body = body.replace('id="key" type="password"', 'id="key" disabled type="hidden"')
    app = "\n".join(read(name) for name in ("inspection.js","room.js","monitor.js","maintenance.js","app.js")).replace("fetch(", "previewRequest(")
    app = app.replace("let token = session.get('sitepilot') || '';", "let token = '';")
    app = app.replace("session.set('sitepilot', token);", "").replace("session.remove('sitepilot');", "")
    app = app.replace("if (token) request();", """request().then(async()=>{
  if (location.hash==='#traffic') {
    await opsCenter.open();
    $('tabTraffic').click();
  }
});""")
    app = app.replace("$('logout').onclick = logout;", "$('logout').onclick = () => location.reload();")
    app = app.replace("link.href = (s.HTTP ? 'http://' : 'https://') + d;",
                      "link.href = '#';link.onclick = e => {e.preventDefault();checkSite(s,d)};")
    app = app.replace("t('busyUpload')", "t('offline')").replace("t('busyProxy')", "t('offline')")
    if any(s in app for s in ["fetch(", "session.", "if (token) request()", "link.href = (s.HTTP"]):
        raise ValueError("Offline preview must not depend on the server or credentials")
    html_page("Preview", '<title data-msg="pageTitle">SitePilot</title><style>' + css +
              '#edge{color:var(--caution);max-width:420px}#edge::before{background:#f5a322}'
              '#checkCmd,#nextStep,#expected{display:none}</style>',
              body, scripts + [(ROOT / "examples" / "preview-api.js").read_text(encoding="utf-8"), app])


if __name__ == "__main__":
    build()
