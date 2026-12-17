package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const maxUpload = 32 << 20
const maxExpanded = 100 << 20

func newID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

func publish(dir, filename string, data []byte) error {
	if len(data) == 0 || len(data) > maxUpload {
		return problem("badSize")
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".html", ".htm":
		return os.WriteFile(filepath.Join(dir, "index.html"), data, 0640)
	case ".zip":
	default:
		return problem("badFile")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 3000 {
		return problem("badZip")
	}
	var total uint64
	// Peel a single enclosing folder only if every file shares it. Validate
	// original paths first, so a malicious prefix can never be stripped away.
	var folder string
	first := true
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if !utf8.ValidString(n) || !fs.ValidPath(n) || strings.ContainsAny(n, "\\:\x00") || len(n) > 1024 || (!f.Mode().IsRegular() && !f.Mode().IsDir()) {
			return problem("unsafeZip")
		}
		for _, seg := range strings.Split(n, "/") {
			if strings.HasPrefix(seg, ".") || strings.EqualFold(seg, "__MACOSX") {
				return problem("hiddenZip")
			}
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 > maxExpanded-total {
			return problem("expandedZip")
		}
		total += f.UncompressedSize64
		if first {
			first = false
			if top, _, ok := strings.Cut(n, "/"); ok {
				folder = top + "/"
			}
		} else if !strings.HasPrefix(n, folder) {
			folder = ""
		}
	}
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if err := extract(f, filepath.Join(dir, strings.TrimPrefix(f.Name, folder))); err != nil {
			return err
		}
	}
	if info, e := os.Stat(filepath.Join(dir, "index.html")); e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return problem("missingIndex")
	}
	return nil
}

func extract(f *zip.File, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0750); err != nil {
		return err
	}
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(src, int64(f.UncompressedSize64)+1))
	closeErr := out.Close()
	if err != nil || uint64(n) != f.UncompressedSize64 {
		return problem("corruptZip")
	}
	return closeErr
}
