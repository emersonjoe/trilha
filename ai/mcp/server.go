package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/ai"
)

// Server exposes ai.Tools over MCP.
type Server struct {
	name, version string
	tools         []*ai.Tool
	byName        map[string]*ai.Tool
	mu            sync.Mutex
	sessions      map[string]time.Time
	// SessionTTL expires idle HTTP sessions (default 1h).
	SessionTTL time.Duration
	// AllowedOrigins are other origins whose pages may call this server over
	// HTTP, whole and exact: "https://app.example.com". A request without
	// Origin (every MCP host) and one from the app's own host always pass, and
	// so does an origin that Config.CORS names; any other gets 403, in every
	// revision. "*" turns the check off.
	AllowedOrigins []string
	// visible, when set, decides per call which tools this caller sees; a
	// tool it hides cannot be called either. FromRoutes uses it to ask the
	// route's chain.
	visible func(ctx context.Context, t *ai.Tool) bool
	// build, when set, fills the tool table on the first message instead of
	// at construction. FromRoutes needs it: app.Setup runs before the routes
	// are registered, and the routes are what the tools are made of.
	build func() []*ai.Tool
	built sync.Once
}

// NewServer creates a server publishing the given tools.
func NewServer(name, version string, tools ...*ai.Tool) *Server {
	s := &Server{name: name, version: version, byName: map[string]*ai.Tool{}, sessions: map[string]time.Time{}, SessionTTL: time.Hour}
	for _, t := range tools {
		s.tools = append(s.tools, t)
		s.byName[t.Name] = t
	}
	return s
}

// handle processes one JSON-RPC message; nil means no reply (notification).
func (s *Server) handle(ctx context.Context, msg []byte) []byte {
	out, _ := s.dispatch(ctx, msg, nil)
	return out
}

// dispatch answers one message and the JSON-RPC error code of the answer (0
// for a result). h is the HTTP request's header, nil on stdio. A request of
// the 2026-07-28 era is served statelessly; anything else keeps the
// initialize-based semantics, byte for byte.
func (s *Server) dispatch(ctx context.Context, msg []byte, h http.Header) ([]byte, int) {
	s.built.Do(func() {
		if s.build == nil {
			return
		}
		for _, t := range s.build() {
			s.tools = append(s.tools, t)
			s.byName[t.Name] = t
		}
	})
	var req request
	if err := json.Unmarshal(msg, &req); err != nil {
		return mustJSON(response{JSONRPC: "2.0", Error: &rpcError{Code: codeParse, Message: "parse error"}}), codeParse
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: codeInvalidRequest, Message: "invalid request"}}), codeInvalidRequest
	}
	if len(req.ID) == 0 {
		return nil, 0
	}
	if isModern(req, h) {
		return s.handleModern(ctx, req, h)
	}
	reply := func(result any) ([]byte, int) {
		b, err := json.Marshal(result)
		if err != nil {
			return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: codeInternal, Message: err.Error()}}), codeInternal
		}
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Result: b}), 0
	}
	fail := func(code int, msg string) ([]byte, int) {
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: code, Message: msg}}), code
	}
	switch req.Method {
	case "initialize":
		var p initializeParams
		_ = json.Unmarshal(req.Params, &p)
		return reply(initializeResult{ProtocolVersion: negotiate(p.ProtocolVersion), Capabilities: map[string]any{"tools": map[string]any{"listChanged": false}}, ServerInfo: info{s.name, s.version}})
	case "ping":
		return reply(map[string]any{})
	case "tools/list":
		return reply(map[string]any{"tools": s.toolInfos(ctx)})
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return fail(codeInvalidParams, "invalid params")
		}
		t, ok := s.byName[p.Name]
		if !ok || (s.visible != nil && !s.visible(ctx, t)) {
			return fail(codeInvalidParams, "unknown tool: "+p.Name)
		}
		if len(p.Arguments) == 0 {
			p.Arguments = json.RawMessage("{}")
		}
		out, err := safeCall(ctx, t, p.Arguments)
		if err != nil {
			return reply(CallResult{Content: []Content{{Type: "text", Text: err.Error()}}, IsError: true})
		}
		return reply(CallResult{Content: []Content{{Type: "text", Text: out}}})
	default:
		return fail(codeMethodNotFound, "method not found: "+req.Method)
	}
}

// toolInfos lists the tools this caller sees, in the order they were given.
func (s *Server) toolInfos(ctx context.Context) []ToolInfo {
	infos := make([]ToolInfo, 0, len(s.tools))
	for _, t := range s.tools {
		if s.visible != nil && !s.visible(ctx, t) {
			continue
		}
		schema := t.Parameters
		if len(schema) == 0 {
			schema = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		infos = append(infos, ToolInfo{Name: t.Name, Description: t.Description, InputSchema: schema})
	}
	return infos
}

func safeCall(ctx context.Context, t *ai.Tool, args json.RawMessage) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tool %s panicked: %v", t.Name, r)
		}
	}()
	if t.Func == nil {
		return "", errors.New("tool has no implementation")
	}
	return t.Func(ctx, args)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// ServeStdio runs the server over a reader/writer pair until EOF or ctx end.
// Typical use: s.ServeStdio(ctx, os.Stdin, os.Stdout).
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	t := Pipe(r, w, nil)
	for {
		msg, err := t.Recv(ctx)
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
				return nil
			}
			return err
		}
		if out := s.handle(ctx, msg); out != nil {
			if err := t.Send(ctx, out); err != nil {
				return err
			}
		}
	}
}

// ServeHTTP handles one Streamable HTTP request from a Trilha route:
//
//	func POST(c *trilha.Ctx) error { return server.ServeHTTP(c) }
func (s *Server) ServeHTTP(c *trilha.Ctx) error {
	return s.serve(c.Context(), c.Writer(), c.Request())
}

// Handler adapts the server to net/http for use outside Trilha.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = s.serve(r.Context(), w, r)
	})
}

func (s *Server) serve(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return nil
	}
	// Every revision since 2025-03-26 says it: the server MUST validate Origin
	// and answer 403 (#332). Before reading the body, and before a session.
	if !s.originAllowed(w, r) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, err := w.Write(mustJSON(response{JSONRPC: "2.0", Error: &rpcError{Code: codeInvalidRequest, Message: "origin not allowed"}}))
		return err
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return nil
	}
	var probe request
	_ = json.Unmarshal(body, &probe)
	// The request travels with the call so a tool built over the app's own
	// routes can act in the caller's name.
	ctx = context.WithValue(ctx, callerKey{}, r)
	if isModern(probe, r.Header) {
		// 2026-07-28 has no sessions: an Mcp-Session-Id is ignored, none is
		// minted, and every request stands on its own.
		out, code := s.dispatch(ctx, body, r.Header)
		if out == nil {
			w.WriteHeader(http.StatusAccepted)
			return nil
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusFor(code))
		_, err = w.Write(out)
		return err
	}
	sid := r.Header.Get("Mcp-Session-Id")
	switch {
	case probe.Method == "initialize":
		w.Header().Set("Mcp-Session-Id", s.newSession())
	case sid == "" || !s.validSession(sid):
		http.Error(w, "missing or expired Mcp-Session-Id; send initialize first", http.StatusNotFound)
		return nil
	}
	// From 2025-06-18 the client repeats the negotiated revision in a
	// header, and one the server does not speak is a 400.
	if pv := r.Header.Get("MCP-Protocol-Version"); pv != "" && !contains(legacyVersions, pv) {
		http.Error(w, "unsupported MCP-Protocol-Version: "+pv, http.StatusBadRequest)
		return nil
	}
	out, _ := s.dispatch(ctx, body, nil)
	if out == nil {
		w.WriteHeader(http.StatusAccepted)
		return nil
	}
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(out)
	return err
}

func (s *Server) newSession() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	id := hex.EncodeToString(b[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, t := range s.sessions {
		if now.Sub(t) > s.SessionTTL {
			delete(s.sessions, k)
		}
	}
	s.sessions[id] = now
	return id
}

func (s *Server) validSession(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.sessions[id]
	if !ok || time.Since(t) > s.SessionTTL {
		delete(s.sessions, id)
		return false
	}
	s.sessions[id] = time.Now()
	return true
}

// originAllowed accepts a request without Origin (MCP hosts are not browsers),
// one whose Origin names the host it was sent to, one from AllowedOrigins, and
// one the app's CORS policy already named in the response. A CORS "*" names
// nobody and does not count. It is not what stops DNS rebinding, where Origin
// and Host are both the attacker's name: Config.AllowedHosts is.
func (s *Server) originAllowed(w http.ResponseWriter, r *http.Request) bool {
	all := r.Header.Values("Origin")
	if len(all) == 0 {
		return true
	}
	o := all[0]
	for _, a := range s.AllowedOrigins {
		if a == "*" || a == o {
			return true
		}
	}
	if len(all) > 1 || o == "" {
		return false
	}
	if o != "null" && w.Header().Get("Access-Control-Allow-Origin") == o {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}
