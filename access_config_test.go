package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccessConfiguration(t *testing.T) {
	st := fixture()
	data, err := st.render()
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"include http.log.access", "exclude http.log.access", "output file /var/lib/sitepilot/access/access.log", "mode 0600", "roll_uncompressed", "roll_size 8MiB", "roll_keep 3", "request delete", "resp_headers delete", "peer ip_mask 24 48", "log_append <path {http.request.orig_uri.path}", "log_append mime {http.response.header.Content-Type}", "log_skip @pilotcheck", "remote_ip 127.0.0.1 ::1", "header X-SitePilot-Probe verify"} {
		if !strings.Contains(string(data), part) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, s := range st.Sites {
		if strings.Count(string(data), "log_append <site_id "+s.ID) != 1 {
			t.Fatalf("missing unique log identity %s", s.ID)
		}
	}
	if strings.Contains(string(data), "{http.request.uri}") {
		t.Fatal("raw queries in access log")
	}
}

func TestUpgradeAddsAccessOnlyToManagedConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Caddyfile")
	st := fixture()
	fresh, err := st.render()
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(fresh), "\n")
	legacy := []byte(first + "\n{\n admin " + socket + "\n}\nhttp://a.test, http://www.a.test {\n encode zstd gzip\n root * " + base + "/www/" + st.Sites[0].ID + "/" + st.Sites[0].Current + "\n try_files {path} /index.html\n file_server\n}\nb.test {\n encode zstd gzip\n reverse_proxy 127.0.0.1:3001\n}\n")
	for _, tc := range []struct{ was, want []byte }{{legacy, fresh}, {fresh, fresh}, {append(bytes.Clone(legacy), '#', 'x'), append(bytes.Clone(legacy), '#', 'x')}} {
		if err := os.WriteFile(path, tc.was, 0600); err != nil {
			t.Fatal(err)
		}
		if err := initialize(dir); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, tc.want) {
			t.Fatal("wrong upgrade result", err)
		}
	}
}
