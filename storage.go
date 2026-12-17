package main

import (
	"cmp"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Bytes counts file content once. Allocated rounds files and directories
// to blocks for budgeting, independent of compression and sparse files.
type footprint struct {
	Bytes, Allocated, Files, Pages, Entries int64
}
type releaseSizes struct{ Current, Previous footprint }

type capacityReport struct {
	Revision, Used, Limit int
	Sizes                 map[string]releaseSizes
	Incomplete            bool
	Remaining             *int
	Host                  hostResources
	Sample                footprint
	Static                int
	Budget                headroom
	Reason                string
}

func isPage(name string) bool {
	ext := filepath.Ext(name)
	return strings.EqualFold(ext, ".html") || strings.EqualFold(ext, ".htm")
}

func (m *Manager) versionDir(id, version string) (string, error) {
	dir := m.dir
	for _, part := range []string{"www", id, version} {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fs.ErrInvalid
		}
	}
	return dir, nil
}

func measure(ctx context.Context, dir string, block int64, files map[string]int64) (footprint, error) {
	var size footprint
	var index bool
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		size.Entries++
		if entry.IsDir() {
			size.Allocated += block
			return nil
		}
		if !entry.Type().IsRegular() {
			return fs.ErrInvalid
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > maxExpanded-size.Bytes || size.Files >= 3000 {
			return fs.ErrInvalid
		}
		size.Files++
		size.Bytes += info.Size()
		size.Allocated += max(1, (info.Size()+block-1)/block) * block
		path = filepath.ToSlash(strings.TrimPrefix(path, dir+string(os.PathSeparator)))
		if path == "index.html" && info.Size() > 0 {
			index = true
		}
		if isPage(path) {
			size.Pages++
		}
		if files != nil {
			files[path] = info.Size()
		}
		return nil
	})
	if err == nil && !index {
		err = fs.ErrInvalid
	}
	return size, err
}

// Published directories are immutable. Cache just their totals in memory,
// never paths or file contents. Old releases also work after an upgrade.
func (m *Manager) storage(ctx context.Context, st State) capacityReport {
	m.storageMu.Lock()
	defer m.storageMu.Unlock()
	report := capacityReport{Revision: st.Revision, Used: len(st.Sites), Limit: maxSites, Sizes: make(map[string]releaseSizes)}
	report.Host = inspectHost(m.dir)
	live := make(map[string]footprint)
	read := func(id, version string) footprint {
		if version == "" {
			return footprint{}
		}
		key := id + "/" + version
		size, ok := m.measured[key]
		if !ok {
			dir, err := m.versionDir(id, version)
			if err == nil {
				size, err = measure(ctx, dir, report.Host.Block, nil)
			}
			if err != nil {
				report.Incomplete = true
				return footprint{}
			}
		}
		live[key] = size
		return size
	}
	for _, site := range st.Sites {
		if site.Port != 0 {
			continue
		}
		report.Sizes[site.ID] = releaseSizes{read(site.ID, site.Current), read(site.ID, site.Previous)}
	}
	if ctx.Err() == nil {
		m.measured = live
	}
	report.plan()
	return report
}

type pageSize struct {
	Path       string
	Bytes      int64
	LocalBytes int64
	Partial    bool
}
type pageList struct {
	Current string
	Pages   []pageSize
}

func (m *Manager) pages(ctx context.Context, st State, id string) (pageList, error) {
	var result pageList
	i := slices.IndexFunc(st.Sites, func(s Site) bool { return s.ID == id && s.Port == 0 })
	if i < 0 {
		return result, problem("missingSite")
	}
	result.Current = st.Sites[i].Current
	dir, err := m.versionDir(id, result.Current)
	if err != nil {
		return result, problem("missingSite")
	}
	files := make(map[string]int64)
	if _, err = measure(ctx, dir, 4096, files); err != nil {
		return result, problem("missingIndex")
	}
	for path, size := range files {
		if isPage(path) {
			result.Pages = append(result.Pages, pageSize{Path: path, Bytes: size})
		}
	}
	slices.SortFunc(result.Pages, func(a, b pageSize) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Path, b.Path))
	})
	if err := localAssets(ctx, dir, files, result.Pages); err != nil {
		return pageList{}, problem("missingIndex")
	}
	slices.SortStableFunc(result.Pages, func(a, b pageSize) int { return cmp.Compare(b.LocalBytes, a.LocalBytes) })
	return result, nil
}
