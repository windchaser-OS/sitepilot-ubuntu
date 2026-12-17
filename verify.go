package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"net"
	"net/http"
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
func localHomepage(ctx context.Context, domain string, plain bool, path string) Check {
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
	req, err := http.NewRequestWithContext(ctx, method, scheme+"://"+domain+"/", nil)
	if err != nil {
		return Check{Message: "网址无效"}
	}
	res, err := client.Do(req)
	if err != nil {
		if !plain {
			return Check{Message: "HTTPS 尚未通过验证。证书可能仍在签发，请检查 DNS 和 80、443 端口后重试。"}
		}
		return Check{Message: "本机 HTTP 暂不可达，请检查网站入口和 80 端口。"}
	}
	defer res.Body.Close()
	if path == "" {
		if res.StatusCode >= 400 {
			return Check{Message: "代理入口 HEAD / 返回 " + res.Status + "。请检查后端端口，或访问应用实际提供的路径。"}
		}
		return Check{Match: true, Message: "本机代理入口已响应，HEAD / 返回 " + res.Status + "。请再核对应用内容。"}
	}
	if res.StatusCode != 200 {
		return Check{Message: "首页返回 " + res.Status + "，请检查网站配置。"}
	}
	return compareIndex(path, res.Body)
}

func compareIndex(path string, body io.Reader) Check {
	file, err := os.Open(path)
	if err != nil {
		return Check{Message: "无法读取已发布的 index.html，请检查网站文件。"}
	}
	defer file.Close()
	expected, actual := sha256.New(), sha256.New()
	size, err := io.Copy(expected, file)
	if err == nil && size > 0 {
		n, err := io.Copy(actual, io.LimitReader(body, size+1))
		if err == nil && n == size && bytes.Equal(actual.Sum(nil), expected.Sum(nil)) {
			return Check{Match: true, Message: "本机验证通过，网站返回的首页与上传版本一致。"}
		}
	}
	return Check{Message: "返回的首页与上传版本不符，请刷新站点列表后重试。"}
}

func (m *Manager) verify(ctx context.Context, st State, name string) (Check, bool) {
	for _, s := range st.Sites {
		if !s.Enabled || !slices.Contains(s.Domains, name) {
			continue
		}
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		path := ""
		if s.Port == 0 {
			path = filepath.Join(m.dir, "www", s.ID, s.Current, "index.html")
		}
		result := localHomepage(ctx, name, s.HTTP, path)
		if strings.HasSuffix(name, ".test") {
			result.DNS = "测试域名无需公网解析。可在 Ubuntu 上运行下方命令。"
		} else {
			dnsCtx, stop := context.WithTimeout(ctx, 2*time.Second)
			defer stop()
			ips, err := net.DefaultResolver.LookupHost(dnsCtx, name)
			if err != nil || len(ips) == 0 {
				result.DNS = "本机暂未查到解析结果。请在域名服务商处把 A 记录指向服务器公网 IPv4。"
			} else {
				result.DNS = "本机解析到 " + strings.Join(ips, "、") + "。请核对目标地址，公网可达性需从外网确认。"
			}
		}
		return result, true
	}
	return Check{}, false
}
