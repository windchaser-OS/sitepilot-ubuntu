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
		fmt.Println(helpText())
		return nil
	case "tunnel":
		fmt.Println(tunnelHelp())
		return nil
	}
	key, err := os.ReadFile("/etc/sitepilot/token")
	if err != nil {
		return errors.New(tr("sudoHint"))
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
				return errors.New(tr("fileRequired"))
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
	return c.send(method, query, content, &data, func(res *http.Response) error {
		return json.NewDecoder(res.Body).Decode(out)
	})
}

func (c *console) send(method, query, content string, data io.Reader, receive func(*http.Response) error) error {
	req, err := http.NewRequest(method, c.endpoint+query, data)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set(languageHeader, string(cliLocale))
	if content != "" {
		req.Header.Set("Content-Type", content)
	}
	client := http.Client{Timeout: 120 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return errors.New(tr("cliConnection"))
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("%s %d · %s", tr("failed"), res.StatusCode, strings.TrimSpace(string(b)))
	}
	return receive(res)
}
func (c *console) ask(prompt string) string {
	fmt.Fprint(c.out, prompt+"  ")
	if !c.in.Scan() {
		return ""
	}
	return strings.TrimSpace(c.in.Text())
}
func (c *console) menu() error {
	for {
		c.printMenu()
		choice := c.ask(tr("chooseNumber"))
		if choice == "" || choice == "0" {
			return c.in.Err()
		}
		n, e := strconv.Atoi(choice)
		if e != nil || n < 1 || n >= len(menuOptions) {
			fmt.Fprintln(c.out, tr("range"))
			continue
		}
		if n == 10 {
			doctor()
			continue
		}
		if n == 11 {
			current, err := os.ReadFile("/etc/sitepilot/token")
			if err != nil {
				fmt.Fprintln(c.out, tr("sudoHint"))
				continue
			}
			c.token = strings.TrimSpace(string(current))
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
			fmt.Fprintln(c.out, tunnelHelp())
			continue
		}
		if n == 14 {
			if err := c.chooseLanguage(); err != nil {
				fmt.Fprintln(c.out, err)
			}
			continue
		}
		args := []string{menuOptions[n].command}
		if n == 20 {
			if host := c.ask(tr("hostPrompt") + " (↵ " + tr("allSites") + ")"); host != "" {
				args = append(args, host)
			}
		}
		if strings.HasPrefix(menuOptions[n].params, "DOMAIN") {
			host := c.ask(tr("hostPrompt"))
			if host == "" {
				continue
			}
			args = append(args, host)
		}
		if n == 2 {
			path := c.ask(tr("filePrompt"))
			if path == "" {
				continue
			}
			args = append(args, path)
		}
		if err := c.command(args); err != nil {
			fmt.Fprintln(c.out, tr("failed"), err)
		}
	}
}
func (c *console) command(args []string) error {
	action := args[0]
	if action == "monitor" {
		period := "day"
		if len(args) == 2 {
			period = args[1]
		}
		if len(args) > 2 || (period != "hour" && period != "day" && period != "week") {
			return errors.New(helpText())
		}
		return c.monitor(period)
	}
	if action == "logs" && len(args) == 1 {
		return c.accessLogs("", -1)
	}
	if action == "capacity" {
		if len(args) != 1 {
			return errors.New(helpText())
		}
		return c.capacity()
	}
	if action == "apps" {
		var ports []int
		if err := c.call("?applications=1", nil, "", &ports); err != nil {
			return err
		}
		fmt.Fprintln(c.out, tr("foundPorts"), ports)
		return nil
	}
	var state overview
	if err := c.call("", nil, "", &state); err != nil {
		return err
	}
	if action == "list" {
		fmt.Fprintln(c.out, tr("listSummary", len(state.Sites), state.Revision))
		for _, s := range state.Sites {
			status, proto, kind := tr("enabled"), "https", tr("staticSite")
			if !s.Enabled {
				status = tr("disabled")
			}
			if s.HTTP {
				proto = "http"
			}
			if s.Port > 0 {
				kind = fmt.Sprintf("→ 127.0.0.1:%d", s.Port)
			}
			fmt.Fprintf(c.out, "%s  %s://%s  %s\n", status, proto, strings.Join(s.Domains, ", "+proto+"://"), kind)
		}
		return nil
	}
	if action == "reload" && len(args) == 1 {
		return c.reloadRoutes(state.Revision)
	}
	if !validSiteArgs(action, len(args)) {
		return errors.New(helpText())
	}
	raw := strings.ToLower(args[1])
	explicit := strings.Contains(raw, "://")
	if !explicit {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || !domainOK(u.Host) || (u.Path != "" && u.Path != "/") || strings.ContainsAny(raw, "?#") || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New(tr("rootOnly"))
	}
	name := u.Host
	if explicit && u.Scheme == "https" && strings.HasSuffix(name, ".test") {
		return errors.New(tr("testHTTP"))
	}
	if action == "verify" {
		var v Check
		page := ""
		if len(args) == 3 {
			page = args[2]
		}
		if err = c.call("?verify="+url.QueryEscape(name)+"&page="+url.QueryEscape(page), nil, "", &v); err != nil {
			return err
		}
		fmt.Fprintln(c.out, strings.Map(func(r rune) rune {
			if !strconv.IsPrint(r) {
				return '�'
			}
			return r
		}, v.Message))
		fmt.Fprintln(c.out, v.DNS)
		for _, site := range state.Sites {
			if !slices.Contains(site.Domains, name) {
				continue
			}
			if page != "" {
				path := "/" + page
				if strings.HasSuffix(path, "/index.html") {
					path = strings.TrimSuffix(path, "index.html")
				}
				path = (&url.URL{Path: path}).EscapedPath()
				if site.HTTP {
					fmt.Fprintf(c.out, "curl -H 'Host: %s' 'http://127.0.0.1%s'\n", name, path)
				} else {
					fmt.Fprintf(c.out, "curl -i 'https://%s%s'\n", name, path)
				}
			} else if site.HTTP {
				fmt.Fprintf(c.out, "curl -H \"Host: %s\" http://127.0.0.1/\n", name)
			} else {
				fmt.Fprintln(c.out, "curl -i https://"+name+"/")
			}
			break
		}
		if !v.Match {
			return errors.New(tr("checkFailed"))
		}
		return nil
	}
	i := slices.IndexFunc(state.Sites, func(s Site) bool { return slices.Contains(s.Domains, name) })
	if action == "logs" {
		if i < 0 {
			return errors.New(tr("missingSite"))
		}
		return c.accessLogs(state.Sites[i].ID, state.Revision)
	}
	change := Change{Domains: name, Revision: state.Revision, HTTP: u.Scheme == "http" || (!explicit && strings.HasSuffix(name, ".test"))}
	var s Site
	if i >= 0 {
		s = state.Sites[i]
		change.ID = s.ID
		change.SPA = s.SPA
		change.Domains = strings.Join(s.Domains, " ")
		if explicit && change.HTTP != s.HTTP {
			return errors.New(tr("mismatchScheme"))
		}
		change.HTTP = s.HTTP
	} else if action != "publish" && action != "proxy" {
		return errors.New(tr("missingSite"))
	}
	file := ""
	switch action {
	case "backup":
		return c.backup(s, args[2:])
	case "page":
		change.Action = "edit"
		change.Page, file, err = c.selectPage(s, args[2:])
		if err != nil {
			return err
		}
		fmt.Fprintln(c.out, tr("confirmPage", strconv.Quote(filepath.Base(file)), strconv.Quote(change.Page), change.Domains))
	case "publish", "proxy":
		change.Action = "create"
		if i >= 0 {
			if (s.Port != 0) != (action == "proxy") {
				return errors.New(tr("typeConflict"))
			}
			change.Action = "edit"
		}
		if action == "publish" {
			file = args[2]
			if file == "" {
				return errors.New(tr("chooseFile"))
			}
			if i >= 0 {
				fmt.Fprintln(c.out, tr("confirmReplace", strconv.Quote(filepath.Base(file)), change.Domains))
			}
		} else {
			var ports []int
			if err = c.call("?applications=1", nil, "", &ports); err != nil {
				return err
			}
			if len(ports) == 0 {
				return fmt.Errorf("%s %v", tr("noAppHint"), state.Ports)
			}
			selected := strconv.Itoa(ports[0])
			if len(args) == 3 {
				selected = args[2]
			} else if len(ports) > 1 {
				selected = c.ask(tr("pickPort", ports))
			}
			change.Port, err = strconv.Atoi(selected)
			if err != nil || !slices.Contains(ports, change.Port) {
				return errors.New(tr("noPort"))
			}
			change.AutoProxy = true
			fmt.Fprintln(c.out, tr("confirmExpose", change.Domains, fmt.Sprintf("http://127.0.0.1:%d", change.Port)))
		}
	case "enable", "disable":
		if s.Enabled == (action == "enable") {
			fmt.Fprintln(c.out, tr("unchanged"))
			return nil
		}
		change.Action = "toggle"
	case "rollback":
		change.Action = "rollback"
	case "remove":
		change.Action = "delete"
		change.Domains = s.Domains[0]
		if c.ask(tr("unlink", strings.Join(s.Domains, ", "))) != s.Domains[0] {
			return errors.New(tr("cancelled"))
		}
	default:
		return errors.New(helpText())
	}
	if action != "remove" && (i >= 0 || action == "proxy") {
		if strings.ToLower(c.ask(change.Domains+" · "+action+" · "+tr("ok")+"? [y/N]")) != "y" {
			return errors.New(tr("cancelled"))
		}
	}
	var result overview
	if err = c.call("", &change, file, &result); err != nil {
		return err
	}
	fmt.Fprintln(c.out, tr("applied", name, result.Revision))
	if action == "page" && s.Enabled {
		// A failed local check does not roll back an accepted publication.
		if issue := c.command([]string{"verify", name, change.Page}); issue != nil {
			fmt.Fprintln(c.out, issue)
		}
		return nil
	}
	if action == "publish" || action == "proxy" || action == "enable" {
		fmt.Fprintln(c.out, tr("verify")+"  sudo sitepilot verify "+name)
	}
	return nil
}

func byteSize(n int64) string {
	for _, u := range []struct {
		bytes int64
		unit  string
	}{{1 << 40, "TiB"}, {1 << 30, "GiB"}, {1 << 20, "MiB"}, {1024, "KiB"}} {
		if n >= u.bytes {
			return fmt.Sprintf("%.2f %s", float64(n)/float64(u.bytes), u.unit)
		}
	}
	return fmt.Sprintf("%d B", n)
}

func (c *console) capacity() error {
	var r capacityReport
	if err := c.call("?capacity=1", nil, "", &r); err != nil {
		return err
	}
	var current overview
	if err := c.call("", nil, "", &current); err != nil {
		return err
	}
	if current.Revision != r.Revision {
		return errors.New(tr("stale"))
	}
	h := r.Host
	fmt.Fprintf(c.out, "%s · %d/%d · %g vCPU\n", tr("roomMenu"), r.Used, r.Limit, h.CPUs)
	if h.Disk > 0 {
		fmt.Fprintln(c.out, tr("diskFree"), byteSize(h.Free), "/", byteSize(h.Disk))
	}
	if h.Memory > 0 {
		fmt.Fprintln(c.out, tr("ramFree"), byteSize(h.Available), "/", byteSize(h.Memory))
	}
	if r.Remaining == nil {
		fmt.Fprintln(c.out, tr("roomUnknown"))
	} else {
		basis := "roomAverage"
		if r.Static == 0 {
			basis = "roomExample"
		}
		fmt.Fprintln(c.out, tr(basis, byteSize(r.Sample.Bytes)))
		key := map[string]string{"cpu": "cpuLimit", "memory": "ramLimit", "disk": "diskLimit", "limit": "slotLimit", "inodes": "inodeLimit"}[r.Reason]
		fmt.Fprintln(c.out, tr("canAdd"), *r.Remaining, "·", tr("boundBy", tr(key)))
	}
	for _, s := range current.Sites {
		if v, ok := r.Sizes[s.ID]; ok && v.Current.Bytes > 0 {
			fmt.Fprintln(c.out, s.Domains[0], "·", byteSize(v.Current.Bytes), "·", tr("pageCount", v.Current.Pages))
		}
	}
	fmt.Fprintln(c.out, tr("roomScope"))
	return nil
}
