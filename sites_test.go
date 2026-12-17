package main

import (
	"strings"
	"testing"
)

func fixture() State {
	return State{Sites: []Site{
		{ID: "1234567890abcdef12345678", Domains: []string{"a.test", "www.a.test"}, Current: "111111111111111111111111", Enabled: true, HTTP: true, SPA: true},
		{ID: "abcdefabcdefabcdefabcdef", Domains: []string{"b.test"}, Port: 3001, Enabled: true},
	}}
}
func TestRouting(t *testing.T) {
	st := fixture()
	b, err := st.render()
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"http://a.test, http://www.a.test {", "b.test {", "reverse_proxy 127.0.0.1:3001", "try_files {path} /index.html"} {
		if !strings.Contains(string(b), part) {
			t.Fatal(part)
		}
	}
	got, err := decode(b)
	if err != nil || len(got.Sites) != 2 {
		t.Fatal(err)
	}
	got.Sites[1].Enabled = false
	b, _ = got.render()
	if strings.Contains(string(b), "b.test") {
		t.Fatal("paused site exposed")
	}
}
func TestRejected(t *testing.T) {
	for _, bad := range []string{"", "localhost", "127.0.0.1", "https://a.test", "a.test", "a.abc\n}", "a.localhost", "*.test", "bad-.test", "_a.test", "a..b", "a.test:90"} {
		st := fixture()
		st.Sites[1].Domains = []string{bad}
		if _, err := st.render(); err == nil {
			t.Fatal(bad)
		}
	}
	for _, p := range []int{-1, 80, 443, 2019, 9180, 65536} {
		st := fixture()
		st.Sites[1].Port = p
		if st.validate() == nil {
			t.Fatal(p)
		}
	}
}
