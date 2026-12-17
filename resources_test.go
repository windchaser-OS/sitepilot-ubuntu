package main

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func archiveStrings(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, body := range files {
		f, e := w.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(body)); e != nil {
			t.Fatal(e)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}

func TestLocalResourcesPerPage(t *testing.T) {
	index := `<link rel="stylesheet" href="css/site.css?v=3"><img src="logo.png?x=3"><img src="logo.png"><script src="/js/main.js"></script><a href="sub/page.htm">next</a><img src="https://outside.invalid/wrong.png"><!--<img src="wrong.png">-->`
	sub := `<IMG SRC="../logo.png#id"><img src="../a%20b.jpg"><script>let s='<img src="wrong.png">'</script>`
	css := `body{background:url('../logo.png')} @font-face{src:url("/a%20b.jpg")}/* url(../wrong.png) */`
	files := map[string]string{
		"dist/index.html": index, "dist/css/site.css": css, "dist/js/main.js": "123", "dist/logo.png": "12345",
		"dist/a b.jpg": "1234567", "dist/sub/page.htm": sub, "dist/wrong.png": "unexpected asset", "dist/sub/wrong.png": "ignored",
		"dist/remote.html": `<base href="https://outside.invalid/"><img src="logo.png">`,
		"dist/rel.html":    `<base href="/js/"><script src="main.js"></script>`,
	}
	m := testManager(t)
	st, err := m.change(Change{Action: "create", Domains: "home.test"}, Upload{"site.zip", archiveStrings(t, files)})
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Pages []struct {
			Path              string
			Bytes, LocalBytes int
			Partial           bool
		}
	}
	queryReport(t, m, "pages="+st.Sites[0].ID, &result)
	want := map[string]int{"index.html": len(css) + 15, "sub/page.htm": 12, "remote.html": 0, "rel.html": 3}
	for _, p := range result.Pages {
		if p.Bytes != len(files["dist/"+p.Path]) || p.LocalBytes != p.Bytes+want[p.Path] || p.Partial {
			t.Errorf("page %s: raw %d, local %d, expected %d additional bytes", p.Path, p.Bytes, p.LocalBytes, want[p.Path])
		}
		delete(want, p.Path)
	}
	if len(want) != 0 {
		t.Fatal("missing pages", want)
	}
}

func TestBigHTMLStillHasExactRawSize(t *testing.T) {
	m := testManager(t)
	raw := strings.Repeat("a", 3<<20)
	st, err := m.change(Change{Action: "create", Domains: "large.test"}, Upload{"big.html", []byte(raw)})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Pages []struct {
			Bytes   int
			Partial bool
		}
	}
	queryReport(t, m, "pages="+st.Sites[0].ID, &got)
	if len(got.Pages) != 1 || got.Pages[0].Bytes != len(raw) || !got.Pages[0].Partial {
		t.Fatal("large documents should be flagged when reference scanning is limited", got)
	}
}
