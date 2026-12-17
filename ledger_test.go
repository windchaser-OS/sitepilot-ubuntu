package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrafficResumeAndRotation(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "access")
	if err := os.Mkdir(logs, 0700); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(logs, "access.log")
	now := time.Date(2026, 12, 17, 17, 40, 0, 0, time.UTC)
	sites := fixture()
	a, b := sites.Sites[0], sites.Sites[1]
	line := func(id, domain string, dt int) []byte {
		return accessLine(id, domain, "/welcome?key=never", "GET", "text/html", "192.0.2.129", 200, 300, now.Add(time.Duration(dt)*time.Second))
	}
	first := line(a.ID, a.Domains[0], -4)
	second := line(a.ID, a.Domains[1], -3)
	add := func(v []byte) {
		f, err := os.OpenFile(data, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(v); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	count := func(store *trafficLedger, id string, n int64) {
		t.Helper()
		s := store.book.Sites[id]
		if s == nil || s.sum(now, "day").Requests != n || int64(len(store.recent[id].newest())) != n {
			t.Fatalf("want %d: %+v", n, s)
		}
	}
	l := loadLedger(dir, now)
	add(first)
	add(second[:11])
	l.poll(now, sites)
	count(l, a.ID, 1)
	add(second[11:])
	l.poll(now, sites)
	l.poll(now, sites)
	count(l, a.ID, 2)
	l.flush()
	raw, err := os.ReadFile(filepath.Join(dir, "traffic.json"))
	if err != nil || bytes.Contains(raw, []byte("never")) || bytes.Contains(raw, []byte("192.0.2")) || bytes.Contains(raw, []byte("welcome")) {
		t.Fatal(err, string(raw))
	}
	// Simulate a restart with a rotation, plus requests received while the
	// manager was offline. The edge process serves traffic independently.
	if err := os.Rename(data, filepath.Join(logs, "access-2026-12-17T17-39-59.123-size.log")); err != nil {
		t.Fatal(err)
	}
	add(line(a.ID, a.Domains[1], -2))
	add(line(b.ID, b.Domains[0], -1))
	l = loadLedger(dir, now)
	l.poll(now, sites)
	count(l, a.ID, 3)
	count(l, b.ID, 1)
	if l.fault || l.book.Skipped != 0 {
		t.Fatal("unexpected read error")
	}
	if err := os.Rename(data, filepath.Join(logs, "access-2026-12-17T17-40-00.123-time.log")); err != nil {
		t.Fatal(err)
	}
	add([]byte("bad line\n" + strings.Repeat("x", 100000) + "\n"))
	add([]byte("{\"logger\":\"http.log.access\",\"status\":308}\n{\"logger\":\"http.log.access\",\"msg\":\"NOP\",\"status\":0}\n"))
	add(line(a.ID, a.Domains[0], 0))
	l.poll(now, sites)
	l.poll(now, sites)
	count(l, a.ID, 4)
	if l.book.Skipped != 2 {
		t.Fatal(l.book.Skipped)
	}
	l.flush()
	l = loadLedger(dir, now)
	l.poll(now, sites)
	count(l, a.ID, 4)
	if l.book.Skipped != 2 {
		t.Fatal("bad lines counted twice")
	}
	sites.Sites = sites.Sites[1:]
	l.poll(now, sites)
	if l.book.Sites[a.ID] != nil || l.recent[a.ID] != nil {
		t.Fatal("deleted site data retained in memory")
	}
	l.poll(now.Add(8*24*time.Hour), sites)
	if r := l.recent[b.ID]; r != nil && len(r.newest()) != 0 {
		t.Fatal("old events not expired")
	}
}

func TestRecoverTrafficAfterBadState(t *testing.T) {
	dir := t.TempDir()
	st := fixture()
	now := time.Now()
	if err := os.WriteFile(filepath.Join(dir, "traffic.json"), []byte("truncated"), 0600); err != nil {
		t.Fatal(err)
	}
	l := loadLedger(dir, now)
	l.poll(now, st)
	if !l.fault || !l.book.Partial {
		t.Fatal("missing log folder or unreadable totals must be reported")
	}
	if err := os.Mkdir(filepath.Join(dir, "access"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "access", "access.log"), accessLine(st.Sites[0].ID, "a.test", "/", "GET", "text/html", "1.1.1.1", 200, 1, now), 0600); err != nil {
		t.Fatal(err)
	}
	l.poll(now, st)
	if l.fault || !l.book.Partial || l.book.Sites[st.Sites[0].ID].sum(now, "day").Views != 1 {
		t.Fatal("failed to rebuild")
	}
}

func TestNewRouteDuringPoll(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "access")
	if err := os.Mkdir(logs, 0700); err != nil {
		t.Fatal(err)
	}
	st := fixture()
	now := time.Now()
	s := st.Sites[0]
	if err := os.WriteFile(filepath.Join(logs, "access.log"), accessLine(s.ID, "a.test", "/", "GET", "text/html", "", 200, 10, now), 0600); err != nil {
		t.Fatal(err)
	}
	l := loadLedger(dir, now)
	l.poll(now, State{})
	l.poll(now.Add(time.Second), st)
	if c := l.book.Sites[s.ID]; c == nil || c.sum(now, "day").Requests != 1 {
		t.Fatal("missed the first hit on a new route")
	}
}
