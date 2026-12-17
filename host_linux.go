package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Ask the filesystem containing the actual www directory, not necessarily /.
// Bavail excludes blocks reserved for root; SitePilot is unprivileged.
func inspectHost(dir string) hostResources {
	h := defaultHost()
	target := filepath.Join(dir, "www")
	if _, err := os.Lstat(target); os.IsNotExist(err) {
		target = dir
	}
	var st syscall.Statfs_t
	if syscall.Statfs(target, &st) == nil && st.Bsize > 0 {
		h.Block = st.Bsize
		unit := st.Frsize
		if unit <= 0 {
			unit = st.Bsize
		}
		h.Disk = int64(st.Blocks) * unit
		h.Free = int64(st.Bavail) * unit
		h.Inodes = int64(st.Files)
		h.FreeInodes = int64(st.Ffree)
	}
	raw, _ := os.ReadFile("/proc/meminfo")
	parseMemory(&h, raw)
	groups, _ := os.ReadFile("/proc/self/cgroup")
	for _, line := range strings.Split(string(groups), "\n") {
		if path, ok := strings.CutPrefix(line, "0::"); ok && filepath.IsAbs(path) {
			applyQuota(&h, "/sys/fs/cgroup", path)
			break
		}
	}
	return h
}

func parseMemory(h *hostResources, raw []byte) {
	var total, available int64 = -1, -1
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil || n < 0 {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			total = n * 1024
		case "MemAvailable:":
			available = n * 1024
		}
	}
	if total > 0 && available >= 0 {
		h.Memory = total
		h.Available = min(total, available)
	}
}

// A parent cgroup can be busier or more restrictive than the service.
// Take the smallest visible quota and the smallest remaining allowance.
func applyQuota(h *hostResources, root, group string) {
	read := func(dir, name string) string {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		return strings.TrimSpace(string(b))
	}
	for path := filepath.Clean("/" + group); ; path = filepath.Dir(path) {
		dir := filepath.Join(root, path)
		if f := strings.Fields(read(dir, "cpu.max")); len(f) == 2 {
			quota, _ := strconv.ParseInt(f[0], 10, 64)
			period, _ := strconv.ParseInt(f[1], 10, 64)
			if quota > 0 && period > 0 {
				h.CPUs = min(h.CPUs, float64(quota)/float64(period))
			}
		}
		if ceiling, err := strconv.ParseInt(read(dir, "memory.max"), 10, 64); err == nil && ceiling >= 0 {
			h.Memory = min(h.Memory, ceiling)
			used, e := strconv.ParseInt(read(dir, "memory.current"), 10, 64)
			if e != nil || used < 0 {
				h.Memory, h.Available = 0, 0
			} else {
				h.Available = min(h.Available, max(0, ceiling-used))
			}
		}
		if path == "/" {
			break
		}
	}
}
