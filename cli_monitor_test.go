package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMonitorCLI(t *testing.T) {
	const id = "site-1"
	rate := 1024.0
	cpu := 24.0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("unexpected client")
		}
		q := r.URL.Query()
		if !q.Has("monitor") {
			json.NewEncoder(w).Encode(State{Revision: 4, Sites: []Site{{ID: id, Domains: []string{"docs.test", "alias.test"}, HTTP: true}}})
			return
		}
		if q.Has("logs") && q.Get("site") != "" && q.Get("site") != id {
			t.Error("alias not resolved")
		}
		report := monitorReport{Ready: true, Revision: 4, Now: 1700000088, Start: 1700000000, Since: 1699900000, Updated: 1700000087,
			Samples: []hostPoint{{At: 1700000087, CPU: &cpu, TX: &rate, UsedRAM: 512, RAM: 1024, UsedDisk: 1024, Disk: 2048}},
			Sites:   []siteTraffic{{ID: id, Name: "docs.test", trafficTotals: trafficTotals{Views: 7, Requests: 14, Sent: 4096}}},
			Logs:    []accessHit{{At: 1700000086000, Host: "alias.test", Path: "/example\x1b[2J", Status: 404, Peer: "192.0.2.0/24", Method: "GET"}}, Matches: 1}
		json.NewEncoder(w).Encode(report)
	}))
	defer srv.Close()
	var output bytes.Buffer
	c := console{srv.URL + "/api", "secret", nil, &output}
	for _, args := range [][]string{{"monitor"}, {"monitor", "hour"}, {"monitor", "week"}, {"monitor", "day"}, {"logs"}, {"logs", "alias.test"}, {"logs", "http://docs.test/"}} {
		output.Reset()
		if err := c.command(args); err != nil {
			t.Fatal(args, err)
		}
		s := output.String()
		if args[0] == "monitor" {
			for _, part := range []string{"24.0%", "1.00 KiB/s", "docs.test", "4.00 KiB", "UTC", "14"} {
				if !strings.Contains(s, part) {
					t.Fatal(part, s)
				}
			}
		} else if !strings.Contains(s, "404") || !strings.Contains(s, "/example") || strings.ContainsRune(s, '\x1b') {
			t.Fatal("unsafe or incomplete log", s)
		}
	}
	for _, args := range [][]string{{"monitor", "forever"}, {"monitor", "day", "extra"}, {"logs", "other.test"}, {"logs", "docs.test", "etc"}} {
		if err := c.command(args); err == nil {
			t.Fatal("invalid command", args)
		}
	}
	output.Reset()
	c.in = bufio.NewScanner(strings.NewReader("19\n20\nalias.test\n0\n"))
	if err := c.menu(); err != nil || !strings.Contains(output.String(), "24.0%") || !strings.Contains(output.String(), "404") {
		t.Fatal("monitor menu", err)
	}
}
