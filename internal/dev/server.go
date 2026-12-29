package dev

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/ai"
)

// Generator regenerates trilha_gen.go; injected by the CLI.
type Generator func() error

// Server is the dev supervisor: public listener + proxy + child process.
type Server struct {
	Root     string
	Module   string // module path, for the scan behind the route inspector
	Addr     string
	Generate Generator
	Out      io.Writer
	// Version is the CLI's, reported by the dev MCP endpoint.
	Version string
	// Tools are added to the dev MCP endpoint's own (list_routes,
	// get_errors, get_logs); the CLI passes the embedded documentation.
	Tools []*ai.Tool

	mu        sync.Mutex
	child     *exec.Cmd
	childPort int
	proxy     *httputil.ReverseProxy
	buildErr  string
	clients   map[chan string]struct{}
	binPath   string
	secret    string
	log       *devLog
	mcpOnce   sync.Once
	mcp       http.Handler
}

// exeName gives a path the extension the system needs to execute it. `go build -o`
// writes the literal name it is given, and on Windows exec.LookPath only accepts a
// file whose extension is in PATHEXT — so a binary called "app" is reported as not
// found in %PATH% while it sits right there on disk.
func exeName(path string) string {
	if runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(path), ".exe") {
		return path + ".exe"
	}
	return path
}

// Run generates, builds, starts the child and watches for changes until ctx
// is cancelled.
func (s *Server) Run(ctx context.Context) error {
	if s.Out == nil {
		s.Out = os.Stdout
	}
	s.clients = map[chan string]struct{}{}
	s.startLog()
	// .trilha/ is shared with the trilha-spec protocol, whose files are
	// committed; only cache/ is ours, and only cache/ is ignored.
	s.binPath = exeName(filepath.Join(s.Root, ".trilha", "cache", "app"))
	if err := os.MkdirAll(filepath.Dir(s.binPath), 0o755); err != nil {
		return err
	}
	_ = os.WriteFile(filepath.Join(s.Root, ".trilha", "cache", ".gitignore"), []byte("*\n"), 0o644)

	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("cannot listen on %s: %w", s.Addr, err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(s.serveHTTP)}
	go func() { _ = srv.Serve(ln) }()
	fmt.Fprintf(s.Out, "→ http://localhost:%d\n", ln.Addr().(*net.TCPAddr).Port)
	fmt.Fprintf(s.Out, "  routes: http://localhost:%d%s\n", ln.Addr().(*net.TCPAddr).Port, InspectorPath)
	fmt.Fprintf(s.Out, "  mcp:    http://localhost:%d%s (this machine only)\n", ln.Addr().(*net.TCPAddr).Port, MCPPath)

	s.rebuild()

	stop := make(chan struct{})
	changes := Watch(s.Root, 250*time.Millisecond, 100*time.Millisecond, stop)
	for {
		select {
		case <-ctx.Done():
			close(stop)
			s.stopChild()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return srv.Shutdown(shutdownCtx)
		case change := <-changes:
			if change.StaticOnly {
				fmt.Fprintf(s.Out, "↻ %s (static)\n", summarize(change.Paths))
				s.broadcast("reload")
				continue
			}
			fmt.Fprintf(s.Out, "↻ %s\n", summarize(change.Paths))
			s.rebuild()
		}
	}
}

func summarize(paths []string) string {
	if len(paths) == 1 {
		return paths[0]
	}
	return fmt.Sprintf("%s (+%d)", paths[0], len(paths)-1)
}

// rebuild runs gen + go build, then swaps the child process.
func (s *Server) rebuild() {
	start := time.Now()
	if err := s.Generate(); err != nil {
		s.fail("trilha gen:\n" + err.Error())
		return
	}
	cmd := exec.Command("go", "build", "-o", s.binPath, ".")
	cmd.Dir = s.Root
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		s.fail(out.String())
		return
	}
	port, err := s.startChild()
	if err != nil {
		s.fail(err.Error())
		return
	}
	s.mu.Lock()
	s.buildErr = ""
	s.childPort = port
	target, _ := url.Parse("http://127.0.0.1:" + strconv.Itoa(port))
	s.proxy = httputil.NewSingleHostReverseProxy(target)
	s.proxy.FlushInterval = -1
	s.proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "app unavailable: "+err.Error(), http.StatusBadGateway)
	}
	s.mu.Unlock()
	fmt.Fprintf(s.Out, "✓ pronto (%s)\n", time.Since(start).Round(time.Millisecond))
	s.broadcast("reload")
}

func (s *Server) fail(msg string) {
	s.mu.Lock()
	s.buildErr = msg
	s.mu.Unlock()
	s.log.build(msg)
	s.stopChild()
	fmt.Fprintf(s.Out, "✗ erro:\n%s\n", msg)
	s.broadcast("reload")
}

// startChild launches the built binary on a free port and waits for it.
func (s *Server) startChild() (int, error) {
	s.stopChild()
	port, err := freePort()
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(s.binPath)
	cmd.Dir = s.Root
	cmd.Env = append(os.Environ(), "TRILHA_ENV=dev", "ADDR=127.0.0.1:"+strconv.Itoa(port))
	if os.Getenv("TRILHA_SECRET") == "" && os.Getenv("TRILHA_SECRET_FILE") == "" {
		// One ephemeral secret per dev session, so signed cookies survive rebuilds.
		cmd.Env = append(cmd.Env, "TRILHA_SECRET="+s.devSecret())
	}
	cmd.Stdout, cmd.Stderr = s.Out, s.Out
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	s.child = cmd
	s.mu.Unlock()
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-exited:
			return 0, fmt.Errorf("o app terminou ao iniciar: %v", err)
		default:
		}
		conn, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(port), 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return port, nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return 0, errors.New("the app did not answer within 10 s")
}

func (s *Server) devSecret() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.secret == "" {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		s.secret = base64.StdEncoding.EncodeToString(b)
	}
	return s.secret
}

func (s *Server) stopChild() {
	s.mu.Lock()
	c := s.child
	s.child = nil
	s.proxy = nil
	s.mu.Unlock()
	if c == nil || c.Process == nil {
		return
	}
	_ = c.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() { _, _ = c.Process.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		_ = c.Process.Kill()
	}
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// ---- HTTP: proxy, error page and SSE ---------------------------------------

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/_trilha/events" {
		s.events(w, r)
		return
	}
	if r.URL.Path == InspectorPath {
		s.serveInspector(w, r)
		return
	}
	if r.URL.Path == MCPPath {
		s.serveMCP(w, r)
		return
	}
	// What the browser has to say. The two paths are answered here and never
	// reach the application: the point of them is the terminal.
	if r.URL.Path == trilha.ReportPath {
		s.cspReport(w, r)
		return
	}
	if r.URL.Path == BrowserPath {
		s.browserReport(w, r)
		return
	}
	s.mu.Lock()
	proxy, buildErr := s.proxy, s.buildErr
	s.mu.Unlock()
	if buildErr != "" || proxy == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		msg := buildErr
		if msg == "" {
			msg = "compilando..."
		}
		_, _ = io.WriteString(w, trilha.CompileErrorPage(msg))
		return
	}
	proxy.ServeHTTP(w, r)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", 500)
		return
	}
	ch := make(chan string, 4)
	s.mu.Lock()
	s.clients[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(200)
	_, _ = io.WriteString(w, ": trilha dev\n\n")
	fl.Flush()
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			fl.Flush()
		case <-ping.C:
			_, _ = io.WriteString(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

func (s *Server) broadcast(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}
