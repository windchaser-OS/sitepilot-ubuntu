package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const base = "/var/lib/sitepilot"
const socket = "unix//run/sitepilot-edge/admin.sock"
const panelPort = 9180

type Site struct {
	ID       string
	Domains  []string
	Port     int
	HTTP     bool
	SPA      bool
	Enabled  bool
	Current  string
	Previous string
	Updated  string
}

type State struct {
	Revision int
	Sites    []Site
}

var label = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
var suffix = regexp.MustCompile("[a-z]")
var ident = regexp.MustCompile("^[0-9a-f]{24}$")

func domainOK(d string) bool {
	parts := strings.Split(d, ".")
	if len(d) > 253 || len(parts) < 2 || !suffix.MatchString(parts[len(parts)-1]) || strings.HasSuffix(d, ".localhost") {
		return false
	}
	for _, p := range parts {
		if !label.MatchString(p) {
			return false
		}
	}
	return true
}

func (st State) validate() error {
	seen := map[string]bool{}
	if len(st.Sites) > 200 {
		return errors.New("最多管理 200 个站点")
	}
	for _, s := range st.Sites {
		if !ident.MatchString(s.ID) || seen[s.ID] {
			return errors.New("站点标识无效")
		}
		seen[s.ID] = true
		if len(s.Domains) == 0 || len(s.Domains) > 20 {
			return errors.New("每个网站需要 1 到 20 个域名")
		}
		for _, d := range s.Domains {
			if !domainOK(d) {
				return fmt.Errorf("域名格式错误 %q，请填写完整域名，不含协议和路径", d)
			}
			if seen[d] {
				return fmt.Errorf("%s 已绑定，请勿重复添加", d)
			}
			seen[d] = true
		}
		if s.Port == 0 {
			if !ident.MatchString(s.Current) || (s.Previous != "" && !ident.MatchString(s.Previous)) {
				return errors.New("静态版本无效")
			}
		} else if s.Port < 1024 || s.Port > 65535 || s.Port == panelPort || s.Port == 2019 || s.Current != "" || s.Previous != "" || s.SPA {
			return errors.New("代理端口或站点类型无效")
		}
	}
	return nil
}

// Keep the state and routing rules in a single file for atomic replacement.
func (st State) render() ([]byte, error) {
	if err := st.validate(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# sitepilot %s\n{\n admin %s\n}\n", base64.RawStdEncoding.EncodeToString(data), socket)
	for _, s := range st.Sites {
		if !s.Enabled {
			continue
		}
		for i, d := range s.Domains {
			if i > 0 {
				b.WriteString(", ")
			}
			if s.HTTP {
				b.WriteString("http://")
			}
			b.WriteString(d)
		}
		b.WriteString(" {\n encode zstd gzip\n")
		if s.Port != 0 {
			fmt.Fprintf(&b, " reverse_proxy 127.0.0.1:%d\n", s.Port)
		} else {
			fmt.Fprintf(&b, " root * %s/www/%s/%s\n", base, s.ID, s.Current)
			if s.SPA {
				b.WriteString(" try_files {path} /index.html\n")
			}
			b.WriteString(" file_server\n")
		}
		b.WriteString("}\n")
	}
	return []byte(b.String()), nil
}

func decode(data []byte) (State, error) {
	var st State
	line, _, _ := strings.Cut(string(data), "\n")
	value, ok := strings.CutPrefix(line, "# sitepilot ")
	raw, err := base64.RawStdEncoding.DecodeString(value)
	if !ok || err != nil || json.Unmarshal(raw, &st) != nil {
		return st, errors.New("配置文件损坏，请从备份恢复")
	}
	return st, st.validate()
}
