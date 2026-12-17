package main

import (
	"encoding/json"
	"math"
	"net/netip"
	"strings"
	"time"
	"unicode"
)

const daySeconds int64 = 86400
const recentLimit = 100

type accessHit struct {
	ID, Host, Method, Path, Peer string
	At                           int64 // Unix milliseconds
	Status                       int
	MS                           float64
	Received, Sent               int64
	View                         bool
}
type trafficTotals struct{ Requests, Views, Errors, Received, Sent int64 }
type timedTotals struct {
	Start int64
	trafficTotals
}
type siteCounts struct {
	Hour timedTotals
	Days [7]timedTotals
}

func maskedPeer(value string) string {
	ip, err := netip.ParseAddr(value)
	if err != nil {
		return ""
	}
	ip = ip.Unmap()
	bits := 48
	if ip.Is4() {
		bits = 24
	}
	return netip.PrefixFrom(ip, bits).Masked().String()
}

func visiblePath(s string) string {
	s, _, _ = strings.Cut(s, "?")
	s, _, _ = strings.Cut(s, "#")
	var b strings.Builder
	for _, v := range s {
		if !unicode.IsPrint(v) {
			v = '�'
		}
		b.WriteRune(v)
		if b.Len() >= 384 {
			b.WriteRune('…')
			break
		}
	}
	return b.String()
}

// Automatic HTTP upgrades and unmatched hostnames can be logged before
// any managed handler runs. They are neither site hits nor parse failures.
func outsideSite(line []byte) bool {
	var row struct {
		Logger string
		ID     string `json:"site_id"`
		Status *int
	}
	return json.Unmarshal(line, &row) == nil && row.ID == "" && row.Logger == "http.log.access" && row.Status != nil && (*row.Status == 0 || *row.Status == 308)
}

// Decode only the named fields we use. Never pass a raw Caddy record through
// the API or keep cookies, queries, user identifiers or raw addresses.
func parseHit(line []byte) (accessHit, bool) {
	var row struct {
		Site                           string `json:"site_id"`
		Host, Method, Path, Peer, Mime string
		TS, Duration                   float64
		Status                         int
		Size                           int64
		Read                           int64 `json:"bytes_read"`
	}
	if json.Unmarshal(line, &row) != nil || !ident.MatchString(row.Site) || row.TS <= 0 || row.TS > 253402300799 || row.Duration < 0 || row.Duration > 31536000 || row.Status < 100 || row.Status > 599 || row.Read < 0 || row.Size < 0 || row.Size > 1<<53 || row.Read > 1<<53 {
		return accessHit{}, false
	}
	host := strings.ToLower(strings.TrimSuffix(row.Host, "."))
	if !domainOK(host) || len(row.Method) == 0 || len(row.Method) > 32 {
		return accessHit{}, false
	}
	for _, v := range row.Method {
		if v < '!' || v > '~' {
			return accessHit{}, false
		}
	}
	mime, _, _ := strings.Cut(row.Mime, ";")
	mime = strings.TrimSpace(strings.ToLower(mime))
	isView := row.Method == "GET" && row.Status >= 200 && row.Status < 300 && (mime == "text/html" || mime == "application/xhtml+xml")
	return accessHit{ID: row.Site, Host: host, At: int64(math.Round(row.TS * 1000)), Status: row.Status,
		MS: math.Round(row.Duration*10000) / 10, Received: row.Read, Sent: row.Size, View: isView, Method: row.Method,
		Path: visiblePath(row.Path), Peer: maskedPeer(row.Peer)}, true
}

func (t *trafficTotals) add(v trafficTotals) {
	t.Requests += v.Requests
	t.Views += v.Views
	t.Errors += v.Errors
	t.Received += v.Received
	t.Sent += v.Sent
}

func (t *timedTotals) record(start int64, inc trafficTotals) {
	// Out-of-order completions must never replace a newer bucket.
	if t.Start > start {
		return
	}
	if t.Start < start {
		*t = timedTotals{Start: start}
	}
	t.add(inc)
}
func (c *siteCounts) add(h accessHit) {
	secs := h.At / 1000
	day := secs / daySeconds
	v := trafficTotals{Requests: 1, Received: h.Received, Sent: h.Sent}
	if h.View {
		v.Views = 1
	}
	if h.Status >= 400 {
		v.Errors = 1
	}
	c.Hour.record(secs/3600*3600, v)
	c.Days[day%7].record(day*daySeconds, v)
}

func periodStart(now time.Time, period string) int64 {
	sec := now.Unix()
	switch period {
	case "hour":
		return sec / 3600 * 3600
	case "week":
		return (sec/daySeconds - 6) * daySeconds
	default:
		return sec / daySeconds * daySeconds
	}
}
func (c *siteCounts) sum(now time.Time, period string) trafficTotals {
	var totals trafficTotals
	start := periodStart(now, period)
	if period == "hour" {
		if c.Hour.Start == start {
			return c.Hour.trafficTotals
		}
		return totals
	}
	for _, d := range c.Days {
		if d.Start >= start && d.Start <= now.Unix() {
			totals.add(d.trafficTotals)
		}
	}
	return totals
}

// Each site has an independent bounded history. A busy site cannot displace
// the last requests of a less active one.
type recentHits struct {
	rows []accessHit
	next int
}

func (r *recentHits) add(h accessHit) {
	if len(r.rows) < recentLimit {
		r.rows = append(r.rows, h)
	} else {
		r.rows[r.next] = h
	}
	r.next = (r.next + 1) % recentLimit
}
func (r *recentHits) newest() []accessHit {
	out := make([]accessHit, 0, len(r.rows))
	for i := 0; i < len(r.rows); i++ {
		out = append(out, r.rows[(r.next+len(r.rows)-1-i)%len(r.rows)])
	}
	return out
}
