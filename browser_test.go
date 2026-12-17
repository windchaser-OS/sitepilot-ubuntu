package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Run against a disposable store. Caddy integration is exercised in tests/ubuntu.py.
func TestBrowser(t *testing.T) {
	if os.Getenv("SITEPILOT_BROWSER") != "1" {
		t.Skip("opt in with SITEPILOT_BROWSER=1")
	}
	m := testManager(t)
	if err := os.Mkdir(filepath.Join(m.dir, "access"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := m.startMonitoring(ctx)
	defer func() { cancel(); <-done }()
	token := newID() + newID()
	h := handler(m, token)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	defer server.Close()
	cmd := exec.Command("python", "tests/browser.py", server.URL)
	cmd.Env = append(os.Environ(), "SITEPILOT_TEST_TOKEN="+token)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
