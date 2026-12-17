package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const base = "/var/lib/sitepilot"
const socket = "unix//run/sitepilot-edge/admin.sock"
const panelPort = 9180
const maxSites = 200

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
	if len(st.Sites) > maxSites {
		return problem("limitSites")
	}
	for _, s := range st.Sites {
		if !ident.MatchString(s.ID) || seen[s.ID] {
			return problem("badID")
		}
		seen[s.ID] = true
		if len(s.Domains) == 0 || len(s.Domains) > 20 {
			return problem("limitDomains")
		}
		for _, d := range s.Domains {
			if !domainOK(d) {
				return problem("badDomain", strconv.Quote(d))
			}
			if seen[d] {
				return problem("duplicate", d)
			}
			seen[d] = true
		}
		if s.Port == 0 {
			if !ident.MatchString(s.Current) || (s.Previous != "" && !ident.MatchString(s.Previous)) {
				return problem("badVersion")
			}
		} else if s.Port < 1024 || s.Port > 65535 || s.Port == panelPort || s.Port == 2019 || s.Current != "" || s.Previous != "" || s.SPA {
			return problem("badProxy")
		}
	}
	return nil
}

// Keep the state and routing rules in a single file for atomic replacement.
func (st State) render() ([]byte, error) {
	return st.renderConfig(true)
}

func (st State) renderConfig(withAccess bool) ([]byte, error) {
	if err := st.validate(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# sitepilot %s\n{\n admin %s\n", base64.RawStdEncoding.EncodeToString(data), socket)
	if withAccess {
		b.WriteString(accessGlobal)
	}
	b.WriteString("}\n")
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
		if withAccess {
			fmt.Fprintf(&b, accessSite, s.ID)
		}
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
		return st, problem("badConfig")
	}
	return st, st.validate()
}
