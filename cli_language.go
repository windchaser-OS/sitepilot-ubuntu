package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const langFile = "/etc/sitepilot/language"

var cliLocale = defaultLocale

func tr(key string, values ...any) string {
	return cliLocale.text(key, values...)
}

func cliArgs(args []string) ([]string, error) {
	code := os.Getenv("SITEPILOT_LANG")
	if code == "" {
		if raw, err := os.ReadFile(langFile); err == nil {
			code = strings.TrimSpace(string(raw))
			if catalogs[locale(code)] == nil {
				code = ""
			}
		}
	}
	if len(args) > 0 && args[0] == "--lang" {
		if len(args) < 2 {
			return nil, fmt.Errorf("--lang <%s>", strings.Join(languages, ", "))
		}
		code, args = args[1], args[2:]
	}
	if code == "" {
		code = string(defaultLocale)
	}
	if catalogs[locale(code)] == nil {
		return nil, fmt.Errorf("--lang <%s>", strings.Join(languages, ", "))
	}
	cliLocale = locale(code)
	return args, nil
}

func (c *console) chooseLanguage() error {
	for i, code := range languages {
		fmt.Fprintf(c.out, "%2d   %-4s %s\n", i+1, code, locale(code).text("language"))
	}
	raw := c.ask(tr("chooseNumber") + " (1–10)")
	if raw == "" {
		return nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > len(languages) {
		return errors.New(tr("badInput"))
	}
	code := languages[n-1]
	if err := writeKey(langFile, code); err != nil {
		return err
	}
	if err := os.Chmod(langFile, 0644); err != nil {
		return err
	}
	cliLocale = locale(code)
	fmt.Fprintln(c.out, tr("chooseLanguage"), "·", tr("language"))
	return nil
}

type option struct{ command, label, params string }

var menuOptions = []option{
	{"", "exit", ""},
	{"list", "siteList", ""},
	{"publish", "upload", "DOMAIN FILE"},
	{"proxy", "proxy", "DOMAIN [PORT]"},
	{"apps", "apps", ""},
	{"verify", "verifyTitle", "DOMAIN [PAGE]"},
	{"enable", "resumeSite", "DOMAIN"},
	{"disable", "pauseSite", "DOMAIN"},
	{"rollback", "revertSite", "DOMAIN"},
	{"remove", "removeSite", "DOMAIN"},
	{"doctor", "doctor", ""},
	{"token", "showKey", ""},
	{"reset-token", "newKey", ""},
	{"tunnel", "tunnel", ""},
	{"", "chooseLanguage", ""},
	{"capacity", "roomMenu", ""},
	{"page", "updateOne", "DOMAIN PAGE FILE.html"},
	{"backup", "exportSite", "DOMAIN current|previous"},
	{"reload", "reloadRoutes", ""},
	{"monitor", "monitorMenu", "[hour|day|week]"},
	{"logs", "accessLogs", "[DOMAIN]"},
}

func (c *console) printMenu() {
	fmt.Fprintln(c.out, "\n  SitePilot   │  ", tr("console"))
	for n, op := range menuOptions {
		if n == 0 {
			continue
		}
		fmt.Fprintf(c.out, "%3d   %s", n, tr(op.label))
		if n == 14 {
			fmt.Fprint(c.out, " / Language")
		}
		fmt.Fprintln(c.out)
	}
	fmt.Fprintln(c.out, "  0  ", tr("exit"))
}

func helpText() string {
	var b strings.Builder
	fmt.Fprintln(&b, "SitePilot · Ubuntu ·", tr("console"))
	fmt.Fprintf(&b, "  %-46s %s\n", "sudo sitepilot menu", tr("menu"))
	for _, op := range menuOptions {
		if op.command == "" {
			continue
		}
		prefix := "sudo "
		if op.command == "doctor" || op.command == "tunnel" {
			prefix = ""
		}
		fmt.Fprintf(&b, "  %-46s %s\n", prefix+"sitepilot "+op.command+" "+op.params, tr(op.label))
	}
	fmt.Fprintf(&b, "  %-46s %s (%s)\n", "sudo sitepilot --lang en menu", tr("chooseLanguage"), strings.Join(languages, ", "))
	fmt.Fprintln(&b, "  DOMAIN · example.com / https://example.com/ / http://demo.test")
	fmt.Fprintln(&b, "  FILE   · HTML / ZIP (32 MiB)")
	return strings.TrimSpace(b.String())
}

const sshCommand = "ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER"

func tunnelHelp() string {
	return fmt.Sprintf("1. %s\n   sudo sitepilot menu\n   %s\n2. %s\n   %s\n   %s\n3. %s",
		tr("onServer"), tr("tokenOptions"), tr("onPC"), tr("sshHelp"), sshCommand, tr("sshOpen"))
}
