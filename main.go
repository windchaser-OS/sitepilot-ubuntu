package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed web
var assets embed.FS

const addr = "127.0.0.1:9180"

func main() {
	args, err := cliArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	action := ""
	if len(args) == 1 {
		action = args[0]
	}
	switch action {
	case "doctor":
		if !doctor() {
			os.Exit(1)
		}
	case "init":
		if err := initialize(base); err != nil {
			log.Fatal(err)
		}
	case "keygen":
		fmt.Println(newID() + newID())
	case "token":
		token, err := os.ReadFile("/etc/sitepilot/token")
		if err != nil {
			log.Fatal(tr("sudoHint"))
		}
		if interactive() {
			(&console{token: strings.TrimSpace(string(token)), out: os.Stdout}).showKey()
		} else {
			fmt.Print(string(token))
		}
	case "serve":
		key, err := os.ReadFile(filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "token"))
		token := strings.TrimSpace(string(key))
		if err != nil || len(token) != 48 {
			log.Fatal("令牌读取失败，请检查服务配置")
		}
		list, err := os.ReadFile("/etc/sitepilot/ports")
		if err != nil {
			log.Fatal(err)
		}
		m := &Manager{dir: base, load: reload}
		for _, v := range strings.Fields(string(list)) {
			p, e := strconv.Atoi(v)
			if e != nil || p < 1024 || p > 65535 || p == 2019 || p == panelPort {
				log.Fatal("invalid port: ", v)
			}
			m.ports = append(m.ports, p)
		}
		if _, err = m.read(); err != nil {
			log.Fatal(err)
		}
		server := &http.Server{Addr: addr, Handler: handler(m, token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 2 * time.Minute, WriteTimeout: 4 * time.Minute, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		done := m.startMonitoring(ctx)
		err = serveUntilStopped(ctx, server)
		stop()
		<-done
		if err != nil {
			log.Fatal(err)
		}
	default:
		if err := runCLI(args); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

// Finish an in-flight Caddy validation and configuration commit before a token
// reset or package upgrade stops the API service.
func serveUntilStopped(ctx context.Context, server *http.Server) error {
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 75*time.Second)
		defer cancel()
		return server.Shutdown(drain)
	}
}

func edgeReady() bool {
	c, e := net.DialTimeout("unix", strings.TrimPrefix(socket, "unix/"), time.Second)
	if e != nil {
		return false
	}
	c.Close()
	return true
}

func handler(m *Manager, token string) http.Handler {
	labels := browserCatalog()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'self'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		lang := locale(r.Header.Get(languageHeader))
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, lang.text("hostBlocked"), 403)
			return
		}
		if r.URL.Path == "/translations.js" {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write(labels)
			return
		}
		if r.URL.Path != "/api" {
			path := r.URL.Path
			if path == "/" {
				path = "/index.html"
			}
			switch path {
			case "/index.html", "/app.js", "/language.js", "/capacity.js", "/inspection.js", "/room.js", "/monitor.js", "/maintenance.js", "/style.css", "/wallpaper.svg":
			default:
				http.NotFound(w, r)
				return
			}
			http.ServeFileFS(w, r, assets, "web"+path)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			http.Error(w, lang.text("originBlocked"), 403)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, lang.text("unauthorized"), 401)
			return
		}
		var st State
		switch r.Method {
		case "GET":
			if r.URL.Query().Has("applications") {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(m.applications(r.Context()))
				return
			}
			st, err = m.read()
			if r.URL.Query().Has("monitor") && err == nil {
				report, issue := m.monitor(time.Now(), st, r.URL.Query())
				if issue != nil {
					http.Error(w, lang.describe(issue), 400)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(report)
				return
			}
			if r.URL.Query().Has("operations") && err == nil {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(m.operations(st))
				return
			}
			if r.URL.Query().Has("backup") && err == nil {
				if err = m.export(w, r, st); err != nil {
					http.Error(w, lang.describe(err), 400)
				}
				return
			}
			if r.URL.Query().Has("capacity") && err == nil {
				report := m.storage(r.Context(), st)
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(report)
				return
			}
			if r.URL.Query().Has("pages") && err == nil {
				detail, issue := m.pages(r.Context(), st, r.URL.Query().Get("pages"))
				if issue != nil {
					http.Error(w, lang.describe(issue), 400)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(detail)
				return
			}
			if name := r.URL.Query().Get("verify"); name != "" && err == nil {
				result, ok := m.verify(r.Context(), st, name, r.URL.Query().Get("page"), lang)
				if !ok {
					http.Error(w, lang.text("verifyEnabled"), 400)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(result)
				return
			}
		case "POST":
			var c Change
			var u Upload
			c, u, err = parse(w, r)
			if err == nil {
				st, err = m.change(c, u)
			}
		default:
			http.Error(w, "Method not allowed", 405)
			return
		}
		if err != nil {
			http.Error(w, lang.describe(err), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			State
			Ports []int
			Edge  bool
		}{st, m.ports, edgeReady()})
	})
}

func parse(w http.ResponseWriter, r *http.Request) (Change, Upload, error) {
	var c Change
	var u Upload
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+(128<<10))
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		return c, u, problem("badForm")
	}
	if err := json.Unmarshal([]byte(r.PostForm.Get("change")), &c); err != nil {
		return c, u, problem("badInput")
	}
	f, h, err := r.FormFile("file")
	if errors.Is(err, http.ErrMissingFile) {
		return c, u, nil
	}
	if err != nil {
		return c, u, err
	}
	defer f.Close()
	u.Name = h.Filename
	u.Data, err = io.ReadAll(f)
	return c, u, err
}
