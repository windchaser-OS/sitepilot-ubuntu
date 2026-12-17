package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const edge = "/usr/lib/sitepilot/caddy"

type Manager struct {
	history   hostHistory
	ledger    *trafficLedger
	mu        sync.Mutex
	storageMu sync.Mutex
	exportMu  sync.Mutex
	measured  map[string]footprint
	dir       string
	load      func(string) error
	ports     []int
}

type Change struct {
	Action, ID, Domains  string
	Page                 string
	Port, Revision       int
	SPA, HTTP, AutoProxy bool
}
type Upload struct {
	Name string
	Data []byte
}

func reload(file string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	for _, args := range [][]string{{"validate"}, {"reload", "--address", socket}} {
		cmd := exec.CommandContext(ctx, edge, append(args, "--adapter", "caddyfile", "--config", file)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Printf("Caddy %s: %v %s", args[0], err, out)
			return problem("reloadFailed")
		}
	}
	return nil
}

func (m *Manager) config() string { return filepath.Join(m.dir, "Caddyfile") }
func (m *Manager) read() (State, error) {
	raw, err := os.ReadFile(m.config())
	if err != nil {
		return State{}, err
	}
	return decode(raw)
}
func (m *Manager) save(st State) error {
	data, err := st.render()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(m.dir, ".pending-")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = m.load(name); err != nil {
		// A timeout can also mean the response was lost after a successful reload.
		if restore := m.load(m.config()); restore != nil {
			log.Print("restore: ", restore)
		}
		return err
	}
	if err = os.Rename(name, m.config()); err != nil {
		if restore := m.load(m.config()); restore != nil {
			log.Print("restore: ", restore)
		}
		return err
	}
	return nil
}

func (m *Manager) change(c Change, u Upload) (updated State, issue error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, err := m.read()
	if err != nil {
		return State{}, err
	}
	if st.Revision != c.Revision {
		return State{}, problem("stale")
	}
	if c.Page != "" && (c.Action != "edit" || c.Port != 0 || !isPage(u.Name)) {
		return State{}, problem("invalidPage")
	}
	if c.Action == "reload" {
		if c.ID != "" || u.Name != "" || !m.matchesSaved(st) {
			return State{}, problem("configDrift")
		}
		err = m.load(m.config())
		m.record(operation{Action: "reload", OK: err == nil, Revision: st.Revision})
		return st, err
	}
	i := slices.IndexFunc(st.Sites, func(s Site) bool { return s.ID == c.ID })
	if c.Action == "create" {
		if c.ID != "" {
			return State{}, problem("unexpectedID")
		}
		st.Sites = append(st.Sites, Site{ID: newID(), Enabled: true})
		i = len(st.Sites) - 1
	} else if i < 0 {
		return State{}, problem("missingSite")
	}
	s := &st.Sites[i]
	event := operation{Action: c.Action, Revision: st.Revision}
	switch c.Action {
	case "create", "edit", "toggle", "rollback", "delete":
		if len(s.Domains) > 0 {
			event.Domain = s.Domains[0]
		}
		if c.Action == "toggle" {
			event.Action = "enable"
			if s.Enabled {
				event.Action = "disable"
			}
		}
		defer func() {
			event.OK = issue == nil
			if issue == nil {
				event.Revision = updated.Revision
				if c.Action != "delete" {
					event.Domain = updated.Sites[i].Domains[0]
				}
			}
			m.record(event)
		}()
	}
	s.Updated = time.Now().UTC().Format(time.RFC3339)
	root := filepath.Join(m.dir, "www", s.ID)
	var staged, old string
	switch c.Action {
	case "create", "edit":
		if c.Action == "edit" && (c.Port == 0) != (s.Port == 0) {
			return State{}, problem("typeConflict")
		}
		s.Domains = strings.Fields(strings.ToLower(strings.NewReplacer(",", " ", "，", " ").Replace(c.Domains)))
		s.HTTP = c.HTTP
		s.SPA = c.SPA
		s.Port = c.Port
		if s.Port != 0 {
			if !slices.Contains(m.ports, s.Port) {
				return State{}, problem("deniedPort")
			}
			if u.Name != "" {
				return State{}, problem("noProxyFile")
			}
			if c.AutoProxy && !appResponds(context.Background(), s.Port) {
				return State{}, errNoApp
			}
		} else if u.Name != "" {
			if s.Previous != "" {
				old = filepath.Join(root, s.Previous)
			}
			s.Previous = s.Current
			s.Current = newID()
			staged = filepath.Join(root, s.Current)
		} else if s.Current == "" {
			return State{}, problem("chooseFile")
		}
	case "toggle":
		s.Enabled = !s.Enabled
	case "rollback":
		if s.Previous == "" {
			return State{}, problem("noPrevious")
		}
		s.Current, s.Previous = s.Previous, s.Current
	case "delete":
		if c.Domains != s.Domains[0] {
			return State{}, problem("wrongConfirm")
		}
		st.Sites = slices.Delete(st.Sites, i, i+1)
	default:
		return State{}, problem("unknownAction")
	}
	st.Revision++
	if err = st.validate(); err != nil {
		return State{}, err
	}
	if c.Action == "create" {
		event.Domain = s.Domains[0]
	}
	if staged != "" {
		if c.Page != "" {
			err = m.replacePage(s.ID, s.Previous, staged, c.Page, u.Data)
		} else {
			err = publish(staged, u.Name, u.Data)
		}
		if err != nil {
			os.RemoveAll(staged)
			return State{}, err
		}
	}
	if err = m.save(st); err != nil {
		if staged != "" {
			os.RemoveAll(staged)
		}
		return State{}, err
	}
	if old != "" {
		if e := os.RemoveAll(old); e != nil {
			log.Print(e)
		}
	}
	log.Printf("%s %s revision=%d", c.Action, filepath.Base(root), st.Revision)
	return st, nil
}

func initialize(dir string) error {
	name := filepath.Join(dir, "Caddyfile")
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return migrateAccess(name)
	}
	if err != nil {
		return err
	}
	data, err := (State{Sites: []Site{}}).render()
	if err != nil {
		f.Close()
		return fmt.Errorf("init: %w", err)
	}
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
