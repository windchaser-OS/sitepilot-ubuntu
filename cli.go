package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const usage = `SitePilot · Ubuntu 站点管理
  sudo sitepilot menu                       数字菜单（无参数也可进入）
  sudo sitepilot list                       列出所有站点
  sudo sitepilot publish 域名 文件路径       新建或更新 HTML / ZIP
  sudo sitepilot apps                       识别本机应用
  sudo sitepilot proxy 域名 [端口]          自动配置代理，确认后才公开
  sudo sitepilot verify 域名                检查访问和 DNS
  sudo sitepilot enable|disable 域名        启用或停用
  sudo sitepilot rollback 域名              交换前后两个文件版本
  sudo sitepilot remove 域名                移除域名绑定并保留文件
  sudo sitepilot token                      查看网页登录令牌
  sudo sitepilot reset-token                确认后生成新令牌，旧令牌失效
  sitepilot tunnel                          显示本机 SSH 转发步骤
  sitepilot doctor                          服务自检
新站默认 HTTPS，.test 默认 HTTP。可填写带 http:// 或 https:// 的根网址。`

type console struct {
	endpoint, token string
	in              *bufio.Scanner
	out             io.Writer
}
type overview struct {
	State
	Ports []int
	Edge  bool
}

func runCLI(args []string) error {
	if len(args) == 0 {
		args = []string{"menu"}
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Println(usage)
		return nil
	case "tunnel":
		fmt.Println(tunnelHelp)
		return nil
	}
	key, err := os.ReadFile("/etc/sitepilot/token")
	if err != nil {
		return errors.New("请在安装 SitePilot 的 Ubuntu 上使用 sudo sitepilot menu，帮助用 sitepilot --help")
	}
	c := console{"http://" + addr + "/api", strings.TrimSpace(string(key)), bufio.NewScanner(os.Stdin), os.Stdout}
	if args[0] == "reset-token" {
		return c.reset()
	}
	if args[0] == "menu" {
		if _, err := os.Stat("/etc/sitepilot/.first"); err == nil && interactive() {
			c.showKey()
			if err := os.Remove("/etc/sitepilot/.first"); err != nil {
				return err
			}
		}
		return c.menu()
	}
	return c.command(args)
}

// Use the same local API as the browser. The service owns all writes.
func (c *console) call(query string, change *Change, file string, out any) error {
	method := "GET"
	var data bytes.Buffer
	var content string
	if change != nil {
		method = "POST"
		form := multipart.NewWriter(&data)
		raw, err := json.Marshal(change)
		if err != nil {
			return err
		}
		if err = form.WriteField("change", string(raw)); err != nil {
			return err
		}
		if file != "" {
			f, err := os.Open(file)
			if err != nil {
				return err
			}
			defer f.Close()
			st, err := f.Stat()
			if err != nil {
				return err
			}
			if !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > maxUpload {
				return errors.New("请选择非空的普通 HTML 或 ZIP 文件，最大 32 MiB")
			}
			part, err := form.CreateFormFile("file", filepath.Base(file))
			if err != nil {
				return err
			}
			if _, err = io.Copy(part, io.LimitReader(f, maxUpload+1)); err != nil {
				return err
			}
		}
		if err = form.Close(); err != nil {
			return err
		}
		content = form.FormDataContentType()
	}
	req, err := http.NewRequest(method, c.endpoint+query, &data)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if content != "" {
		req.Header.Set("Content-Type", content)
	}
	client := http.Client{Timeout: 120 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("面板服务无法连接，请运行 sitepilot doctor。若正在发布，请先检查站点列表再重试")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("请求失败 %d · %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	return json.NewDecoder(res.Body).Decode(out)
}
func (c *console) ask(prompt string) string {
	fmt.Fprint(c.out, prompt+"  ")
	if !c.in.Scan() {
		return ""
	}
	return strings.TrimSpace(c.in.Text())
}
func (c *console) menu() error {
	actions := []string{"", "list", "publish", "proxy", "apps", "verify", "enable", "disable", "rollback", "remove", "doctor", "token", "reset-token", "tunnel"}
	for {
		fmt.Fprintln(c.out, `
  SitePilot   │   站点管理
  1  站点列表      2  上传网页      3  反向代理
  4  识别应用      5  验证访问      6  启用网站
  7  停用网站      8  回退版本      9  移除网站
 10  服务自检     11  查看令牌     12  重置令牌
 13  SSH 隧道      0  退出`)
		choice := c.ask("输入数字并回车")
		if choice == "" || choice == "0" {
			return c.in.Err()
		}
		n, e := strconv.Atoi(choice)
		if e != nil || n < 1 || n >= len(actions) {
			fmt.Fprintln(c.out, "请输入 0 到 13 的数字")
			continue
		}
		if n == 10 {
			doctor()
			continue
		}
		if n == 11 {
			c.showKey()
			continue
		}
		if n == 12 {
			if err := c.reset(); err != nil {
				fmt.Fprintln(c.out, err)
			}
			continue
		}
		if n == 13 {
			fmt.Fprintln(c.out, tunnelHelp)
			continue
		}
		args := []string{actions[n]}
		if n != 1 && n != 4 {
			host := c.ask("请输入域名或根网址（留空返回）")
			if host == "" {
				continue
			}
			args = append(args, host)
		}
		if n == 2 {
			path := c.ask("Ubuntu 上 HTML 或 ZIP 的路径（留空返回）")
			if path == "" {
				continue
			}
			args = append(args, path)
		}
		if err := c.command(args); err != nil {
			fmt.Fprintln(c.out, "未完成 ·", err)
		}
	}
}
func (c *console) command(args []string) error {
	action := args[0]
	if action == "apps" {
		var ports []int
		if err := c.call("?applications=1", nil, "", &ports); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "本机响应 HTTP 请求的允许端口", ports)
		return nil
	}
	var state overview
	if err := c.call("", nil, "", &state); err != nil {
		return err
	}
	if action == "list" {
		fmt.Fprintf(c.out, "共 %d 个网站 · 配置版本 %d\n", len(state.Sites), state.Revision)
		for _, s := range state.Sites {
			status, proto, kind := "已启用", "https", "静态网站"
			if !s.Enabled {
				status = "已停用"
			}
			if s.HTTP {
				proto = "http"
			}
			if s.Port > 0 {
				kind = fmt.Sprintf("→ 127.0.0.1:%d", s.Port)
			}
			fmt.Fprintf(c.out, "%s  %s://%s  %s\n", status, proto, strings.Join(s.Domains, ", "), kind)
		}
		return nil
	}
	if len(args) < 2 || len(args) > 3 || (action == "publish" && len(args) != 3) || (action != "publish" && action != "proxy" && len(args) != 2) {
		return errors.New(usage)
	}
	raw := strings.ToLower(args[1])
	explicit := strings.Contains(raw, "://")
	if !explicit {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || !domainOK(u.Host) || (u.Path != "" && u.Path != "/") || strings.ContainsAny(raw, "?#") || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("请输入单个完整域名或根网址，不含端口、路径、参数")
	}
	name := u.Host
	if action == "verify" {
		var v Check
		if err = c.call("?verify="+url.QueryEscape(name), nil, "", &v); err != nil {
			return err
		}
		fmt.Fprintln(c.out, v.Message)
		fmt.Fprintln(c.out, v.DNS)
		if !v.Match {
			return errors.New("尚未通过验证")
		}
		return nil
	}
	i := slices.IndexFunc(state.Sites, func(s Site) bool { return slices.Contains(s.Domains, name) })
	change := Change{Domains: name, Revision: state.Revision, HTTP: u.Scheme == "http" || (!explicit && strings.HasSuffix(name, ".test"))}
	var s Site
	if i >= 0 {
		s = state.Sites[i]
		change.ID = s.ID
		change.SPA = s.SPA
		change.Domains = strings.Join(s.Domains, " ")
		if explicit && change.HTTP != s.HTTP {
			return errors.New("协议不一致，请填写裸域名或在面板编辑协议")
		}
		change.HTTP = s.HTTP
	} else if action != "publish" && action != "proxy" {
		return errors.New("没有这个网站")
	}
	file := ""
	switch action {
	case "publish", "proxy":
		change.Action = "create"
		if i >= 0 {
			if (s.Port != 0) != (action == "proxy") {
				return errors.New("不能直接覆盖其他类型的网站")
			}
			change.Action = "edit"
		}
		if action == "publish" {
			file = args[2]
			if file == "" {
				return errors.New("缺少文件")
			}
		} else {
			var ports []int
			if err = c.call("?applications=1", nil, "", &ports); err != nil {
				return err
			}
			if len(ports) == 0 {
				return fmt.Errorf("未检测到 HTTP 服务，请先启动应用。允许的端口 %v", state.Ports)
			}
			selected := strconv.Itoa(ports[0])
			if len(args) == 3 {
				selected = args[2]
			} else if len(ports) > 1 {
				selected = c.ask(fmt.Sprintf("可用端口 %v，请填写需要公开的端口", ports))
			}
			change.Port, err = strconv.Atoi(selected)
			if err != nil || !slices.Contains(ports, change.Port) {
				return errors.New("目标端口不可用")
			}
			change.AutoProxy = true
			fmt.Fprintf(c.out, "将公开本机 HTTP 应用 127.0.0.1:%d，请核对服务。\n", change.Port)
		}
	case "enable", "disable":
		if s.Enabled == (action == "enable") {
			fmt.Fprintln(c.out, "网站已经处于目标状态")
			return nil
		}
		change.Action = "toggle"
	case "rollback":
		change.Action = "rollback"
	case "remove":
		change.Action = "delete"
		change.Domains = s.Domains[0]
		if c.ask("移除全部绑定 "+strings.Join(s.Domains, "、")+"，保留磁盘文件。请输入主域名确认") != s.Domains[0] {
			return errors.New("已取消")
		}
	default:
		return errors.New(usage)
	}
	if action != "remove" && (i >= 0 || action == "proxy") {
		if strings.ToLower(c.ask("涉及 "+change.Domains+"，确认执行 "+action+"？[y/N]")) != "y" {
			return errors.New("已取消")
		}
	}
	var result overview
	if err = c.call("", &change, file, &result); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "已生效 · %s · 版本 %d\n", name, result.Revision)
	if action == "publish" || action == "proxy" || action == "enable" {
		fmt.Fprintln(c.out, "验证命令  sudo sitepilot verify "+name)
	}
	return nil
}
