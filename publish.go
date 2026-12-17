package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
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
		return errors.New("请选择 32 MiB 以内的文件")
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".html", ".htm":
		return os.WriteFile(filepath.Join(dir, "index.html"), data, 0640)
	case ".zip":
	default:
		return errors.New("仅支持 HTML 或 ZIP")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 3000 {
		return errors.New("ZIP 格式错误或条目超过 3000 个")
	}
	var total uint64
	// Peel a single enclosing folder only if every file shares it. Validate
	// original paths first, so a malicious prefix can never be stripped away.
	var folder string
	first := true
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if !utf8.ValidString(n) || !fs.ValidPath(n) || strings.ContainsAny(n, "\\:\x00") || len(n) > 1024 || (!f.Mode().IsRegular() && !f.Mode().IsDir()) {
			return errors.New("压缩包包含不安全的路径或特殊文件")
		}
		for _, seg := range strings.Split(n, "/") {
			if strings.HasPrefix(seg, ".") || strings.EqualFold(seg, "__MACOSX") {
				return errors.New("请移除隐藏文件、隐藏目录和 __MACOSX 后再打包")
			}
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 > maxExpanded-total {
			return errors.New("解压总大小不得超过 100 MiB")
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
		return errors.New("ZIP 中找不到非空的 index.html。请将首页放在压缩包顶层，或将整个网站放入同一个一级文件夹")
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
		return errors.New("ZIP 数据损坏")
	}
	return closeErr
}
