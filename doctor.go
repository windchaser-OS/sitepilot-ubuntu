package main

import (
	"fmt"
	"net/http"
	"os/exec"
	"time"
)

func doctor() bool {
	ok := true
	check := func(name string, pass bool, guide string) {
		if pass {
			fmt.Println("[通过]", name)
			return
		}
		ok = false
		fmt.Println("[检查]", name, "。", guide)
	}
	check("systemd 正在管理服务", exec.Command("systemctl", "show", "--property=Version", "--value").Run() == nil, "请使用启用了 systemd 的 Ubuntu Server。")
	for _, s := range []string{"sitepilot-edge", "sitepilot"} {
		check(s+" 服务运行中", exec.Command("systemctl", "is-active", "--quiet", s).Run() == nil, "查看日志 sudo journalctl -u "+s+" -n 30 --no-pager")
	}
	check("本机面板可达且要求登录", panelReady(5*time.Second), "检查端口 sudo ss -lntp | grep :9180")
	if ok {
		fmt.Println("4 项通过。运行 sudo sitepilot menu 管理网站，或用 sitepilot tunnel 查看远程访问步骤。")
	}
	fmt.Println("自检范围为本机服务。网站解析、证书和后端请点击站点旁的「验证」。")
	return ok
}

func panelReady(timeout time.Duration) bool {
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	// systemd may already report the process active before ListenAndServe binds.
	deadline := time.Now().Add(timeout)
	for {
		res, err := client.Get("http://" + addr + "/api")
		if err == nil {
			res.Body.Close()
			return res.StatusCode == http.StatusUnauthorized
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(250 * time.Millisecond)
	}
}
