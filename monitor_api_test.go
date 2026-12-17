package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMonitorAuthenticatedScope(t *testing.T) {
	m := testManager(t)
	st := fixture()
	raw, _ := st.render()
	if err := os.WriteFile(m.config(), raw, 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := os.Mkdir(filepath.Join(m.dir, "access"), 0700); err != nil {
		t.Fatal(err)
	}
	data := []byte{}
	for i, host := range []string{"a.test", "www.a.test", "b.test", "secret.test"} {
		id := st.Sites[0].ID
		if i == 2 {
			id = st.Sites[1].ID
		}
		if i == 3 {
			id = "aaaabbbbccccdddd00001111"
		}
		status := 200
		if i == 1 {
			status = 404
		}
		data = append(data, accessLine(id, host, "/Hi?a=private", "GET", "text/html", "10.2.3.56", status, 300, now)...)
	}
	if err := os.WriteFile(filepath.Join(m.dir, "access", "access.log"), data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := m.startMonitoring(ctx)
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("monitor shutdown stalled")
		}
	}()
	h := handler(m, "secret")
	get := func(q string, auth bool, expected int) monitorReport {
		t.Helper()
		req := httptest.NewRequest("GET", "http://"+addr+"/api?monitor=1"+q, nil)
		if auth {
			req.Header.Set("Authorization", "Bearer secret")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != expected {
			t.Fatalf("%s: %d, expected %d", q, w.Code, expected)
		}
		var info monitorReport
		if expected == http.StatusOK {
			if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
				t.Fatal("no cache guard")
			}
			for _, secret := range []string{"private", "10.2.3.56", "secret.test", "never expose", "www/", "access.log"} {
				if strings.Contains(w.Body.String(), secret) {
					t.Fatalf("leaked %s", secret)
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil {
				t.Fatal(err)
			}
		}
		return info
	}
	get("&logs=1", false, 401)
	for _, q := range []string{"&period=bad", "&site=bad", "&site=aaaabbbbccccdddd00001111", "&code=10", "&q=" + strings.Repeat("x", 256)} {
		get(q, true, 400)
	}
	var info monitorReport
	for i := 0; i < 100; i++ {
		info = get("&period=week", true, 200)
		if info.Ready {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !info.Ready || len(info.Samples) == 0 || len(info.Sites) != 2 || info.Totals.Requests != 3 || info.Totals.Views != 2 || info.Totals.Sent != 900 || info.Sites[0].Requests != 2 || len(info.Logs) > 0 {
		t.Fatalf("incorrect totals %+v", info)
	}
	show := get("&logs=1&code=4&site="+st.Sites[0].ID+"&q=www.A", true, 200)
	if len(show.Logs) != 1 || show.Logs[0].Path != "/Hi" || show.Logs[0].Status != 404 || show.Logs[0].Peer != "10.2.3.0/24" {
		t.Fatal(show.Logs)
	}
	if rows := get("&logs=1&q=miss", true, 200).Logs; len(rows) != 0 {
		t.Fatal("expected empty filter")
	}
	if rows := get("&logs=1&q=hi", true, 200).Logs; len(rows) != 3 {
		t.Fatal("filter did not search path")
	}
}
