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
	mu    sync.Mutex
	dir   string
	load  func(string) error
	ports []int
}

type Change struct {
	Action, ID, Domains  string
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
			return errors.New("网站入口未能加载配置，请检查 80/443 端口和 sitepilot-edge 日志")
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

func (m *Manager) change(c Change, u Upload) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, err := m.read()
	if err != nil {
		return State{}, err
	}
	if st.Revision != c.Revision {
		return State{}, errors.New("数据已更新，请刷新后重试")
	}
	i := slices.IndexFunc(st.Sites, func(s Site) bool { return s.ID == c.ID })
	if c.Action == "create" {
		if c.ID != "" {
			return State{}, errors.New("新站点不应包含 ID")
		}
		st.Sites = append(st.Sites, Site{ID: newID(), Enabled: true})
		i = len(st.Sites) - 1
	} else if i < 0 {
		return State{}, errors.New("站点不存在")
	}
	s := &st.Sites[i]
	s.Updated = time.Now().UTC().Format(time.RFC3339)
	root := filepath.Join(m.dir, "www", s.ID)
	var staged, old string
	switch c.Action {
	case "create", "edit":
		if c.Action == "edit" && (c.Port == 0) != (s.Port == 0) {
			return State{}, errors.New("请另建站点以切换类型")
		}
		s.Domains = strings.Fields(strings.ToLower(strings.NewReplacer(",", " ", "，", " ").Replace(c.Domains)))
		s.HTTP = c.HTTP
		s.SPA = c.SPA
		s.Port = c.Port
		if s.Port != 0 {
			if !slices.Contains(m.ports, s.Port) {
				return State{}, errors.New("该端口未在 /etc/sitepilot/ports 中授权")
			}
			if u.Name != "" {
				return State{}, errors.New("反向代理不能上传文件")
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
			return State{}, errors.New("请先选择网页文件")
		}
	case "toggle":
		s.Enabled = !s.Enabled
	case "rollback":
		if s.Previous == "" {
			return State{}, errors.New("暂无可回退版本")
		}
		s.Current, s.Previous = s.Previous, s.Current
	case "delete":
		if c.Domains != s.Domains[0] {
			return State{}, errors.New("请输入正确的主域名确认移除")
		}
		st.Sites = slices.Delete(st.Sites, i, i+1)
	default:
		return State{}, errors.New("未知操作")
	}
	st.Revision++
	if err = st.validate(); err != nil {
		return State{}, err
	}
	if staged != "" {
		if err = publish(staged, u.Name, u.Data); err != nil {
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
		return nil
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
