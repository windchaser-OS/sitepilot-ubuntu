package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAutoProxy(t *testing.T) {
	m := testManager(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" || r.URL.Path != "/" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected probe")
		}
		http.Redirect(w, r, "/login", 302)
	}))
	defer server.Close()
	p := server.Listener.Addr().(*net.TCPAddr).Port
	m.ports = []int{2019, p, 9180}
	found := m.applications(context.Background())
	if len(found) != 1 || found[0] != p {
		t.Fatal(found)
	}
	c := Change{Action: "create", Domains: "backend.test", Port: p, AutoProxy: true}
	if _, e := m.change(c, Upload{}); e != nil {
		t.Fatal(e)
	}
	server.Close()
	c.Domains = "other.test"
	c.Revision++
	if _, e := m.change(c, Upload{}); e != errNoApp {
		t.Fatal(e)
	}
	if s, _ := m.read(); s.Revision != 1 || len(s.Sites) != 1 {
		t.Fatal(s)
	}
}
