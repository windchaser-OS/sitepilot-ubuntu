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
			fmt.Println("["+tr("pass")+"]", name)
			return
		}
		ok = false
		fmt.Println("["+tr("inspect")+"]", name, " · ", guide)
	}
	check(tr("systemd"), exec.Command("systemctl", "show", "--property=Version", "--value").Run() == nil, tr("needSystemd"))
	for _, s := range []string{"sitepilot-edge", "sitepilot"} {
		check(s+" · "+tr("serviceUp"), exec.Command("systemctl", "is-active", "--quiet", s).Run() == nil, "sudo journalctl -u "+s+" -n 30 --no-pager")
	}
	check(tr("authCheck"), panelReady(5*time.Second), "sudo ss -lntp | grep :9180")
	if ok {
		fmt.Println(tr("allPassed"), " · sudo sitepilot menu · sitepilot tunnel")
	}
	fmt.Println(tr("doctorScope"))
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
