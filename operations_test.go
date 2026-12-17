package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHistoryAndReload(t *testing.T) {
	m := testManager(t)
	st, err := m.change(Change{Action: "create", Domains: "a.test www.a.test"}, Upload{"private-name.html", []byte("never log this")})
	if err != nil {
		t.Fatal(err)
	}
	domain := st.Sites[0]
	c := Change{Action: "edit", ID: domain.ID, Domains: "a.test www.a.test", Revision: 1}
	if _, err = m.change(c, Upload{"bad.zip", pack("../key")}); err == nil {
		t.Fatal("unsafe archive")
	}
	saved, err := os.ReadFile(m.config())
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	m.load = func(path string) error {
		if path != m.config() {
			t.Error("reload was allowed to select another file")
		}
		calls++
		return nil
	}
	if _, err = m.change(Change{Action: "reload", Revision: 0}, Upload{}); err == nil || calls != 0 {
		t.Fatal("reload accepted stale state")
	}
	if _, err = m.change(Change{Action: "reload", Revision: 1}, Upload{}); err != nil || calls != 1 {
		t.Fatal("expected one reload", err, calls)
	}
	m.load = func(string) error { return errors.New("never log this") }
	if _, err = m.change(Change{Action: "reload", Revision: 1}, Upload{}); err == nil {
		t.Fatal("reload failure lost")
	}
	now, err := os.ReadFile(m.config())
	if err != nil || !bytes.Equal(now, saved) {
		t.Fatal("reload rewrote routes")
	}
	m = &Manager{dir: m.dir}
	var got struct {
		Revision int
		ConfigOK bool
		Events   []struct {
			Action, Domain, At string
			OK                 bool
			Revision           int
		}
	}
	queryReport(t, m, "operations=1", &got)
	events := got.Events
	if got.Revision != 1 || !got.ConfigOK || len(events) != 4 || events[0].OK || events[0].Action != "reload" || !events[1].OK || events[2].OK || events[2].Domain != "a.test" || !events[3].OK || events[3].Revision != 1 || events[3].At == "" {
		t.Fatalf("missing or misordered persistent history: %+v", got)
	}
	if err = os.WriteFile(m.config(), append(now, []byte("# edited by hand\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	queryReport(t, m, "operations=1", &got)
	if got.ConfigOK {
		t.Fatal("external changes not detected")
	}
	m.load = func(string) error { t.Fatal("unrecognized configuration reloaded"); return nil }
	if _, err = m.change(Change{Action: "reload", Revision: 1}, Upload{}); err == nil {
		t.Fatal("external changes ignored")
	}
}

func TestReleaseBackups(t *testing.T) {
	m := testManager(t)
	st, e := m.change(Change{Action: "create", Domains: "download.test"}, Upload{"one.zip", pack("index.html", "css/app.css")})
	if e != nil {
		t.Fatal(e)
	}
	id := st.Sites[0].ID
	st, e = m.change(Change{Action: "edit", ID: id, Revision: 1, Domains: "download.test"}, Upload{"index.html", []byte("second")})
	if e != nil {
		t.Fatal(e)
	}
	s := st.Sites[0]
	h := handler(m, "valid")
	get := func(id, version, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://"+addr+"/api?backup="+id+"&version="+version, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if get(id, s.Current, "wrong").Code != 401 || get("..", s.Current, "valid").Code != 400 || get(id, "..", "valid").Code != 400 || get(id, "", "valid").Code != 400 {
		t.Fatal("only authenticated retained releases may be downloaded")
	}
	for version, want := range map[string]map[string]string{s.Current: {"index.html": "second"}, s.Previous: {"index.html": "index.html", "css/app.css": "css/app.css"}} {
		w := get(id, version, "valid")
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/zip" || w.Header().Get("Content-Disposition") == "" {
			t.Fatalf("not a downloadable ZIP: %d", w.Code)
		}
		z, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
		if e != nil {
			t.Fatal(e)
		}
		if len(z.File) != len(want) {
			t.Fatal("unexpected backup contents")
		}
		for _, f := range z.File {
			in, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			data, e := io.ReadAll(in)
			in.Close()
			if e != nil || string(data) != want[f.Name] {
				t.Fatalf("bad file %s", f.Name)
			}
			delete(want, f.Name)
		}
		if len(want) > 0 {
			t.Fatal("missing files")
		}
	}
	_, e = m.change(Change{Action: "delete", ID: id, Domains: "download.test", Revision: 2}, Upload{})
	if e != nil || get(id, s.Current, "valid").Code != 400 {
		t.Fatal("detached data exposed")
	}
}
