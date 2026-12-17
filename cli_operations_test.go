package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCLIOperations(t *testing.T) {
	t.Chdir(t.TempDir())
	m := testManager(t)
	st, err := m.change(Change{Action: "create", Domains: "doc.test www.doc.test", HTTP: true, SPA: true}, Upload{"site.zip", archiveStrings(t, map[string]string{"index.html": "homepage", "docs/info.htm": "before", "main.css": "css"})})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler(m, "secret"))
	defer srv.Close()
	var output bytes.Buffer
	c := console{srv.URL + "/api", "secret", nil, &output}
	run := func(input string, args ...string) error {
		t.Helper()
		output.Reset()
		c.in = bufio.NewScanner(strings.NewReader(input))
		if len(args) == 0 {
			return c.menu()
		}
		return c.command(args)
	}
	if err = os.WriteFile("new page.html", []byte("updated"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = run("n\n", "publish", "doc.test", "new page.html"); err == nil || !strings.Contains(output.String(), "替换整个网站") {
		t.Fatal("missing full-site warning", err, output.String())
	}
	for _, args := range [][]string{
		{"page", "doc.test", "not-found.html", "new page.html"}, {"page", "doc.test", "", "new page.html"},
		{"page", "doc.test", "main.css", "new page.html"}, {"page", "doc.test", "../index.html", "new page.html"},
		{"backup", "doc.test", "previous"}, {"backup", "doc.test", "invalid"}, {"reload", "doc.test"},
	} {
		if err = run("y\n", args...); err == nil {
			t.Fatal("unexpectedly accepted", args)
		}
	}
	if err = run("n\n", "page", "www.doc.test", "docs/info.htm", "new page.html"); err == nil || !strings.Contains(output.String(), "保留其他") {
		t.Fatal("cancel", err, output.String())
	}
	if err = run("n\n", "reload"); err == nil {
		t.Fatal("no reload confirmation")
	}
	if current, _ := m.read(); current.Revision != st.Revision {
		t.Fatal("changed despite rejection")
	}
	if err = run("y\n", "page", "www.doc.test", "docs/info.htm", "new page.html"); err != nil {
		t.Fatal(err)
	}
	current, _ := m.read()
	site := current.Sites[0]
	if current.Revision != 2 || !site.HTTP || !site.SPA || len(site.Domains) != 2 || site.Previous != st.Sites[0].Current {
		t.Fatal(current)
	}
	verifyZIP := func(name, body string) {
		t.Helper()
		z, err := zip.OpenReader(name)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		if info, err := os.Stat(name); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
			t.Fatal("private archive", err)
		}
		want := map[string]string{"index.html": "homepage", "docs/info.htm": body, "main.css": "css"}
		if len(z.File) != len(want) {
			t.Fatal(z.File)
		}
		for _, f := range z.File {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(r)
			r.Close()
			if err != nil || string(data) != want[f.Name] {
				t.Fatal(f.Name, string(data), err)
			}
		}
	}
	if err = run("", "backup", "doc.test", "previous"); err != nil {
		t.Fatal(err)
	}
	old, _ := filepath.Glob("doc.test-*.zip")
	if len(old) != 1 || !strings.Contains(output.String(), old[0]) {
		t.Fatal(old, output.String())
	}
	verifyZIP(old[0], "before")
	if err = run("17\nwww.doc.test\n1\n0\n"); err != nil {
		t.Fatal(err)
	}
	archives, _ := filepath.Glob("doc.test-*.zip")
	if len(archives) != 2 {
		t.Fatal(archives, output.String())
	}
	for _, file := range archives {
		if file != old[0] {
			verifyZIP(file, "updated")
		}
	}
	if err = run("16\ndoc.test\n1\nnew page.html\ny\n18\ny\n0\n"); err != nil {
		t.Fatal(err)
	}
	current, _ = m.read()
	events, ok := m.events()
	if current.Revision != 3 || !ok || events[0].Action != "reload" || !events[0].OK || !strings.Contains(output.String(), "docs/info.htm") {
		t.Fatal(current, events, output.String())
	}
	if strings.Contains(output.String(), "secret") {
		t.Fatal("token printed")
	}
}

func TestCLIBackupInvalidResponse(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, kind := range []string{"text/plain", "application/zip"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Has("backup") {
				w.Header().Set("Content-Type", kind)
				w.Header().Set("Content-Length", "100")
				w.Write([]byte("short"))
				return
			}
			io.WriteString(w, `{"Sites":[{"ID":"a","Current":"b","Domains":["broken.test"]}]}`)
		}))
		c := console{srv.URL + "/api", "secret", nil, io.Discard}
		err := c.command([]string{"backup", "broken.test", "current"})
		srv.Close()
		files, _ := os.ReadDir(".")
		if err == nil || len(files) != 0 {
			t.Fatal("invalid download retained", files, err)
		}
	}
}

func TestCLIBackupRequiresIntactHomepage(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, payload := range [][]byte{archiveStrings(t, map[string]string{"css": "only style"}), []byte("invalid zip")} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/zip")
			w.Write(payload)
		}))
		c := console{srv.URL + "/api", "secret", nil, io.Discard}
		err := c.backup(Site{ID: "abc", Current: "v", Domains: []string{"doc.test"}}, []string{"current"})
		srv.Close()
		files, _ := os.ReadDir(".")
		if err == nil || len(files) > 0 {
			t.Fatal("backup without a homepage", files, err)
		}
	}
}
