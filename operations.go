package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

type operation struct {
	Action, Domain, At string
	Revision           int
	OK                 bool
}
type maintenance struct {
	Revision       int
	Edge, ConfigOK bool
	Events         []operation
	HistoryOK      bool
}

func (m *Manager) matchesSaved(st State) bool {
	expected, err := st.render()
	if err != nil {
		return false
	}
	actual, err := os.ReadFile(m.config())
	return err == nil && bytes.Equal(expected, actual)
}

func (m *Manager) events() ([]operation, bool) {
	history := []operation{}
	b, e := os.ReadFile(filepath.Join(m.dir, "operations.json"))
	if os.IsNotExist(e) {
		return history, true
	}
	if e != nil || json.Unmarshal(b, &history) != nil {
		return []operation{}, false
	}
	return history, true
}

// Called only inside the change lock. A write error cannot turn a successful
// route change into a failure. Never store tokens, uploads or raw errors.
func (m *Manager) record(event operation) {
	history, ok := m.events()
	if !ok {
		log.Print("cannot read operation history")
		return
	}
	event.At = time.Now().UTC().Format(time.RFC3339)
	history = append([]operation{event}, history[:min(49, len(history))]...)
	b, err := json.Marshal(history)
	if err == nil {
		err = writePrivate(filepath.Join(m.dir, "operations.json"), b)
	}
	if err != nil {
		log.Print("operation history: ", err)
	}
}

func (m *Manager) operations(st State) maintenance {
	history, ok := m.events()
	return maintenance{Revision: st.Revision, Edge: edgeReady(), ConfigOK: m.matchesSaved(st), Events: history, HistoryOK: ok}
}

// Export one retained static version. No caller-supplied file paths, service
// files or credentials are included. Build the ZIP before sending any headers.
func (m *Manager) export(w http.ResponseWriter, r *http.Request, st State) error {
	query := r.URL.Query()
	id, version := query.Get("backup"), query.Get("version")
	i := slices.IndexFunc(st.Sites, func(s Site) bool {
		return s.ID == id && s.Port == 0 && version != "" && (version == s.Current || version == s.Previous)
	})
	if i < 0 {
		return problem("missingSite")
	}
	if !m.exportMu.TryLock() {
		return problem("exportBusy")
	}
	defer m.exportMu.Unlock()
	dir, err := m.versionDir(id, version)
	if err != nil {
		return problem("missingSite")
	}
	temp, err := os.CreateTemp("", "sitepilot-backup-*.zip")
	if err != nil {
		return problem("exportFailed")
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	if err = zipVersion(r.Context(), dir, temp); err != nil {
		return problem("exportFailed")
	}
	length, err := temp.Seek(0, io.SeekCurrent)
	if err != nil {
		return problem("exportFailed")
	}
	if _, err = temp.Seek(0, io.SeekStart); err != nil {
		return problem("exportFailed")
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
	w.Header().Set("Content-Disposition", "attachment; filename=\""+st.Sites[i].Domains[0]+"-"+version+".zip\"")
	_, _ = io.Copy(w, temp)
	return nil
}

func zipVersion(ctx context.Context, dir string, out io.Writer) error {
	files := map[string]int64{}
	if _, err := measure(ctx, dir, 4096, files); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	z := zip.NewWriter(out)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		dst, e := z.Create(name)
		if e != nil {
			return e
		}
		f, e := root.Open(filepath.FromSlash(name))
		if e != nil {
			return e
		}
		n, e := io.Copy(dst, io.LimitReader(f, files[name]+1))
		f.Close()
		if e != nil {
			return e
		}
		if n != files[name] {
			return io.ErrUnexpectedEOF
		}
	}
	return z.Close()
}
