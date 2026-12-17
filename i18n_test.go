package main

import (
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestCatalogs(t *testing.T) {
	fields := regexp.MustCompile(`\{[0-9]+\}`)
	placeholders := func(s string) string {
		matches := fields.FindAllString(s, -1)
		slices.Sort(matches)
		return strings.Join(matches, " ")
	}
	base := catalogs[defaultLocale]
	if len(catalogs) != 10 {
		t.Fatal("Expected ten locales")
	}
	for code, labels := range catalogs {
		if len(base) != len(labels) {
			t.Errorf("%s has %d keys, want %d", code, len(labels), len(base))
		}
		for k, s := range base {
			v := labels[k]
			if strings.TrimSpace(v) == "" || placeholders(s) != placeholders(v) {
				t.Errorf("%s: missing text or mismatched placeholders for %s", code, k)
			}
			if code != "zh" && strings.ContainsAny(v, "，。请") && code != "ja" {
				t.Errorf("%s: review translation for %s", code, k)
			}
		}
	}
}
func TestPerRequestLanguage(t *testing.T) {
	h := handler(testManager(t), "secret")
	for _, code := range append(slices.Clone(languages), "unknown", "") {
		r := httptest.NewRequest("GET", "http://"+addr+"/api", nil)
		r.Header.Set(languageHeader, code)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := catalogs[locale(code)]["unauthorized"]
		if want == "" {
			want = catalogs["zh"]["unauthorized"]
		}
		if w.Code != 401 || strings.TrimSpace(w.Body.String()) != want {
			t.Errorf("%s unexpected error %q", code, w.Body.String())
		}
	}
	if locale("en").describe(problem("duplicate", "abc.test")) != "abc.test is already assigned." {
		t.Fatal("format")
	}
}

func TestCLILocales(t *testing.T) {
	old := cliLocale
	defer func() { cliLocale = old }()
	for _, code := range languages {
		args, err := cliArgs([]string{"--lang", code, "menu"})
		if err != nil || !slices.Equal(args, []string{"menu"}) || cliLocale != locale(code) {
			t.Fatal(code, args, err)
		}
		if !strings.Contains(helpText(), catalogs[cliLocale]["newKey"]) || !strings.Contains(tunnelHelp(), "127.0.0.1:19180:127.0.0.1:9180") {
			t.Fatal(code)
		}
	}
	if _, err := cliArgs([]string{"--lang", "invalid"}); err == nil {
		t.Fatal("invalid language")
	}
}
