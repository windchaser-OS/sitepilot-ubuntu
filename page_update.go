package main

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func validTarget(name string, files map[string]int64) bool {
	_, exists := files[name]
	return exists && isPage(name) && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00")
}

// Build a separate release from the existing inventory. The browser can
// select an existing page, never a destination path outside that inventory.
// Physical copies keep both versions independent even after a failed reload.
func (m *Manager) replacePage(id, version, dest, page string, body []byte) error {
	if len(body) == 0 || len(body) > maxUpload {
		return problem("badSize")
	}
	dir, err := m.versionDir(id, version)
	if err != nil {
		return problem("missingSite")
	}
	files := make(map[string]int64)
	size, err := measure(context.Background(), dir, 4096, files)
	if err != nil || !validTarget(page, files) {
		return problem("invalidPage")
	}
	if size.Bytes-files[page]+int64(len(body)) > maxExpanded {
		return problem("expandedZip")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for name, n := range files {
		dst := filepath.Join(dest, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(dst), 0750); err != nil {
			return err
		}
		if name == page {
			if err = os.WriteFile(dst, body, 0640); err != nil {
				return err
			}
			continue
		}
		if err = copyAsset(root, name, dst, n); err != nil {
			return err
		}
	}
	return nil
}

func copyAsset(root *os.Root, name, dst string, n int64) error {
	src, err := root.Open(filepath.FromSlash(name))
	if err != nil {
		return err
	}
	defer src.Close()
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	written, err := io.Copy(f, io.LimitReader(src, n+1))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if written != n {
		return io.ErrUnexpectedEOF
	}
	return closeErr
}
