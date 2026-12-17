package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func accessLine(id, domain, path, method, mime, peer string, status int, size int64, at time.Time) []byte {
	b, _ := json.Marshal(map[string]any{"site_id": id, "host": domain, "method": method, "mime": mime, "path": path, "peer": peer, "status": status, "size": size, "ts": float64(at.UnixMilli()) / 1000, "bytes_read": 12, "duration": 0.01234, "request": map[string]string{"cookie": "never expose"}})
	return append(b, '\n')
}

func TestPrivateAccessRecord(t *testing.T) {
	s := fixture().Sites[0]
	at := time.Date(2026, 12, 17, 12, 0, 0, 123000000, time.UTC)
	for _, tc := range []struct {
		m, kind, addr, want string
		status              int
		page                bool
	}{
		{"GET", "text/HTML; charset=utf-8", "123.22.7.6", "123.22.7.0/24", 200, true},
		{"GET", "application/xhtml+xml", "2001:db8:abc:eeee::1", "2001:db8:abc::/48", 200, true},
		{"HEAD", "text/html", "unknown", "", 200, false},
		{"GET", "text/html", "::ffff:10.0.0.121", "10.0.0.0/24", 404, false},
		{"GET", "text/css", "", "", 200, false},
		{"POST", "text/html", "", "", 200, false},
	} {
		line := accessLine(s.ID, "WWW.A.TEST", "/abc\n\x1b?password=oops", tc.m, tc.kind, tc.addr, tc.status, 512, at)
		got, ok := parseHit(line)
		if !ok || got.View != tc.page || got.Peer != tc.want || got.Host != "www.a.test" || got.At != at.UnixMilli() || got.Sent != 512 || got.Received != 12 || got.MS < 12 || got.MS > 13 {
			t.Fatalf("bad event %+v", got)
		}
		data, _ := json.Marshal(got)
		for _, bad := range []string{"oops", "password", "never expose", "\x1b", "\n"} {
			if strings.Contains(string(data), bad) || strings.Contains(got.Path, bad) {
				t.Fatal("leaked", string(data))
			}
		}
	}
	for _, b := range [][]byte{[]byte("invalid"), []byte("{}"), accessLine(s.ID, "foo.test", "/", "GET", "", "", 200, -1, at), accessLine("x", "foo.test", "/", "GET", "", "", 200, 5, at)} {
		if _, ok := parseHit(b); ok {
			t.Fatal(string(b))
		}
	}
}

func TestCountersPeriodsAndAliases(t *testing.T) {
	now := time.Date(2026, 12, 17, 19, 40, 0, 0, time.UTC)
	var c siteCounts
	for _, ago := range []time.Duration{0, 4 * time.Minute, time.Hour, 22 * time.Hour, 6 * 24 * time.Hour, 7 * 24 * time.Hour} {
		c.add(accessHit{At: now.Add(-ago).UnixMilli(), View: ago == 0, Status: map[bool]int{true: 404, false: 200}[ago == time.Hour], Sent: 123, Received: 1})
	}
	for _, tc := range []struct {
		period         string
		requests, errs int64
	}{{"hour", 2, 0}, {"day", 3, 1}, {"week", 5, 1}} {
		got := c.sum(now, tc.period)
		if got.Requests != tc.requests || got.Views != 1 || got.Sent != 123*tc.requests || got.Received != tc.requests || got.Errors != tc.errs {
			t.Fatal(tc, got)
		}
	}
	if c.sum(now.Add(8*24*time.Hour), "week").Requests != 0 {
		t.Fatal("expired traffic")
	}
	var ring recentHits
	for i := 0; i < 130; i++ {
		ring.add(accessHit{At: now.Add(time.Duration(i) * time.Millisecond).UnixMilli(), Path: fmt.Sprintf("/%d", i)})
	}
	rows := ring.newest()
	if len(rows) != 100 || rows[0].Path != "/129" || rows[99].Path != "/30" {
		t.Fatal(len(rows), rows[0])
	}
}
