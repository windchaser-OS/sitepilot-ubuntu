package main

import (
	"errors"
	"fmt"
	"net/url"
	"text/tabwriter"
	"time"
)

// Both CLI views read the same snapshot as the panel. Never open a file
// supplied by an operator, render terminal escapes or print unmasked log rows.
func (c *console) readMonitor(query url.Values, revision int) (monitorReport, error) {
	var data monitorReport
	query.Set("monitor", "1")
	if err := c.call("?"+query.Encode(), nil, "", &data); err != nil {
		return data, err
	}
	if revision >= 0 && data.Revision != revision {
		return data, errors.New(tr("stale"))
	}
	if !data.Ready {
		return data, errors.New(tr("checkingOps"))
	}
	if data.Partial || data.Fault || data.Now-data.Updated > 12 {
		fmt.Fprintln(c.out, tr("partialStats"))
	}
	if data.Skipped > 0 {
		fmt.Fprintln(c.out, tr("skippedRows", data.Skipped))
	}
	start := time.Unix(max(data.Start, data.Since), 0).UTC().Format(time.DateTime)
	now := time.Unix(data.Now, 0).UTC().Format(time.DateTime)
	fmt.Fprintln(c.out, start, "–", now, "UTC")
	return data, nil
}

func (c *console) monitor(period string) error {
	data, err := c.readMonitor(url.Values{"period": {period}}, -1)
	if err != nil {
		return err
	}
	rate := func(v *float64) string {
		if v == nil {
			return "—"
		}
		return byteSize(int64(*v+.5)) + "/s"
	}
	usage := func(used, total int64) string {
		if total <= 0 {
			return "—"
		}
		return fmt.Sprintf("%.1f%% (%s / %s)", 100*float64(used)/float64(total), byteSize(used), byteSize(total))
	}
	if len(data.Samples) > 0 {
		p := data.Samples[len(data.Samples)-1]
		if data.Now-p.At > 12 {
			fmt.Fprintln(c.out, tr("partialStats"))
		}
		cpu := "—"
		if p.CPU != nil {
			cpu = fmt.Sprintf("%.1f%%", *p.CPU)
		}
		fmt.Fprintln(c.out, time.Unix(p.At, 0).UTC().Format(time.TimeOnly), "UTC  CPU", cpu, " · ", tr("ramLimit"), usage(p.UsedRAM, p.RAM), " · ", tr("diskUsage"), usage(p.UsedDisk, p.Disk))
		fmt.Fprintln(c.out, tr("bandwidth"), " ↑", rate(p.TX), " ↓", rate(p.RX))
	}
	table := tabwriter.NewWriter(c.out, 0, 0, 3, ' ', 0)
	fmt.Fprintln(table, tr("domain")+"\t"+tr("views")+"\t"+tr("requests")+"\t"+tr("errors")+"\t"+tr("recvBytes")+"\t"+tr("sentBytes"))
	row := func(name string, s trafficTotals) {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%s\t%s\n", name, s.Views, s.Requests, s.Errors, byteSize(s.Received), byteSize(s.Sent))
	}
	for _, s := range data.Sites {
		row(s.Name, s.trafficTotals)
	}
	row(tr("allSites"), data.Totals)
	return table.Flush()
}

func (c *console) accessLogs(site string, revision int) error {
	data, err := c.readMonitor(url.Values{"period": {"week"}, "logs": {"1"}, "site": {site}}, revision)
	if err != nil {
		return err
	}
	if len(data.Logs) == 0 {
		fmt.Fprintln(c.out, tr("noHits"))
		return nil
	}
	fmt.Fprintln(c.out, tr("logCount", len(data.Logs), data.Matches), " · ", tr("logBytes"))
	for _, h := range data.Logs {
		fmt.Fprintf(c.out, "%s UTC  %d  %q %q %q  %q  %.1f ms  %s / %s\n",
			time.UnixMilli(h.At).UTC().Format("2006-01-02 15:04:05.000"),
			h.Status, h.Host, h.Method, h.Path, h.Peer, h.MS, byteSize(h.Received), byteSize(h.Sent))
	}
	return nil
}
