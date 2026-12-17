package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceOnlyOneExistingPage(t *testing.T) {
	m := testManager(t)
	st, err := m.change(Change{Action: "create", Domains: "doc.test www.doc.test"}, Upload{"base.zip", archiveStrings(t, map[string]string{
		"index.html": "home", "news/post.htm": "first", "news/style.css": "css", "img.png": "image",
	})})
	if err != nil {
		t.Fatal(err)
	}
	s := st.Sites[0]
	c := Change{ID: s.ID, Action: "edit", Domains: "doc.test www.doc.test", Revision: 1}
	edit := func(page string, upload Upload) (State, error) {
		t.Helper()
		data, e := json.Marshal(map[string]string{"Page": page})
		if e != nil || json.Unmarshal(data, &c) != nil {
			t.Fatal(e)
		}
		return m.change(c, upload)
	}
	html := Upload{"new.html", []byte("published")}
	st, err = edit("news/post.htm", html)
	if err != nil {
		t.Fatal(err)
	}
	s = st.Sites[0]
	verify := func(version, name, expected string) {
		t.Helper()
		data, e := os.ReadFile(filepath.Join(m.dir, "www", s.ID, version, name))
		if e != nil || string(data) != expected {
			t.Fatalf("%s got %q, expected %s: %v", name, data, expected, e)
		}
	}
	verify(s.Current, "news/post.htm", "published")
	verify(s.Current, "index.html", "home")
	verify(s.Current, "img.png", "image")
	verify(s.Previous, "news/post.htm", "first")
	c.Revision = 2
	for _, p := range []string{"news/style.css", "../index.html", "missing.html", "news/../index.html", "/index.html", "./index.html", "news\\post.htm"} {
		if _, err := edit(p, html); err == nil {
			t.Fatalf("accepted invalid target %q", p)
		}
	}
	if _, e := edit("index.html", Upload{"replace.zip", pack("index.html")}); e == nil {
		t.Fatal("accepted nested zip")
	}
	if _, e := edit("index.html", Upload{}); e == nil {
		t.Fatal("empty replacement")
	}
	st, err = edit("index.html", html)
	if err != nil {
		t.Fatal(err)
	}
	s = st.Sites[0]
	verify(s.Current, "index.html", "published")
	verify(s.Current, "news/post.htm", "published")
	verify(s.Current, "news/style.css", "css")
	verify(s.Previous, "index.html", "home")
	st, err = m.change(Change{Action: "rollback", Revision: 3, ID: s.ID}, Upload{})
	if err != nil {
		t.Fatal(err)
	}
	verify(st.Sites[0].Current, "index.html", "home")
}
