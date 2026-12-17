package main

import (
	"bytes"
	"context"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Page weights describe a subset of local static dependencies, never a
// network measurement. Read only files in the validated release inventory.
// No URL is fetched, no browser is opened and no script is executed.
const maxDocument = 2 << 20
const maxReferences = 4096

type links struct {
	names   []string
	base    string
	partial bool
}

func (l *links) add(s string) {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "data:") {
		return
	}
	if len(l.names) >= maxReferences || len(s) > 4096 {
		l.partial = true
		return
	}
	l.names = append(l.names, s)
}

// Cover ordinary url(...) and @import "..." declarations. Ignore comments.
var cssLinks = regexp.MustCompile(`(?is)/\*.*?\*/|url\(\s*["']?([^'")]+)["']?\s*\)|@import\s+["']([^'"]+)["']`)

func (l *links) styles(s string) {
	for _, match := range cssLinks.FindAllStringSubmatch(s, maxReferences+1) {
		l.add(match[1] + match[2])
	}
}

func dependencies(data []byte, css bool) links {
	var l links
	if css {
		l.styles(string(data))
		return l
	}
	z := html.NewTokenizer(bytes.NewReader(data))
	z.SetMaxBuf(maxDocument + 1)
	style := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			if z.Err() != io.EOF {
				l.partial = true
			}
			return l
		case html.TextToken:
			if style {
				l.styles(string(z.Text()))
			}
		case html.EndTagToken:
			style = false
		case html.StartTagToken, html.SelfClosingTagToken:
			name, more := z.TagName()
			tag := string(name)
			style = tag == "style"
			var href, rel string
			for more {
				k, v, next := z.TagAttr()
				more = next
				switch string(k) {
				case "style":
					l.styles(string(v))
				case "src":
					switch tag {
					case "img", "script", "audio", "video", "source", "track", "embed":
						l.add(string(v))
					}
				case "poster":
					if tag == "video" {
						l.add(string(v))
					}
				case "href":
					href = string(v)
				case "rel":
					rel = string(v)
				}
			}
			switch tag {
			case "base":
				if l.base == "" {
					l.base = strings.TrimSpace(href)
				}
			case "link":
				for _, relation := range strings.Fields(strings.ToLower(rel)) {
					switch relation {
					case "stylesheet", "icon", "preload", "modulepreload":
						l.add(href)
					}
				}
			}
		}
	}
}

func localAssets(ctx context.Context, dir string, files map[string]int64, pages []pageSize) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	// Cap both parsing and graph traversal across a 3000-entry archive.
	// Raw sizes remain exact even when this optional pass is truncated.
	left, edges := int64(8<<20), 100000
	styles := map[string]links{}
	for i := range pages {
		if err := ctx.Err(); err != nil {
			return err
		}
		p := &pages[i]
		p.LocalBytes = p.Bytes
		seen := map[string]bool{p.Path: true}
		todo := []string{p.Path}
		for len(todo) > 0 {
			name := todo[0]
			todo = todo[1:]
			l, ok := styles[name]
			if !ok {
				n := files[name]
				if n > maxDocument || n > left || edges <= 0 {
					p.Partial = true
					continue
				}
				left -= n
				f, e := root.Open(filepath.FromSlash(name))
				if e != nil {
					p.Partial = true
					continue
				}
				b, e := io.ReadAll(io.LimitReader(f, n+1))
				f.Close()
				if e != nil || int64(len(b)) != n {
					p.Partial = true
					continue
				}
				l = dependencies(b, name != p.Path)
				if name != p.Path {
					styles[name] = l
				}
			}
			p.Partial = p.Partial || l.partial
			base := &url.URL{Path: "/" + name}
			if l.base != "" {
				u, e := base.Parse(l.base)
				if e != nil {
					p.Partial = true
					continue
				}
				if u.IsAbs() || u.Host != "" {
					continue
				}
				base = u
			}
			for _, ref := range l.names {
				if edges <= 0 {
					p.Partial = true
					break
				}
				edges--
				u, e := base.Parse(ref)
				if e != nil || u.IsAbs() || u.Host != "" {
					continue
				}
				key := strings.TrimPrefix(u.Path, "/")
				size, exists := files[key]
				if !exists || seen[key] {
					continue
				}
				seen[key] = true
				p.LocalBytes += size
				if strings.EqualFold(filepath.Ext(key), ".css") {
					todo = append(todo, key)
				}
			}
		}
	}
	return nil
}
