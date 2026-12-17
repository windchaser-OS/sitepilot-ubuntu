package main

import (
	"bytes"
	"context"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAPI(t *testing.T) {
	m := testManager(t)
	h := handler(m, "secret")
	for _, tc := range []struct {
		host, token, origin string
		status              int
	}{
		{addr, "", "", 401}, {addr, "secret", "https://attacker.test", 403}, {"a.test:9180", "secret", "", 403}, {addr, "secret", "", 200},
	} {
		r := httptest.NewRequest("GET", "http://"+tc.host+"/api", nil)
		r.Header.Set("Authorization", "Bearer "+tc.token)
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatal(w.Code)
		}
	}
	var b bytes.Buffer
	form := multipart.NewWriter(&b)
	form.WriteField("change", `{"Action":"create","Domains":"a.test","HTTP":true}`)
	f, _ := form.CreateFormFile("file", "a.html")
	f.Write([]byte("hello"))
	form.Close()
	r := httptest.NewRequest("POST", "http://"+addr+"/api", &b)
	r.Header.Set("Authorization", "Bearer secret")
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "a.test") {
		t.Fatal(w.Body.String())
	}
}

func TestPanelShutdownDrainsActiveRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan string, 1)
	started := make(chan struct{})
	finish := make(chan struct{})
	stopped := make(chan error, 1)
	server := &http.Server{Addr: "127.0.0.1:0",
		BaseContext: func(l net.Listener) context.Context { ready <- l.Addr().String(); return context.Background() },
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(started)
			<-finish
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	draining := make(chan struct{})
	server.RegisterOnShutdown(func() { close(draining) })
	go func() { stopped <- serveUntilStopped(ctx, server) }()
	result := make(chan int, 1)
	client := http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{}}
	var addr string
	select {
	case addr = <-ready:
	case err := <-stopped:
		t.Fatal(err)
	case <-time.After(3 * time.Second):
		t.Fatal("listen timeout")
	}
	go func() {
		resp, err := client.Get("http://" + addr)
		if err != nil {
			result <- 0
			return
		}
		resp.Body.Close()
		result <- resp.StatusCode
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request timeout")
	}
	cancel()
	select {
	case <-draining:
	case <-time.After(3 * time.Second):
		close(finish)
		t.Fatal("drain timeout")
	}
	close(finish)
	if status := <-result; status != 204 {
		t.Fatal(status)
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
}
