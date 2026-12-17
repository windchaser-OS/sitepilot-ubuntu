package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "token")
	old := newID() + newID()
	if err := writeKey(p, old); err != nil {
		t.Fatal(err)
	}
	key, err := rotateKey(p, func() error { return nil })
	if err != nil || len(key) != 48 || key == old {
		t.Fatal("rotation failed")
	}
	count := 0
	if _, err = rotateKey(p, func() error {
		count++
		if count == 1 {
			return errors.New("restart failed")
		}
		return nil
	}); err == nil {
		t.Fatal("failed restart not reported")
	}
	b, _ := os.ReadFile(p)
	if strings.TrimSpace(string(b)) != key || count != 2 {
		t.Fatal("restore failed")
	}
}
