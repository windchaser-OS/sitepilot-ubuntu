package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// Only check explicitly configured loopback HTTP services. No network proxy,
// redirect following, credentials or response bodies.
func appResponds(ctx context.Context, port int) bool {
	if port < 1024 || port > 65535 || port == panelPort || port == 2019 {
		return false
	}
	client := &http.Client{
		Timeout:       1500 * time.Millisecond,
		Transport:     &http.Transport{DisableKeepAlives: true, MaxResponseHeaderBytes: 32768},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "http://127.0.0.1:"+strconv.Itoa(port)+"/", nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	// An API may have no handler for HEAD or for the root path.
	return true
}

func (m *Manager) applications(ctx context.Context) []int {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	found := []int{}
	for _, port := range m.ports {
		if ctx.Err() != nil {
			break
		}
		if appResponds(ctx, port) {
			found = append(found, port)
		}
	}
	return found
}

var errNoApp = errors.New("此端口没有响应 HTTP 请求，未修改配置。请启动应用，再点击重新识别。")
