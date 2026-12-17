package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func pack(names ...string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, n := range names {
		f, _ := w.Create(n)
		f.Write([]byte(n))
	}
	w.Close()
	return buf.Bytes()
}
func TestPublish(t *testing.T) {
	d := t.TempDir()
	if err := publish(d, "test.zip", pack("index.html", "js/app.js")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(d, "js", "app.js")); err != nil || string(b) != "js/app.js" {
		t.Fatal(err)
	}
	for _, name := range []string{"../escape", "/a", "a/../b", "a/.env", "a\\b", "C:/x", "index.html"} {
		if publish(t.TempDir(), "x.zip", pack("index.html", name)) == nil {
			t.Fatal(name)
		}
	}
	if publish(t.TempDir(), "x.zip", pack("nested/index.html")) == nil {
		t.Fatal("missing root index")
	}
}
