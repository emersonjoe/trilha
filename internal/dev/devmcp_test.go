package dev

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha/ai"
)

const devMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

func devServer() *Server {
	return &Server{
		Root:    filepath.Join("..", "..", "testdata", "apps", "full"),
		Module:  "example.com/full",
		Version: "9.9.9",
		Out:     io.Discard,
		Tools: []*ai.Tool{ai.NewTool("extra", "an extra tool from the CLI", nil, func(context.Context, json.RawMessage) (string, error) {
			return "extra answered", nil
		})},
	}
}

// call sends one 2026-07-28 tools/call to the dev server from the loopback,
// as an agent on the same machine does, and answers the tool's text.
func call(t *testing.T, s *Server, tool, args string) (string, bool) {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{` + devMeta + `,"name":"` + tool + `","arguments":` + args + `}}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:3000"+MCPPath, strings.NewReader(body))
	modernHeaders(req)
	req.RemoteAddr = "127.0.0.1:50000"
	s.serveHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d %s", tool, rec.Code, rec.Body)
	}
	var r struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || len(r.Result.Content) == 0 {
		t.Fatalf("%s: %s", tool, rec.Body)
	}
	return r.Result.Content[0].Text, r.Result.IsError
}

// The tools: the scanned routes (the same data the inspector page shows),
// the errors, the log, and whatever the CLI adds (the documentation).
func TestDevMCPTools(t *testing.T) {
	s := devServer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000"+MCPPath,
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+devMeta+`}}`))
	modernHeaders(req)
	req.RemoteAddr = "127.0.0.1:50000"
	s.serveHTTP(rec, req)
	for _, name := range []string{`"list_routes"`, `"get_errors"`, `"get_logs"`, `"extra"`} {
		if !strings.Contains(rec.Body.String(), name) {
			t.Errorf("tools/list lacks %s: %s", name, rec.Body)
		}
	}

	out, isErr := call(t, s, "list_routes", `{}`)
	if isErr {
		t.Fatal(out)
	}
	for _, want := range []string{`"/blog/{slug}"`, `"app/blog/slug_/page.go"`, `"app/admin/middleware.go"`, `"module": "example.com/full"`} {
		if !strings.Contains(out, want) {
			t.Errorf("list_routes lacks %s:\n%s", want, out)
		}
	}
	out, _ = call(t, s, "list_routes", `{"path":"/blog/hello"}`)
	if !strings.Contains(out, `"pattern": "/blog/{slug}"`) || !strings.Contains(out, `"value": "hello"`) {
		t.Errorf("list_routes with a path does not answer who serves it:\n%s", out)
	}
	if out, isErr := call(t, s, "extra", `{}`); isErr || out != "extra answered" {
		t.Errorf("extra: %s", out)
	}
}

// What the terminal showed is what get_logs answers — minus what looks like
// a secret — and get_errors keeps the build failure, the runtime panic and the
// browser's warnings apart from the noise.
func TestDevMCPLogsAndErrors(t *testing.T) {
	s := devServer()
	var term bytes.Buffer
	s.Out = &term
	s.startLog()
	io.WriteString(s.Out, "→ http://localhost:3000\n✓ pronto (120ms)\n")
	io.WriteString(s.Out, "time=x level=INFO msg=hello TRILHA_SECRET=c2VjcmV0LXZhbHVl api_key: sk-live-123 Authorization: Bearer abc.def\n")
	io.WriteString(s.Out, "time=x level=ERROR msg=\"db down\"\npanic: runtime error: index out of range\n⚠ CSP refused img-src: http://x\n")
	s.fail("./app/page.go:3:1: syntax error: unexpected }")
	io.WriteString(s.Out, "a line still being written") // no newline: not a line yet

	if !strings.Contains(term.String(), "c2VjcmV0LXZhbHVl") {
		t.Fatal("the terminal is not redacted: only what leaves through MCP is")
	}
	logs, _ := call(t, s, "get_logs", `{"limit":50}`)
	for _, secret := range []string{"c2VjcmV0LXZhbHVl", "sk-live-123", "abc.def"} {
		if strings.Contains(logs, secret) {
			t.Errorf("get_logs leaked %q:\n%s", secret, logs)
		}
	}
	for _, want := range []string{"✓ pronto", "level=ERROR", "TRILHA_SECRET=[redacted]", "Bearer [redacted]", "syntax error"} {
		if !strings.Contains(logs, want) {
			t.Errorf("get_logs lacks %q:\n%s", want, logs)
		}
	}
	if strings.Contains(logs, "still being written") {
		t.Errorf("an unfinished line was answered:\n%s", logs)
	}
	last, _ := call(t, s, "get_logs", `{"limit":1}`)
	if strings.Count(last, "\n") > 1 {
		t.Errorf("limit 1 answered:\n%s", last)
	}

	errs, _ := call(t, s, "get_errors", `{}`)
	var got struct {
		Build  string `json:"build"`
		Recent []struct {
			Kind    string `json:"kind"`
			Message string `json:"message"`
		} `json:"recent"`
	}
	if err := json.Unmarshal([]byte(errs), &got); err != nil {
		t.Fatalf("get_errors is not JSON: %s", errs)
	}
	if !strings.Contains(got.Build, "syntax error") {
		t.Errorf("build = %q", got.Build)
	}
	kinds := map[string]bool{}
	for _, e := range got.Recent {
		kinds[e.Kind] = true
		if strings.Contains(e.Message, "level=INFO") || strings.Contains(e.Message, "pronto") {
			t.Errorf("not an error: %q", e.Message)
		}
	}
	for _, k := range []string{"build", "runtime", "browser"} {
		if !kinds[k] {
			t.Errorf("no %s error in %s", k, errs)
		}
	}
}

// The endpoint answers the machine it runs on and nothing else: not another
// address (trilha dev may listen on 0.0.0.0 in a container), not a page on
// another site that points the browser at localhost (DNS rebinding, or a
// plain cross-origin POST).
func TestDevMCPOnlyFromThisMachine(t *testing.T) {
	s := devServer()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{` + devMeta + `,"name":"get_logs"}}`
	for _, c := range []struct {
		why, remote, url, origin string
		want                     int
	}{
		{"another machine", "192.0.2.7:50000", "http://localhost:3000", "", http.StatusForbidden},
		{"a name that resolves here by rebinding", "127.0.0.1:50000", "http://evil.example:3000", "", http.StatusForbidden},
		{"a page on another site", "127.0.0.1:50000", "http://localhost:3000", "https://evil.example", http.StatusForbidden},
		{"a sandboxed page", "127.0.0.1:50000", "http://localhost:3000", "null", http.StatusForbidden},
		{"the agent, IPv4", "127.0.0.1:50000", "http://127.0.0.1:3000", "", http.StatusOK},
		{"the agent, IPv6", "[::1]:50000", "http://[::1]:3000", "", http.StatusOK},
		{"the app's own page", "127.0.0.1:50000", "http://localhost:3000", "http://localhost:3000", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, c.url+MCPPath, strings.NewReader(body))
		modernHeaders(req)
		req.RemoteAddr = c.remote
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		s.serveHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: status %d, want %d (%s)", c.why, rec.Code, c.want, rec.Body)
		}
	}
}

func TestRedact(t *testing.T) {
	for in, want := range map[string]string{
		"DATABASE_PASSWORD=hunter2 next":    "DATABASE_PASSWORD=[redacted] next",
		`token: "a b c"`:                    `token: [redacted]`,
		"Authorization: Basic dXNlcjpwYXNz": "Authorization: Basic [redacted]",
		"GET /api/posts 200 3ms":            "GET /api/posts 200 3ms",
		"the key is in the docs":            "the key is in the docs",
	} {
		if got := redact(in); got != want {
			t.Errorf("redact(%q) = %q, want %q", in, got, want)
		}
	}
}

// modernHeaders mirrors the body into the headers MCP 2026-07-28 requires over
// HTTP: the revision, the method and, for tools/call, the tool name.
func modernHeaders(req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	req.Body = io.NopCloser(bytes.NewReader(b))
	var m struct {
		Method string
		Params struct{ Name string }
	}
	_ = json.Unmarshal(b, &m)
	req.Header.Set("MCP-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", m.Method)
	if m.Params.Name != "" {
		req.Header.Set("Mcp-Name", m.Params.Name)
	}
}
