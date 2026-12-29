package dev

// The development MCP endpoint (spec 195): what an agent asks a running
// `trilha dev` — which routes exist and who serves a path, what broke in the
// last build or at runtime, and what the terminal printed — without reading
// the terminal it cannot see. It lives in the supervisor, like the route
// inspector: a binary built for production has no such endpoint to leave on.
//
// Trust boundary: the agent and the dev server are on the same machine. The
// endpoint answers only a loopback peer that names the server by a loopback
// host and, when a browser is involved, comes from a loopback origin; it
// reads the project's tree (as the inspector does), and the lines the dev
// server already printed, with what looks like a secret blanked out. It never
// reads the environment, files outside the scan, or the session secret.

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/emersonjoe/trilha/ai"
	"github.com/emersonjoe/trilha/ai/mcp"
)

// MCPPath is where trilha dev serves its MCP endpoint (Streamable HTTP, POST).
const MCPPath = "/_trilha/mcp"

const (
	maxLogLines = 500     // the ring of terminal lines
	maxLineLen  = 2 << 10 // a longer line is cut, with a marker
	maxErrors   = 50      // the ring of errors
	maxBuildErr = 16 << 10
)

// devError is one thing that went wrong.
type devError struct {
	Time    time.Time `json:"time"`
	Kind    string    `json:"kind"` // build | runtime | browser
	Message string    `json:"message"`
}

// devLog keeps the last lines the dev server and the app printed, and the
// errors among them. It is an io.Writer next to the terminal: the terminal
// gets every byte as before; the ring gets whole lines, redacted.
type devLog struct {
	mu      sync.Mutex
	partial []byte
	lines   []string
	errs    []devError
}

func (l *devLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.partial = append(l.partial, p...)
	for {
		i := strings.IndexByte(string(l.partial), '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(l.partial[:i]), "\r")
		l.partial = l.partial[i+1:]
		l.add(line)
	}
	if len(l.partial) > 4*maxLineLen { // a writer that never ends its line
		l.add(string(l.partial))
		l.partial = nil
	}
	return len(p), nil
}

func (l *devLog) add(line string) {
	if len(line) > maxLineLen {
		line = line[:maxLineLen] + " …(cut)"
	}
	line = redact(line)
	l.lines = append(l.lines, line)
	if len(l.lines) > maxLogLines {
		l.lines = l.lines[len(l.lines)-maxLogLines:]
	}
	if kind := errorKind(line); kind != "" {
		l.addError(kind, line)
	}
}

func (l *devLog) addError(kind, msg string) {
	l.errs = append(l.errs, devError{Time: time.Now().UTC(), Kind: kind, Message: msg})
	if len(l.errs) > maxErrors {
		l.errs = l.errs[len(l.errs)-maxErrors:]
	}
}

// build records a failed build whole (the terminal shows it line by line).
func (l *devLog) build(msg string) {
	if l == nil {
		return
	}
	if len(msg) > maxBuildErr {
		msg = msg[:maxBuildErr] + "\n…(cut)"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.addError("build", redact(msg))
}

func (l *devLog) tail(n int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n > len(l.lines) {
		n = len(l.lines)
	}
	return append([]string{}, l.lines[len(l.lines)-n:]...)
}

func (l *devLog) errors() []devError {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]devError{}, l.errs...)
}

// errorKind tells a line that reports a failure: a panic or an ERROR record
// of log/slog (text or JSON) is the app's; ⚠ is what the browser reported
// (CSP, a fragment answered with a whole page). The build's ✗ is recorded by
// fail, whole, not here line by line.
func errorKind(line string) string {
	switch {
	case strings.HasPrefix(line, "panic:"), strings.Contains(line, "level=ERROR"), strings.Contains(line, `"level":"ERROR"`):
		return "runtime"
	case strings.HasPrefix(line, "⚠"):
		return "browser"
	}
	return ""
}

var (
	reAuthScheme = regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]+`)
	reSecretKV   = regexp.MustCompile(`(?i)\b([A-Za-z0-9_.-]*(?:secret|token|password|passwd|api_?key|apikey|private_?key|credential)[A-Za-z0-9_.-]*)(\s*[=:]\s*)("[^"]*"|'[^']*'|\S+)`)
)

// redact blanks what looks like a credential in a log line: the value of a
// key named like a secret, and the credential after Bearer/Basic. It is a
// net, not a guarantee — an app that prints a secret under an innocent name
// still prints it; the terminal itself is never redacted.
func redact(line string) string {
	line = reAuthScheme.ReplaceAllString(line, "$1 [redacted]")
	return reSecretKV.ReplaceAllString(line, "$1$2[redacted]")
}

// startLog puts the ring next to s.Out.
func (s *Server) startLog() {
	s.log = &devLog{}
	s.Out = &tee{s.Out, s.log}
}

// tee writes to the terminal first; the ring never fails.
type tee struct {
	term io.Writer
	ring *devLog
}

func (t *tee) Write(p []byte) (int, error) {
	n, err := t.term.Write(p)
	_, _ = t.ring.Write(p)
	return n, err
}

// localOnly answers why a request may not reach the endpoint, or "" when it
// may: the peer must be this machine; the Host it asked for must be a
// loopback name, so a site that rebinds its own name to 127.0.0.1 is refused;
// and a browser's Origin, when there is one, must be a loopback origin too.
func localOnly(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return "the dev MCP answers this machine only"
	}
	if !loopbackHost(r.Host) {
		return "Host is not a loopback name"
	}
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || u.Host == "" || !loopbackHost(u.Host) {
			return "Origin is not a loopback origin"
		}
	}
	return ""
}

func loopbackHost(hostport string) bool {
	h := hostport
	if hh, _, err := net.SplitHostPort(hostport); err == nil {
		h = hh
	}
	h = strings.Trim(h, "[]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) serveMCP(w http.ResponseWriter, r *http.Request) {
	if why := localOnly(r); why != "" {
		http.Error(w, why, http.StatusForbidden)
		return
	}
	s.mcpOnce.Do(func() {
		if s.log == nil {
			s.log = &devLog{}
		}
		tools := append([]*ai.Tool{s.routesTool(), s.errorsTool(), s.logsTool()}, s.Tools...)
		s.mcp = mcp.NewServer("trilha-dev", s.Version, tools...).Handler()
	})
	w.Header().Set("Cache-Control", "no-store")
	s.mcp.ServeHTTP(w, r)
}

func (s *Server) routesTool() *ai.Tool {
	return ai.NewTool("list_routes",
		"The routes of the app trilha dev is serving, scanned from app/ now: pattern, kind, methods, source file, layouts and middlewares outermost first — the same data as the route inspector page. With path, also which route serves that path and its parameters.",
		ai.Schema(`{"type":"object","properties":{"path":{"type":"string","pattern":"^/","maxLength":2048}}}`),
		ai.Typed(func(_ context.Context, in struct {
			Path string `json:"path"`
		}) (string, error) {
			data, err := inspect(s.Root, s.Module, in.Path)
			if err != nil {
				return "", err
			}
			b, err := json.MarshalIndent(data, "", "  ")
			return string(b), err
		}))
}

func (s *Server) errorsTool() *ai.Tool {
	return ai.NewTool("get_errors",
		"What is broken in the app trilha dev is serving: build is the current build or start failure (empty when the app is running), recent the last errors, oldest first — build failures, panics and ERROR log records, and the browser's reports (CSP refusals, a fragment answered with a whole page). Secrets in them are redacted.",
		nil,
		ai.Typed(func(context.Context, struct{}) (string, error) {
			s.mu.Lock()
			build := s.buildErr
			s.mu.Unlock()
			out := struct {
				Build  string     `json:"build"`
				Recent []devError `json:"recent"`
			}{redact(build), s.log.errors()}
			b, err := json.MarshalIndent(out, "", "  ")
			return string(b), err
		}))
}

func (s *Server) logsTool() *ai.Tool {
	return ai.NewTool("get_logs",
		"The last lines trilha dev and the app printed to the terminal (rebuilds, the app's own log, browser reports), oldest first; limit is how many (default 100, at most 500). Values that look like secrets are redacted.",
		ai.Schema(`{"type":"object","properties":{"limit":{"type":"integer","minimum":1,"maximum":500}}}`),
		ai.Typed(func(_ context.Context, in struct {
			Limit int `json:"limit"`
		}) (string, error) {
			if in.Limit < 1 || in.Limit > maxLogLines {
				in.Limit = 100
			}
			lines := s.log.tail(in.Limit)
			if len(lines) == 0 {
				return "(nothing printed yet)", nil
			}
			return strings.Join(lines, "\n") + "\n", nil
		}))
}
