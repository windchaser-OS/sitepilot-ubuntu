package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"
)

type trafficBook struct {
	Since, Skipped int64
	Partial        bool
	Sites          map[string]*siteCounts
	Offsets        map[string]int64
	LastFile       string
}

type trafficLedger struct {
	mu     sync.RWMutex
	dir    string
	book   trafficBook
	recent map[string]*recentHits
	// warmed is deliberately not persisted. Replay retained records once
	// after startup for the log viewer, without recounting them.
	warmed                         map[string]bool
	dirty, ready, fault, saveFault bool
	updated                        int64
}

func loadLedger(dir string, now time.Time) *trafficLedger {
	l := &trafficLedger{dir: dir, recent: map[string]*recentHits{}, warmed: map[string]bool{}}
	raw, err := os.ReadFile(filepath.Join(dir, "traffic.json"))
	if err != nil || json.Unmarshal(raw, &l.book) != nil || l.book.Since <= 0 || l.book.Sites == nil || l.book.Offsets == nil {
		l.book = trafficBook{Sites: map[string]*siteCounts{}, Offsets: map[string]int64{}, Since: now.Unix(), Partial: !errors.Is(err, os.ErrNotExist)}
		l.dirty = true
	}
	return l
}

func (l *trafficLedger) flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.dirty {
		return
	}
	raw, err := json.Marshal(l.book)
	if err == nil {
		err = writePrivate(filepath.Join(l.dir, "traffic.json"), raw)
	}
	l.saveFault = err != nil
	l.dirty = l.saveFault
}

var accessFileName = regexp.MustCompile(`^access(-[0-9T.:-]+(-(time|size))?)?\.log$`)

// The prefix guards against inode reuse. Renaming a file in place during
// rotation must keep its cursor; an incomplete first record gets no cursor.
func fileKey(f *os.File, info os.FileInfo) (string, error) {
	var b [256]byte
	n, err := f.ReadAt(b[:], 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	header, _, complete := bytes.Cut(b[:n], []byte("\n"))
	if !complete && n < len(b) {
		return "", nil
	}
	return fmt.Sprintf("%s%x", fileIdentity(info), sha256.Sum256(header)), nil
}

// Consume only complete lines. An overlong record is skipped as one unit,
// and the following lines still count. Never allocate an unbounded log line.
func nextRecord(r *bufio.Reader) (line []byte, length int64, err error) {
	for {
		block, e := r.ReadSlice('\n')
		length += int64(len(block))
		if errors.Is(e, bufio.ErrBufferFull) {
			continue
		}
		if length == int64(len(block)) {
			line = block
		}
		return line, length, e
	}
}

func (l *trafficLedger) consume(root *os.Root, name string, now time.Time, allowed map[string]bool) (string, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", os.ErrInvalid
	}
	f, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return "", err
	}
	key, err := fileKey(f, info)
	if err != nil || key == "" {
		return "", err
	}
	offset := l.book.Offsets[key]
	if offset < 0 || offset > info.Size() {
		offset = 0
		l.book.Partial = true
		l.dirty = true
	}
	pos := int64(0)
	if l.warmed[key] {
		pos = offset
	}
	if pos == info.Size() {
		return key, nil
	}
	input := io.NewSectionReader(f, pos, info.Size()-pos)
	reader := bufio.NewReaderSize(input, 64<<10)
	since := periodStart(now, "week")
	for {
		line, size, err := nextRecord(reader)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return key, err
		}
		pos += size
		newRecord := pos > offset
		if newRecord {
			l.book.Offsets[key] = pos
			l.book.LastFile = key
			l.dirty = true
		}
		h, valid := parseHit(line)
		if !valid && outsideSite(line) {
			continue
		}
		if !valid || h.At/1000 > now.Unix()+60 {
			if newRecord {
				l.book.Skipped++
			}
			continue
		}
		// Caddy can serve the new route between reading the state and
		// committing its file. Keep those first hits for the next poll.
		// Reports only join IDs that are in the current configuration.
		justPublished := newRecord && h.At/1000 >= now.Unix()-60 && len(l.book.Sites) < maxSites+16
		if h.At/1000 < since || (!allowed[h.ID] && !justPublished) {
			continue
		}
		if l.recent[h.ID] == nil {
			l.recent[h.ID] = &recentHits{}
		}
		l.recent[h.ID].add(h)
		if newRecord {
			totals := l.book.Sites[h.ID]
			if totals == nil {
				totals = &siteCounts{}
				l.book.Sites[h.ID] = totals
			}
			totals.add(h)
			l.book.Since = min(l.book.Since, h.At/1000)
		}
	}
	l.warmed[key] = true
	return key, nil
}

// The caller supplies an immutable state snapshot. No path or filename in
// the scan is provided by a browser or terminal user.
func (l *trafficLedger) poll(now time.Time, st State) {
	l.mu.Lock()
	defer l.mu.Unlock()
	allowed := make(map[string]bool, len(st.Sites))
	for _, s := range st.Sites {
		allowed[s.ID] = true
	}
	for id, c := range l.book.Sites {
		if !allowed[id] || c == nil {
			delete(l.book.Sites, id)
			l.dirty = true
			continue
		}
		for i, d := range c.Days {
			if d.Start > 0 && d.Start < periodStart(now, "week") {
				c.Days[i] = timedTotals{}
				l.dirty = true
			}
		}
		if c.Hour.Start > 0 && c.Hour.Start < periodStart(now, "hour") {
			c.Hour = timedTotals{}
			l.dirty = true
		}
	}
	for id, r := range l.recent {
		if !allowed[id] {
			delete(l.recent, id)
			continue
		}
		if l.updated/daySeconds != now.Unix()/daySeconds {
			rows := r.newest()
			r = &recentHits{}
			for i := len(rows) - 1; i >= 0; i-- {
				if rows[i].At/1000 >= periodStart(now, "week") {
					r.add(rows[i])
				}
			}
			l.recent[id] = r
		}
	}
	dir := filepath.Join(l.dir, "access")
	d, err := os.Lstat(dir)
	if err != nil || !d.IsDir() {
		l.fault = true
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		l.fault = true
		return
	}
	defer root.Close()
	entries, err := os.ReadDir(dir)
	if err != nil {
		l.fault = true
		return
	}
	names := []string{}
	for _, e := range entries {
		if accessFileName.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	seen := map[string]bool{}
	prior := l.book.LastFile
	failed := false
	for _, name := range names {
		key, e := l.consume(root, name, now, allowed)
		if e != nil {
			failed = true
			continue
		}
		if key != "" {
			seen[key] = true
		}
	}
	// Rotations may race the directory listing. Preserve recent cursors even
	// if a name temporarily disappears so the next poll cannot count it twice.
	if !failed {
		if prior != "" && !seen[prior] && len(seen) > 0 && l.book.LastFile != prior {
			l.book.Partial = true
			l.dirty = true
		}
		if len(l.book.Offsets) > 16 {
			for key := range l.book.Offsets {
				if !seen[key] && prior != key {
					delete(l.book.Offsets, key)
					delete(l.warmed, key)
					l.dirty = true
				}
			}
		}
		l.updated = now.Unix()
		l.ready = true
	}
	l.fault = failed
}
