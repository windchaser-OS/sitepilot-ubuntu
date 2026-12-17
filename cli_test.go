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
