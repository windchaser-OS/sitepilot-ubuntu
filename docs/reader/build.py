"""Build dist/SitePilot-README.html. Requires markdown-it-py and beautifulsoup4."""

from base64 import b64encode
from hashlib import sha256
from html import escape
import json
from pathlib import Path
import re
import struct

from bs4 import BeautifulSoup
from markdown_it import MarkdownIt


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
REPO = "https://github.com/windchaser-OS/sitepilot-ubuntu"
LABELS = {
    "zh": ["使用说明", "手工示例", "目录", "语言", "复制", "已复制", "请选择并复制"],
    "en": ["Guide", "Manual setup", "Contents", "Language", "Copy", "Copied", "Select and copy"],
    "es": ["Guía", "Ajuste manual", "Índice", "Idioma", "Copiar", "Copiado", "Selecciona y copia"],
    "fr": ["Guide", "Exemple manuel", "Sommaire", "Langue", "Copier", "Copié", "Sélectionnez et copiez"],
    "de": ["Anleitung", "Manuell", "Inhalt", "Sprache", "Kopieren", "Kopiert", "Markieren und kopieren"],
    "pt": ["Guia", "Exemplo manual", "Índice", "Idioma", "Copiar", "Copiado", "Selecione e copie"],
    "ru": ["Руководство", "Вручную", "Содержание", "Язык", "Копировать", "Скопировано", "Выделите и скопируйте"],
    "ja": ["使い方", "手動設定", "目次", "言語", "コピー", "コピー済み", "選択してコピー"],
    "ko": ["사용 안내", "수동 설정", "목차", "언어", "복사", "복사됨", "선택 후 복사"],
    "ar": ["الدليل", "الضبط اليدوي", "المحتويات", "اللغة", "نسخ", "تم النسخ", "حدّد النص وانسخه"],
}


def paths(lang):
    if lang == "zh":
        return ROOT / "README.md", ROOT / "examples/README.md"
    name = f"README.{lang}.md"
    return ROOT / "docs/i18n" / name, ROOT / "examples/i18n" / name


def render(path, other, language, target, images):
    """Render trusted project Markdown. Keep chapter links local to this file."""
    source = path.read_text(encoding="utf-8")
    nav, = (line for line in source.splitlines()[:12] if f"**{language}**" in line)
    md = MarkdownIt("commonmark", {"html": True}).enable("table")
    soup = BeautifulSoup(md.render(source.replace(nav, "", 1)), "html.parser")
    if soup.find(["script", "style", "iframe", "object", "form", "base"]):
        raise ValueError(f"Unexpected markup in {path}")
    for a in soup.select("a[href]"):
        href = a["href"]
        if not href.startswith(("https://", "http://")):
            local = (path.parent / href).resolve(strict=True)
            if local == other:
                a["href"] = target
                continue
            kind = "tree" if local.is_dir() else "blob"
            a["href"] = f"{REPO}/{kind}/main/{local.relative_to(ROOT).as_posix()}"
        a["rel"] = "noopener noreferrer"
        a["target"] = "_blank"
    for image in soup.select("img"):
        asset = (path.parent / image["src"]).resolve(strict=True)
        key = asset.relative_to(ROOT / "docs").as_posix()
        data = asset.read_bytes()
        if not data.startswith(b"\x89PNG\r\n\x1a\n"):
            raise ValueError(f"Expected a PNG screenshot: {asset}")
        image["width"], image["height"] = map(str, struct.unpack(">II", data[16:24]))
        if key not in images:
            images[key] = "data:image/png;base64," + b64encode(data).decode("ascii")
        # Store each image only once and reserve its dimensions before switching languages.
        del image["src"]
        image["data-file"] = key
        wrapper = image.parent if image.parent.name == "p" else image
        figure = wrapper.wrap(soup.new_tag("figure"))
        if wrapper != image:
            wrapper.unwrap()
        caption = soup.new_tag("figcaption")
        caption.string = image["alt"]
        figure.append(caption)
    for table in soup.select("table"):
        table.wrap(soup.new_tag("div", attrs={"class": "wide", "tabindex": "0"}))
    for block in soup.select("pre"):
        block["dir"] = "ltr"
        block["tabindex"] = "0"
        block.wrap(soup.new_tag("div", attrs={"class": "listing"}))
    return str(soup)


def build():
    names = {p.stem: json.loads(p.read_text(encoding="utf-8"))["language"]
             for p in (ROOT / "locales").glob("*.json")}
    if names.keys() != LABELS.keys():
        raise ValueError("Update reader labels to match locales/")
    version = re.search(r'^VERSION = "([0-9.]+)"', (ROOT / "build.py").read_text("utf-8"), re.M)[1]
    images, templates, options = {}, [], []
    for lang in LABELS:
        options.append(f'<option value="{lang}" lang="{lang}" dir="auto">{escape(names[lang])}</option>')
        guide, example = paths(lang)
        for part, path, other, link in [("guide", guide, example, "manual"),
                                        ("manual", example, guide, "guide")]:
            article = render(path, other, names[lang], f"#{lang}/{link}/0", images)
            templates.append(f'<template id="{lang}-{part}">\n{article}\n</template>')
    html = (HERE / "view.html").read_text(encoding="utf-8")
    script, = re.findall(r"<script>(.*?)</script>", html, re.S)
    digest = b64encode(sha256(script.encode()).digest()).decode("ascii")
    for key, value in [("VERSION", version), ("SCRIPT_HASH", digest), ("REPO", REPO),
                       ("OPTIONS", "".join(options)), ("TEMPLATES", "\n".join(templates)),
                       ("DATA", json.dumps([LABELS, images], ensure_ascii=False).replace("<", r"\u003c"))]:
        marker = "{{" + key + "}}"
        if marker not in html:
            raise ValueError(marker)
        html = html.replace(marker, value)
    output = ROOT / "dist/SitePilot-README.html"
    output.parent.mkdir(exist_ok=True)
    output.write_text(html, encoding="utf-8", newline="\n")
    print(f"{output} ({len(templates)} pages, {len(images)} shared images)")


if __name__ == "__main__":
    build()
