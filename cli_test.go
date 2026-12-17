package main

import (
	"bufio"
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	m := testManager(t)
	server := httptest.NewServer(handler(m, "test-token"))
	defer server.Close()
	var output bytes.Buffer
	c := console{server.URL + "/api", "test-token", bufio.NewScanner(strings.NewReader("1\n4\n0\n")), &output}
	if err := c.menu(); err != nil || !strings.Contains(output.String(), "共 0 个网站") {
		t.Fatal(err, output.String())
	}
	f := filepath.Join(t.TempDir(), "hello world.html")
	if err := os.WriteFile(f, []byte("A"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(input string, args ...string) error {
		c.in = bufio.NewScanner(strings.NewReader(input))
		return c.command(args)
	}
	if err := run("", "publish", "http://Test.example.org/", f); err != nil {
		t.Fatal(err)
	}
	if err := run("", "publish", "test.example.org", f); err == nil {
		t.Fatal("no confirmation")
	}
	for _, cmd := range []string{"publish", "rollback", "disable", "disable", "enable"} {
		args := []string{cmd, "test.example.org"}
		if cmd == "publish" {
			args = append(args, f)
		}
		if err := run("y\n", args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := run("wrong\n", "remove", "test.example.org"); err == nil {
		t.Fatal("wrong confirmation")
	}
	if err := run("test.example.org\n", "remove", "test.example.org"); err != nil {
		t.Fatal(err)
	}
	st, _ := m.read()
	if len(st.Sites) != 0 || st.Revision != 6 {
		t.Fatal(st)
	}
}

func TestCLICapacity(t *testing.T) {
	m := testManager(t)
	_, err := m.change(Change{Action: "create", Domains: "demo.test other.test"}, Upload{"sample.html", []byte("payload")})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler(m, "secret"))
	defer srv.Close()
	var output bytes.Buffer
	c := console{srv.URL + "/api", "secret", bufio.NewScanner(strings.NewReader("15\n0\n")), &output}
	if err := c.command([]string{"capacity"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "7 B") || !strings.Contains(output.String(), "demo.test") || !strings.Contains(output.String(), "vCPU") {
		t.Fatal(output.String())
	}
	output.Reset()
	if err := c.menu(); err != nil || !strings.Contains(output.String(), "7 B") {
		t.Fatal(err, output.String())
	}
}
