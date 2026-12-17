package main

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

const monitorInterval = 3 * time.Second

type cpuCounter struct {
	total, idle uint64
	valid       bool
}
type linkCounter struct{ rx, tx uint64 }
type hostReading struct {
	at                                               time.Time
	cpu                                              cpuCounter
	links                                            map[string]linkCounter
	memory, available, disk, diskFree, diskAvailable int64
}
type hostPoint struct {
	At int64
	// nil means that a delta is unavailable, rather than a measured zero.
	CPU, RX, TX                                 *float64
	RAM, UsedRAM, Disk, UsedDisk, AvailableDisk int64
	Interfaces                                  int
}
type hostHistory struct {
	mu     sync.RWMutex
	prev   hostReading
	points []hostPoint
}

func parseCPUCounters(raw []byte) cpuCounter {
	line, _, _ := strings.Cut(string(raw), "\n")
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return cpuCounter{}
	}
	var count cpuCounter
	// user and nice include guest time. Sum only through steal.
	for i, field := range fields[1:min(len(fields), 9)] {
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return cpuCounter{}
		}
		count.total += n
		if i == 3 || i == 4 {
			count.idle += n
		}
	}
	count.valid = true
	return count
}

func parseLinkCounters(raw []byte, preferred map[string]bool) map[string]linkCounter {
	result := make(map[string]linkCounter)
	for line := range strings.SplitSeq(string(raw), "\n") {
		name, columns, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" || name == "lo" || len(preferred) > 0 && !preferred[name] {
			continue
		}
		fields := strings.Fields(columns)
		if len(fields) < 9 {
			continue
		}
		rx, e := strconv.ParseUint(fields[0], 10, 64)
		tx, f := strconv.ParseUint(fields[8], 10, 64)
		if e == nil && f == nil {
			result[name] = linkCounter{rx, tx}
		}
	}
	return result
}

func hostDelta(a, b hostReading) hostPoint {
	p := hostPoint{At: b.at.Unix(), Interfaces: len(b.links), RAM: b.memory, UsedRAM: max(0, b.memory-b.available), Disk: b.disk, UsedDisk: max(0, b.disk-b.diskFree), AvailableDisk: b.diskAvailable}
	dt := b.at.Sub(a.at).Seconds()
	if a.at.IsZero() || dt <= 0 {
		return p
	}
	if a.cpu.valid && b.cpu.valid && b.cpu.total > a.cpu.total && b.cpu.idle >= a.cpu.idle {
		elapsed, idle := b.cpu.total-a.cpu.total, b.cpu.idle-a.cpu.idle
		if idle <= elapsed {
			v := float64(elapsed-idle) * 100 / float64(elapsed)
			p.CPU = &v
		}
	}
	var rx, tx float64
	for name, y := range b.links {
		x, ok := a.links[name]
		if !ok || y.rx < x.rx || y.tx < x.tx {
			continue
		}
		rx += float64(y.rx-x.rx) / dt
		tx += float64(y.tx-x.tx) / dt
		p.RX = &rx
		p.TX = &tx
	}
	return p
}

func (h *hostHistory) add(next hostReading) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.points) == 21 {
		h.points = h.points[1:]
	}
	h.points = append(h.points, hostDelta(h.prev, next))
	h.prev = next
}
func (h *hostHistory) snapshot() []hostPoint {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return append([]hostPoint{}, h.points...)
}
