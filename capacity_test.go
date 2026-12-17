package main

import (
	"encoding/json"
	"testing"
)

func TestResourceSnapshotOnEmptyAndMixedServer(t *testing.T) {
	m := testManager(t)
	var response struct {
		Host struct {
			CPUs  float64
			Block int64
		}
		Sample    struct{ Bytes, Pages int }
		Static    int
		Remaining *int
		Reason    string
	}
	queryReport(t, m, "capacity=1", &response)
	if response.Host.CPUs <= 0 || response.Host.Block <= 0 || response.Sample.Bytes != 10485760 || response.Static != 0 {
		t.Fatalf("expected host information and labeled 10 MiB fallback, got %+v", response)
	}
	for _, c := range []struct {
		domain  string
		content string
		port    int
	}{
		{"one.test alias.test", "12345", 0}, {"two.test", "123456789", 0}, {"app.test", "", 3001},
	} {
		st, err := m.read()
		if err != nil {
			t.Fatal(err)
		}
		var u Upload
		if c.content != "" {
			u = Upload{"site.html", []byte(c.content)}
		}
		if _, err = m.change(Change{Revision: st.Revision, Action: "create", Domains: c.domain, Port: c.port}, u); err != nil {
			t.Fatal(err)
		}
	}
	queryReport(t, m, "capacity=1", &response)
	if response.Static != 2 || response.Sample.Bytes != 7 || response.Sample.Pages != 1 {
		t.Fatalf("only independent static sites should set the baseline: %+v", response)
	}
	if response.Remaining == nil && response.Reason != "unknown" {
		t.Fatal("unknown needs an explanation")
	}
}

func TestReportLimitArithmetic(t *testing.T) {
	// Simulate snapshots via the public report shape, using hand-computed budgets.
	const fixture = `{"Used":3,"Limit":200,"Host":{"CPUs":2,"Memory":4294967296,"Available":2147483648,"Disk":10737418240,"Free":8589934592,"Inodes":10000,"FreeInodes":9000,"Block":4096},"Sizes":{"a":{"Current":{"Bytes":52428800,"Allocated":52428800,"Entries":20,"Pages":2}}}}`
	tests := []struct {
		patch  string
		count  int
		reason string
	}{
		// 8192 MiB free less 1536 buffer, 64 temp, 50 for missing rollback, 50 for next update
		{`{}`, 64, "disk"},
		{`{"Host":{"CPUs":1}}`, 47, "cpu"},
		{`{"Host":{"Memory":1073741824,"Available":734003200}}`, 7, "memory"},
		// 640 MiB left less 614.4 MiB for the system allows six 4 MiB slots.
		{`{"Host":{"Available":671088640}}`, 6, "memory"},
		{`{"Host":{"Available":0}}`, 0, "memory"},
		{`{"Host":{"Free":0}}`, 0, "disk"},
		// 663 less 500 buffer and 40 for updates leaves three groups of 41.
		{`{"Host":{"FreeInodes":663}}`, 3, "inodes"},
		{`{"Used":199}`, 1, "limit"},
		{`{"Used":200}`, 0, "limit"},
		{`{"Host":{"Disk":0}}`, -1, "unknown"},
		{`{"Incomplete":true}`, -1, "unknown"},
		{`{"Host":{"Memory":0}}`, -1, "unknown"},
		{`{"Host":{"Free":1897922560}}`, 1, "disk"},
		{`{"Host":{"Free":1845493760},"Sizes":{"a":{"Current":{"Bytes":52428800,"Allocated":52428800,"Entries":20,"Pages":2},"Previous":{"Allocated":52428800,"Entries":20}}}}`, 1, "disk"},
	}
	for _, tc := range tests {
		var r capacityReport
		if err := json.Unmarshal([]byte(fixture), &r); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(tc.patch), &r); err != nil {
			t.Fatal(err)
		}
		r.plan()
		count := -1
		if r.Remaining != nil {
			count = *r.Remaining
		}
		if count != tc.count || r.Reason != tc.reason {
			t.Errorf("%s: %d %q, want %d %q", tc.patch, count, r.Reason, tc.count, tc.reason)
		}
	}
}
