package main

import (
	"math"
	"testing"
	"time"
)

func TestHostSampleDeltas(t *testing.T) {
	cpuA := parseCPUCounters([]byte("cpu 10 10 30 60 5 2 3 4 10 5\ncpu0 9 9\n"))
	cpuB := parseCPUCounters([]byte("cpu 30 10 39 115 10 5 6 9 20 12\n"))
	// Additional idle + iowait are 60 ticks. Guest fields overlap user and nice.
	if !cpuA.valid || cpuA.total != 124 || cpuA.idle != 65 {
		t.Fatal(cpuA)
	}
	at := time.Unix(1500000000, 0)
	a := hostReading{at: at, cpu: cpuA, links: map[string]linkCounter{"eth0": {1000, 500}, "gone": {9000, 80}}}
	b := hostReading{at: at.Add(2500 * time.Millisecond), cpu: cpuB, links: map[string]linkCounter{"eth0": {3500, 5500}, "new": {6000, 1000}}}
	p := hostDelta(a, b)
	if p.CPU == nil || math.Abs(*p.CPU-40) > 0.001 || p.RX == nil || *p.RX != 1000 || p.TX == nil || *p.TX != 2000 {
		t.Fatalf("unexpected delta %+v", p)
	}
	if p = hostDelta(b, b); p.CPU != nil || p.RX != nil {
		t.Fatal("do not invent rates without elapsed time")
	}
	b.at = at.Add(3 * time.Second)
	b.links["eth0"] = linkCounter{100, 120}
	b.cpu.total = 1
	if p = hostDelta(a, b); p.RX != nil || p.TX != nil || p.CPU != nil {
		t.Fatal("counter reset incorrectly counted")
	}
	if p = hostDelta(hostReading{}, b); p.RX != nil || p.CPU != nil {
		t.Fatal("first sample isn't a rate")
	}
}

func TestInterfacesAndBadCounters(t *testing.T) {
	raw := []byte("header\n lo: 999 0 0 0 0 0 0 0 999 0 0 0 0 0 0 0\n enp0s1: 11 0 0 0 0 0 0 0 12 0 0 0 0 0 0 0\n veth: 13 0 0 0 0 0 0 0 14 0 0 0 0 0 0 0\n err: 5 -4\n bad: x 0 0 0 0 0 0 0 10\n")
	all := parseLinkCounters(raw, nil)
	if len(all) != 2 || all["enp0s1"] != (linkCounter{11, 12}) {
		t.Fatal(all)
	}
	chosen := parseLinkCounters(raw, map[string]bool{"enp0s1": true})
	if len(chosen) != 1 || chosen["enp0s1"].tx != 12 {
		t.Fatal(chosen)
	}
	for _, line := range []string{"cpu0 1 2 3 4", "cpu 5", "cpu x 1 2 3", ""} {
		if parseCPUCounters([]byte(line)).valid {
			t.Fatal(line)
		}
	}
}

func TestResourceHistory(t *testing.T) {
	var h hostHistory
	at := time.Unix(1700000000, 0)
	for i := 0; i < 105; i++ {
		h.add(hostReading{at: at.Add(time.Duration(i) * 3 * time.Second), memory: 2048, available: 512, disk: 4096, diskFree: 3000, diskAvailable: 2900})
	}
	points := h.snapshot()
	if len(points) != 21 || points[20].At-points[0].At != 60 || points[20].UsedRAM != 1536 || points[20].UsedDisk != 1096 || points[20].AvailableDisk != 2900 {
		t.Fatal(points)
	}
	points[0].At = 0
	if h.snapshot()[0].At == 0 {
		t.Fatal("history slice escaped")
	}
}
