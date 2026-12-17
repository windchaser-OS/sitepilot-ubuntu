package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFilesystemAndMemory(t *testing.T) {
	host := inspectHost(t.TempDir())
	if host.Memory <= 0 || host.Available < 0 || host.Available > host.Memory || host.Free < 0 || host.Disk <= 0 || host.Disk < host.Free || host.Block <= 0 || host.CPUs <= 0 {
		t.Fatalf("invalid server readings %+v", host)
	}
	if inspectHost(filepath.Join(t.TempDir(), "missing")).Disk != 0 {
		t.Fatal("do not substitute another mount for a missing path")
	}
}
func TestMemorySourceAndNestedQuota(t *testing.T) {
	h := hostResources{CPUs: 4}
	parseMemory(&h, []byte("MemTotal:   4194304 kB\nMemFree: 4 kB\nMemAvailable:  3145728 kB\n"))
	if h.Memory != 4294967296 || h.Available != 3221225472 {
		t.Fatal("expected available, not unused memory", h)
	}
	var missing hostResources
	parseMemory(&missing, []byte("MemTotal:   10 kB\nMemFree: 4 kB\n"))
	if missing.Memory != 0 {
		t.Fatal("must not infer MemAvailable without data")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "demo", "child"), 0755); err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"demo/cpu.max": "150000 100000\n", "demo/child/cpu.max": "max 100000\n",
		"demo/memory.max": "2147483648", "demo/memory.current": "2013265920",
		"demo/child/memory.max": "1073741824", "demo/child/memory.current": "4194304",
	} {
		if err := os.WriteFile(filepath.Join(dir, key), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	applyQuota(&h, dir, "/demo/child")
	if h.CPUs != 1.5 || h.Memory != 1073741824 || h.Available != 134217728 {
		t.Fatal("parent limits or consumption ignored", h)
	}
}
