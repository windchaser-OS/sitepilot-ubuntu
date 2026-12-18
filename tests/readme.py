"""Check both multilingual READMEs using only the Python standard library."""

from collections import Counter
import json
from pathlib import Path, PurePosixPath
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
LANGS = {f.stem: json.loads(f.read_text(encoding="utf-8"))["language"]
         for f in sorted((ROOT / "locales").glob("*.json"))}
LINK = re.compile(r"(!?)\[([^\]]+)\]\(([^)]+)\)")
FENCE = re.compile(r"^~~~(\w+)\n(.*?)^~~~$", re.M | re.S)
INLINE = re.compile(r"`([^`\n]+)`")


def pages(base, translated):
    return {lang: base / "README.md" if lang == "zh"
            else translated / f"README.{lang}.md" for lang in LANGS}


MAIN = pages(ROOT, ROOT / "docs" / "i18n")
EXAMPLES = pages(ROOT / "examples", ROOT / "examples" / "i18n")


def resolve(page, href):
    """Check each component even when the local filesystem ignores case."""
    target = page.parent
    path = PurePosixPath(href)
    assert not path.is_absolute() and "\\" not in href, (page, href)
    for part in path.parts:
        if part == "..":
            target = target.parent
        else:
            assert part in {p.name for p in target.iterdir()}, (page, href, part)
            target /= part
        assert target.resolve().is_relative_to(ROOT), (page, href)
    assert target.exists(), (page, href)
    return target


def body(lang, group):
    page = group[lang]
    text = page.read_text(encoding="utf-8")
    assert not re.search(r"[\u202a-\u202e\u2066-\u2069\ufffd]", text), page
    nav, = [line for line in text.splitlines()[:12] if f"**{LANGS[lang]}**" in line]
    assert nav.count("**") == 2 and "!" not in nav, (page, "language selector")
    choices = LINK.findall(nav)
    expected = {name: group[k] for k, name in LANGS.items() if k != lang}
    assert len(choices) == len(expected), page
    assert {name: resolve(page, href) for _, name, href in choices} == expected, page
    text = text.replace(nav, "", 1)
    assert text.count("~~~") == 2 * len(FENCE.findall(text)), page
    if lang == "ar":
        assert '<div dir="rtl" lang="ar">' in text, page
        assert text.count('<div dir="ltr">') == len(FENCE.findall(text)), page
        assert text.count("<div ") == text.count("</div>"), page
        assert text.count("<span ") == text.count("</span>"), page
    return text


def inspect(lang, group):
    page = group[lang]
    pair = (EXAMPLES if group is MAIN else MAIN)[lang]
    source = body(lang, group)
    plain = FENCE.sub("", source)
    destinations = []
    for image, _, href in LINK.findall(plain):
        if href.startswith(("https://", "http://")):
            destinations.append((image, href))
        else:
            target = resolve(page, href)
            name = "paired README" if target == pair else target.relative_to(ROOT).as_posix()
            destinations.append((image, name))
    assert destinations.count(("", "paired README")) == 1, page
    blocks = []
    for kind, content in FENCE.findall(source):
        if kind == "text":
            continue  # This diagram contains translated labels.
        if group is EXAMPLES:
            content = "\n".join(s for s in content.splitlines() if not s.startswith("# "))
        blocks.append((kind, content))

    result = {
        "headings": re.findall(r"^(#{1,4}) .+", plain, re.M),
        "table widths": [s.count("|") for s in plain.splitlines() if s.startswith("|")],
        "executable examples": blocks,
        "link targets": Counter(destinations),
    }
    if group is MAIN:
        # Translations give a concrete domain and an ASCII port placeholder.
        normalized = plain.replace("sudo sitepilot verify 域名", "sudo sitepilot verify example.com")
        normalized = normalized.replace("127.0.0.1:应用端口", "127.0.0.1:PORT")
        result["inline code"] = Counter(x for x in INLINE.findall(normalized) if "×" not in x)
        result["capacity rows"] = [
            re.findall(r"\d+(?:\.\d+)?|vCPU|GiB|MiB|Mbps|≥", line)
            for line in plain.splitlines() if line.startswith("|") and " vCPU " in line
        ]
        assert len(result["capacity rows"]) == 4 and source.count("![") >= 15, page
        setup = [code for kind, code in blocks if "sitepilot.sources" in code]
        assert len(setup) == 1, page
        checksum = re.search(r'^SOURCE_SHA256 = "([a-f0-9]{64})"',
                             (ROOT / "tests/apt_archive.py").read_text("utf-8"), re.M)[1]
        download = setup[0].split("sudo apt install sitepilot", 1)[0] + "apt download sitepilot"
        assert download in (ROOT / "docs/apt.md").read_text("utf-8"), page
        assert checksum in setup[0] and setup[0].index("sha256sum -c -") < setup[0].index("sudo install "), page
        assert "sudo apt install sitepilot &&" in setup[0] and "apt-key" not in setup[0], page
        assert "apt download sitepilot" in source and "sudo apt install --only-upgrade sitepilot" in source, page
        for token in ("32 MiB", "100 MiB", "SHA256SUMS", "127.0.0.1:19180", "RESET",
                      "8.388608", "83.89", "SITEPILOT_DISPOSABLE=yes"):
            assert token in source, (page, token)
    else:
        for token in ("127.0.0.1:3001:8080", "0.0.0.0:8080", "try_files {path} /index.html",
                      "https://example.com/a?q=9", "curl -i http://127.0.0.1:3001/health",
                      "sudo journalctl -u caddy -f", "/var/lib/caddy/.local/share/caddy"):
            assert token in plain, (page, token)
    return result


def check(group, languages):
    expected = inspect("zh", group)
    for lang in languages:
        actual = inspect(lang, group)
        for key, ref in expected.items():
            value = actual[key]
            if isinstance(ref, Counter):
                assert value == ref, (group[lang], key, "missing", ref - value, "extra", value - ref)
            else:
                assert value == ref, (group[lang], key)
    print("PASS", group["zh"].relative_to(ROOT), len(languages), "languages,",
          len(expected["headings"]), "headings,", len(expected["executable examples"]),
          "code blocks, tables, examples and links")


if __name__ == "__main__":
    for family in (MAIN, EXAMPLES):
        check(family, sys.argv[1:] or LANGS)
