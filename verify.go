package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Check struct {
	Match   bool
	Message string
	DNS     string
}

// Requests never connect to a user-provided address. The domain is used
// for the Host header and TLS validation; only local ports 80/443 are tried.
func localHomepage(ctx context.Context, domain string, plain bool, path, page string, lang locale) Check {
	scheme, target := "https", "127.0.0.1:443"
	if plain {
		scheme, target = "http", "127.0.0.1:80"
	}
	transport := &http.Transport{
		DisableKeepAlives: true, DisableCompression: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "tcp", target)
		},
	}
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	method := http.MethodGet
	if path == "" {
		method = http.MethodHead
	}
	location := &url.URL{Scheme: scheme, Host: domain, Path: "/" + page}
	if strings.HasSuffix(location.Path, "/index.html") {
		location.Path = strings.TrimSuffix(location.Path, "index.html")
	}
	req, err := http.NewRequestWithContext(ctx, method, location.String(), nil)
	if err != nil {
		return Check{Message: lang.text("badURL")}
	}
	req.Header.Set("X-SitePilot-Probe", "verify")
	res, err := client.Do(req)
	if err != nil {
		if !plain {
			return Check{Message: lang.text("tlsPending")}
		}
		return Check{Message: lang.text("localDown")}
	}
	defer res.Body.Close()
	if path == "" {
		if res.StatusCode >= 400 {
			return Check{Message: lang.text("proxyBad", res.Status)}
		}
		return Check{Match: true, Message: lang.text("proxyGood", res.Status)}
	}
	if res.StatusCode != 200 {
		return Check{Message: lang.text("homeBad", res.Status)}
	}
	result := compareIndex(path, res.Body, lang)
	if page != "" && page != "index.html" && result.Match {
		result.Message = lang.text("pageVerified", page)
	}
	return result
}

func compareIndex(path string, body io.Reader, lang locale) Check {
	file, err := os.Open(path)
	if err != nil {
		return Check{Message: lang.text("readIndex")}
	}
	defer file.Close()
	expected, actual := sha256.New(), sha256.New()
	size, err := io.Copy(expected, file)
	if err == nil && size > 0 {
		n, err := io.Copy(actual, io.LimitReader(body, size+1))
		if err == nil && n == size && bytes.Equal(actual.Sum(nil), expected.Sum(nil)) {
			return Check{Match: true, Message: lang.text("homeGood")}
		}
	}
	return Check{Message: lang.text("homeDifferent")}
}

func (m *Manager) verify(ctx context.Context, st State, name, page string, lang locale) (Check, bool) {
	for _, s := range st.Sites {
		if !s.Enabled || !slices.Contains(s.Domains, name) {
			continue
		}
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		path := ""
		if page != "" {
			if s.Port != 0 {
				return Check{}, false
			}
			dir, err := m.versionDir(s.ID, s.Current)
			if err != nil {
				return Check{}, false
			}
			files := make(map[string]int64)
			if _, err = measure(ctx, dir, 4096, files); err != nil || !validTarget(page, files) {
				return Check{}, false
			}
			path = filepath.Join(dir, filepath.FromSlash(page))
		} else if s.Port == 0 {
			path = filepath.Join(m.dir, "www", s.ID, s.Current, "index.html")
		}
		result := localHomepage(ctx, name, s.HTTP, path, page, lang)
		if strings.HasSuffix(name, ".test") {
			result.DNS = lang.text("dnsTest")
		} else {
			dnsCtx, stop := context.WithTimeout(ctx, 2*time.Second)
			defer stop()
			ips, err := net.DefaultResolver.LookupHost(dnsCtx, name)
			if err != nil || len(ips) == 0 {
				result.DNS = lang.text("dnsMissing")
			} else {
				result.DNS = lang.text("dnsFound", strings.Join(ips, ", "))
			}
		}
		return result, true
	}
	return Check{}, false
}
