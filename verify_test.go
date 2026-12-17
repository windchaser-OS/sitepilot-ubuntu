package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckMatchesContent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "index.html")
	if err := os.WriteFile(p, []byte("site A"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"site A", "site B", "site", "site A!"} {
		if got := compareIndex(p, strings.NewReader(body), defaultLocale); got.Match != (body == "site A") {
			t.Fatal(body, got)
		}
	}
}

func TestCheckRestrictedToManagedSites(t *testing.T) {
	m := testManager(t)
	if _, err := m.change(Change{Action: "create", Domains: "api.test", Port: 3001}, Upload{}); err != nil {
		t.Fatal(err)
	}
	h := handler(m, "secret")
	for _, host := range []string{"unknown.test", "127.0.0.1:9180"} {
		req := httptest.NewRequest("GET", "http://"+addr+"/api?verify="+host, nil)
		req.Header.Set("Authorization", "Bearer secret")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 400 {
			t.Fatal(host, w.Code)
		}
	}
}

func TestVerificationOnlyReadsPublishedPages(t *testing.T) {
	m := testManager(t)
	_, e := m.change(Change{Action: "create", Domains: "page.test", HTTP: true}, Upload{"a.zip", pack("index.html", "main.css", "sub/index.html")})
	if e != nil {
		t.Fatal(e)
	}
	for _, page := range []string{"../index.html", "main.css", "absent.htm", "/index.html"} {
		queryReport(t, m, "verify=page.test&page="+page, nil)
	}
}
