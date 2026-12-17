package main

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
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
