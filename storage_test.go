package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func queryReport(t *testing.T, m *Manager, query string, out any) {
	t.Helper()
	h := handler(m, "admin")
	for _, key := range []string{"", "admin"} {
		r := httptest.NewRequest("GET", "http://"+addr+"/api?"+query, nil)
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if key == "" {
			if w.Code != 401 {
				t.Fatalf("unauthenticated report: %d", w.Code)
			}
			continue
		}
		if out == nil {
			if w.Code != 400 {
				t.Fatalf("%s: %d, expected rejection", query, w.Code)
			}
			return
		}
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body.String())
		}
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCapacityTracksActualReleases(t *testing.T) {
	m := testManager(t)
	publishChange := func(c Change, u Upload) State {
		t.Helper()
		st, err := m.change(c, u)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	first := publishChange(Change{Action: "create", Domains: "large.test www.large.test"}, Upload{"site.zip", pack("index.html", "two.htm", "img/logo.png")})
	id := first.Sites[0].ID
	report := func(rev, sites, bytes, previous, pages int) {
		t.Helper()
		var got struct {
			Revision, Used, Limit int
			Sizes                 map[string]struct {
				Current, Previous struct{ Bytes, Pages, Files, Allocated, Entries int }
			}
		}
		queryReport(t, m, "capacity=1", &got)
		v := got.Sizes[id]
		if got.Revision != rev || got.Used != sites || got.Limit != 200 || len(got.Sizes) != 1 || v.Current.Bytes != bytes || v.Current.Pages != pages || v.Previous.Bytes != previous || v.Current.Allocated < bytes || v.Current.Entries <= v.Current.Files {
			t.Fatalf("capacity omits versions, miscounts domains or confuses ZIP with disk: %+v", got)
		}
		if bytes == 29 && (v.Current.Files != 3 || v.Current.Entries != 5) {
			t.Fatalf("missing shared directories: %+v", v)
		}
	}
	report(1, 1, 29, 0, 2)
	var result struct {
		Current string
		Pages   []struct {
			Path  string
			Bytes int
		}
	}
	queryReport(t, m, "pages="+id, &result)
	if result.Current != first.Sites[0].Current || len(result.Pages) != 2 || result.Pages[0].Path != "index.html" || result.Pages[0].Bytes != 10 || result.Pages[1].Path != "two.htm" || result.Pages[1].Bytes != 7 {
		t.Fatalf("page sizes should include HTML and HTM only, in descending size order: %+v", result)
	}
	publishChange(Change{Action: "create", Revision: 1, Domains: "app.test", Port: 3001}, Upload{})
	publishChange(Change{Action: "edit", ID: id, Revision: 2, Domains: "large.test"}, Upload{"sample.html", []byte("hello")})
	report(3, 2, 5, 29, 1)
	publishChange(Change{Action: "toggle", ID: id, Revision: 3}, Upload{})
	publishChange(Change{Action: "rollback", ID: id, Revision: 4}, Upload{})
	report(5, 2, 29, 5, 2)
	publishChange(Change{Action: "delete", ID: id, Domains: "large.test", Revision: 5}, Upload{})
	var gone struct {
		Used  int
		Sizes map[string]any
	}
	queryReport(t, m, "capacity=1", &gone)
	if gone.Used != 1 || len(gone.Sizes) != 0 {
		t.Fatal("detached storage must not count as an active sample", gone)
	}
	queryReport(t, m, "pages="+id, nil)
}

func TestStorageReportOnUpgradeAndMissingContent(t *testing.T) {
	m := testManager(t)
	st, err := m.change(Change{Action: "create", Domains: "legacy.test"}, Upload{"site.htm", []byte("1234567")})
	if err != nil {
		t.Fatal(err)
	}
	site := st.Sites[0]
	before, err := os.ReadFile(m.config())
	if err != nil {
		t.Fatal(err)
	}
	m = &Manager{dir: m.dir}
	var size struct {
		Sizes map[string]struct{ Current struct{ Bytes int } }
	}
	queryReport(t, m, "capacity=1", &size)
	if size.Sizes[site.ID].Current.Bytes != 7 {
		t.Fatal("old versions must work without re-upload")
	}
	after, err := os.ReadFile(m.config())
	if err != nil || string(before) != string(after) {
		t.Fatal("measurement must not touch routes")
	}
	if err := os.Remove(filepath.Join(m.dir, "www", site.ID, site.Current, "index.html")); err != nil {
		t.Fatal(err)
	}
	var missing struct {
		Incomplete bool
		Remaining  *int
	}
	queryReport(t, &Manager{dir: m.dir}, "capacity=1", &missing)
	if !missing.Incomplete || missing.Remaining != nil {
		t.Fatal("unknown size masqueraded as a usable sample", missing)
	}
	queryReport(t, m, "pages=..%2Fetc", nil)
}
