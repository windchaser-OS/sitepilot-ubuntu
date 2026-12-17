package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func validSiteArgs(action string, count int) bool {
	switch action {
	case "page":
		return count == 2 || count == 4
	case "publish":
		return count == 3
	case "backup", "verify", "proxy":
		return count == 2 || count == 3
	case "enable", "disable", "rollback", "remove", "logs":
		return count == 2
	}
	return false
}

// The menu lists only the current release. The service also validates the
// selected path against the inventory and checks the revision at commit.
func (c *console) selectPage(s Site, args []string) (string, string, error) {
	if s.Port != 0 {
		return "", "", errors.New(tr("typeConflict"))
	}
	var list pageList
	if err := c.call("?pages="+url.QueryEscape(s.ID), nil, "", &list); err != nil {
		return "", "", err
	}
	if list.Current != s.Current {
		return "", "", errors.New(tr("stale"))
	}
	var path, file string
	if len(args) == 0 {
		for i, p := range list.Pages {
			fmt.Fprintf(c.out, "%4d  %s  ·  %s\n", i+1, strconv.Quote(p.Path), byteSize(p.Bytes))
		}
		n, err := strconv.Atoi(c.ask(tr("chooseNumber")))
		if err != nil || n < 1 || n > len(list.Pages) {
			return "", "", errors.New(tr("cancelled"))
		}
		path = list.Pages[n-1].Path
		file = c.ask(tr("htmlPath"))
	} else {
		path, file = args[0], args[1]
	}
	if !isPage(file) {
		return "", "", errors.New(tr("invalidPage"))
	}
	for _, p := range list.Pages {
		if p.Path == path && path != "" {
			return path, file, nil
		}
	}
	return "", "", errors.New(tr("invalidPage"))
}

func (c *console) reloadRoutes(revision int) error {
	fmt.Fprintln(c.out, tr("reloadNote"))
	if !strings.EqualFold(c.ask(tr("reloadRoutes")+"? [y/N]"), "y") {
		return errors.New(tr("cancelled"))
	}
	var result overview
	if err := c.call("", &Change{Action: "reload", Revision: revision}, "", &result); err != nil {
		return err
	}
	fmt.Fprintln(c.out, tr("reloadRoutes"), "·", tr("pass"), "·", result.Revision)
	return nil
}

func (c *console) backup(s Site, args []string) error {
	if s.Port != 0 || len(s.Domains) == 0 || !domainOK(s.Domains[0]) {
		return errors.New(tr("typeConflict"))
	}
	var selected string
	if len(args) == 0 {
		fmt.Fprintln(c.out, "1  "+tr("backupCurrent"))
		if s.Previous != "" {
			fmt.Fprintln(c.out, "2  "+tr("backupPrevious"))
		}
		selected = map[string]string{"1": "current", "2": "previous"}[c.ask(tr("chooseNumber"))]
	} else {
		selected = args[0]
	}
	version := s.Current
	switch selected {
	case "previous":
		version = s.Previous
		if version == "" {
			return errors.New(tr("noPrevious"))
		}
	case "current":
	default:
		return errors.New(tr("badInput"))
	}
	query := "?backup=" + url.QueryEscape(s.ID) + "&version=" + url.QueryEscape(version)
	return c.send("GET", query, "", nil, func(res *http.Response) error {
		// Bound the compressed response including names and headers. Never use
		// a server-provided filename, overwrite a file or keep a partial download.
		if res.Header.Get("Content-Type") != "application/zip" || res.ContentLength <= 0 || res.ContentLength > maxExpanded+8*mib {
			return errors.New(tr("exportFailed"))
		}
		prefix := s.Domains[0]
		if len(prefix) > 180 {
			prefix = prefix[:180]
		}
		f, err := os.CreateTemp(".", prefix+"-"+selected+"-*.zip")
		if err != nil {
			return err
		}
		name := f.Name()
		ok := false
		defer func() {
			if !ok {
				os.Remove(name)
			}
		}()
		n, err := io.Copy(f, io.LimitReader(res.Body, res.ContentLength+1))
		complete := err == nil && n == res.ContentLength && intactArchive(f, n)
		closeErr := f.Close()
		if !complete || closeErr != nil {
			return errors.New(tr("exportFailed"))
		}
		ok = true
		fmt.Fprintln(c.out, tr("exportSite"), "·", name, "·", byteSize(n))
		return nil
	})
}

// Verify every entry's size and CRC on the open descriptor before announcing
// a saved copy. This reads the archive without extracting it to the filesystem.
func intactArchive(file io.ReaderAt, size int64) bool {
	z, err := zip.NewReader(file, size)
	if err != nil || len(z.File) > 3000 {
		return false
	}
	left := int64(maxExpanded)
	home := false
	for _, entry := range z.File {
		if entry.UncompressedSize64 > uint64(left) {
			return false
		}
		in, err := entry.Open()
		if err != nil {
			return false
		}
		n, err := io.Copy(io.Discard, io.LimitReader(in, left+1))
		closed := in.Close()
		if err != nil || closed != nil || n > left || n != int64(entry.UncompressedSize64) {
			return false
		}
		left -= n
		if entry.Name == "index.html" && n > 0 {
			home = true
		}
	}
	return home
}
