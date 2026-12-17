package main

import (
	"runtime"
)

const mib int64 = 1 << 20
const gib = 1024 * mib

type hostResources struct {
	CPUs               float64
	Memory, Available  int64
	Disk, Free, Block  int64
	Inodes, FreeInodes int64
}

func defaultHost() hostResources {
	return hostResources{CPUs: float64(runtime.NumCPU()), Block: 4096}
}

// Counts for compute and policy; bytes and inodes for file storage.
// Do not expose raw system paths, command output or process details.
type headroom struct {
	Slots, CPU, RAM                    int64
	Disk, Inodes, Largest, MostEntries int64
}

func (r *capacityReport) plan() {
	h := r.Host
	b := headroom{Slots: int64(max(0, r.Limit-r.Used))}
	b.Disk = h.Free - max(512*mib, h.Disk*15/100) - 64*mib
	b.Inodes = h.FreeInodes - h.Inodes/20
	var sample footprint
	r.Static = len(r.Sizes)
	for _, v := range r.Sizes {
		s := v.Current
		sample.Bytes += s.Bytes
		sample.Allocated += s.Allocated
		sample.Entries += s.Entries
		sample.Pages += s.Pages
		sample.Files += s.Files
		// Free space already excludes every retained version. Only reserve
		// the shortfall for a second version as big as the current one.
		b.Disk -= max(0, s.Allocated-v.Previous.Allocated)
		b.Inodes -= max(0, s.Entries-v.Previous.Entries)
		b.Largest = max(b.Largest, s.Allocated)
		b.MostEntries = max(b.MostEntries, s.Entries)
	}
	if n := int64(r.Static); n > 0 {
		for _, p := range []*int64{&sample.Bytes, &sample.Allocated, &sample.Entries, &sample.Pages, &sample.Files} {
			*p = (*p + n - 1) / n
		}
	} else {
		sample = footprint{Bytes: 10 * mib, Allocated: 10*mib + h.Block, Files: 1, Pages: 1, Entries: 2}
	}
	r.Sample = sample
	// Low-traffic guidelines, not benchmarked throughput. Allow up to 10%
	// for kernel-reserved memory on VMs sold in whole GiB tiers.
	cpuCap := r.Limit
	switch {
	case h.CPUs < 1:
		cpuCap = int(h.CPUs * 50)
	case h.CPUs < 2:
		cpuCap = 50
	}
	ramCap := 0
	switch {
	case h.Memory >= 4*gib*9/10:
		ramCap = r.Limit
	case h.Memory >= 2*gib*9/10:
		ramCap = 100
	case h.Memory >= gib*9/10:
		ramCap = 10
	}
	b.CPU = int64(max(0, cpuCap-r.Used))
	b.RAM = min(int64(max(0, ramCap-r.Used)), max(0, h.Available-max(256*mib, h.Memory*15/100))/(4*mib))
	r.Budget = b
	if r.Incomplete || h.CPUs <= 0 || h.Memory <= 0 || h.Disk <= 0 || h.Block <= 0 || sample.Allocated <= 0 {
		r.Reason = "unknown"
		r.Remaining = nil
		return
	}
	count, reason := b.Slots, "limit"
	consider := func(n int64, key string) {
		if n < count {
			count, reason = max(0, n), key
		}
	}
	consider(b.CPU, "cpu")
	consider(b.RAM, "memory")
	// Room for two releases per new site and one in-flight replacement.
	consider(max(0, b.Disk-max(b.Largest, sample.Allocated))/(2*sample.Allocated+h.Block), "disk")
	if h.Inodes > 0 {
		consider(max(0, b.Inodes-max(b.MostEntries, sample.Entries))/(2*sample.Entries+1), "inodes")
	}
	remaining := int(count)
	r.Remaining = &remaining
	r.Reason = reason
}
