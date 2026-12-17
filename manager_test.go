package main

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	m := &Manager{dir: t.TempDir(), ports: []int{3001}, load: func(string) error { return nil }}
	if e := initialize(m.dir); e != nil {
		t.Fatal(e)
	}
	return m
}
func TestLifecycle(t *testing.T) {
	m := testManager(t)
	c := Change{Action: "create", Domains: "Site.test， www.site.test"}
	u := Upload{"x.html", []byte("v1")}
	a, e := m.change(c, u)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.change(c, u); e == nil {
		t.Fatal("stale write")
	}
	c.Action = "edit"
	c.Revision = 1
	c.ID = a.Sites[0].ID
	before, _ := os.ReadFile(m.config())
	m.load = func(string) error { return errors.New("fail") }
	if _, e = m.change(c, u); e == nil {
		t.Fatal("incorrect load success")
	}
	after, _ := os.ReadFile(m.config())
	if !bytes.Equal(before, after) {
		t.Fatal("failed transaction")
	}
	m.load = func(string) error { return nil }
	b, e := m.change(c, Upload{"b.html", []byte("v2")})
	if e != nil || b.Sites[0].Previous != a.Sites[0].Current {
		t.Fatal(e)
	}
	c.Action = "rollback"
	c.Revision++
	r, e := m.change(c, Upload{})
	if e != nil || r.Sites[0].Current != a.Sites[0].Current {
		t.Fatal(e)
	}
	c.Action = "toggle"
	c.Revision++
	r, e = m.change(c, Upload{})
	if e != nil || r.Sites[0].Enabled {
		t.Fatal(e)
	}
	c.Action = "delete"
	c.Revision++
	if _, e = m.change(c, Upload{}); e == nil {
		t.Fatal("confirmation")
	}
	c.Domains = "site.test"
	r, e = m.change(c, Upload{})
	if e != nil || len(r.Sites) != 0 {
		t.Fatal(e)
	}
}
func TestProxyPolicy(t *testing.T) {
	m := testManager(t)
	c := Change{Action: "create", Domains: "api.example.com", Port: 9090}
	if _, e := m.change(c, Upload{}); e == nil {
		t.Fatal("unexpected port")
	}
	c.Port = 3001
	if _, e := m.change(c, Upload{}); e != nil {
		t.Fatal(e)
	}
}
