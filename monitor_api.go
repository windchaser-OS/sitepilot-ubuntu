package main

import (
	"cmp"
	"context"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

type siteTraffic struct {
	ID, Name string
	trafficTotals
}
type monitorReport struct {
	Revision                            int
	Now, Since, Start, Updated, Skipped int64
	Ready, Fault, Partial               bool
	Samples                             []hostPoint
	Sites                               []siteTraffic
	Totals                              trafficTotals
	Matches                             int
	Logs                                []accessHit
}
type monitorFilter struct {
	period, site, query string
	logs                bool
	code                int
}

func parseMonitorFilter(q url.Values, st State) (monitorFilter, error) {
	f := monitorFilter{period: q.Get("period"), site: q.Get("site"), query: strings.ToLower(strings.TrimSpace(q.Get("q"))), logs: q.Get("logs") == "1"}
	switch f.period {
	case "":
		f.period = "day"
	case "hour", "day", "week":
	default:
		return f, problem("badInput")
	}
	if len(f.query) > 240 || (f.site != "" && !slices.ContainsFunc(st.Sites, func(s Site) bool { return f.site == s.ID })) {
		return f, problem("badInput")
	}
	if code := q.Get("code"); code != "" {
		n, e := strconv.Atoi(code)
		if e != nil || !((n >= 1 && n <= 5) || (n >= 100 && n <= 599)) {
			return f, problem("badInput")
		}
		f.code = n
	}
	return f, nil
}
func (f monitorFilter) matches(h *accessHit) bool {
	if f.code != 0 && f.code != h.Status && f.code != h.Status/100 {
		return false
	}
	return f.query == "" || strings.Contains(h.Host, f.query) || strings.Contains(strings.ToLower(h.Path), f.query)
}

func (m *Manager) monitor(now time.Time, st State, q url.Values) (monitorReport, error) {
	f, e := parseMonitorFilter(q, st)
	if e != nil {
		return monitorReport{}, e
	}
	out := monitorReport{Revision: st.Revision, Now: now.Unix(), Start: periodStart(now, f.period),
		Sites: []siteTraffic{}, Samples: m.history.snapshot(), Logs: []accessHit{}}
	l := m.ledger
	if l == nil {
		return out, nil
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	out.Ready = l.ready
	out.Fault = l.fault || l.saveFault
	out.Since = l.book.Since
	out.Updated = l.updated
	out.Partial = l.book.Partial
	out.Skipped = l.book.Skipped
	var matches []*accessHit
	for _, s := range st.Sites {
		row := siteTraffic{ID: s.ID, Name: s.Domains[0]}
		if c := l.book.Sites[s.ID]; c != nil {
			row.trafficTotals = c.sum(now, f.period)
			out.Totals.add(row.trafficTotals)
		}
		out.Sites = append(out.Sites, row)
		if !f.logs || (f.site != "" && f.site != s.ID) {
			continue
		}
		ring := l.recent[s.ID]
		if ring == nil {
			continue
		}
		for i := range ring.rows {
			hit := &ring.rows[(ring.next+len(ring.rows)-1-i)%len(ring.rows)]
			if hit.At/1000 >= out.Start && f.matches(hit) {
				matches = append(matches, hit)
			}
		}
	}
	out.Matches = len(matches)
	slices.SortStableFunc(matches, func(a, b *accessHit) int { return cmp.Compare(b.At, a.At) })
	for _, h := range matches[:min(recentLimit, len(matches))] {
		out.Logs = append(out.Logs, *h)
	}
	return out, nil
}

// Sampling continues with no browser connected. The stable Caddy access file
// also covers downtime of this process. Only aggregate buckets and offsets
// are checkpointed, together, to avoid gaps and duplicate counts.
func (m *Manager) startMonitoring(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	l := loadLedger(m.dir, time.Now())
	m.ledger = l
	m.history.add(readHostSample(m.dir))
	go func() {
		defer close(done)
		ticker := time.NewTicker(monitorInterval)
		defer ticker.Stop()
		lastFlush := time.Now()
		for {
			st, err := m.read()
			if err == nil {
				l.poll(time.Now(), st)
			} else {
				l.mu.Lock()
				l.fault = true
				l.mu.Unlock()
			}
			if time.Since(lastFlush) >= 30*time.Second {
				l.flush()
				lastFlush = time.Now()
			}
			select {
			case <-ctx.Done():
				l.flush()
				return
			case <-ticker.C:
				m.history.add(readHostSample(m.dir))
			}
		}
	}()
	return done
}
