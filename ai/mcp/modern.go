package mcp

// The 2026-07-28 ("modern") revision, served next to the initialize-based
// ones. Sections cited are those of
// https://modelcontextprotocol.io/specification/2026-07-28.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/emersonjoe/trilha/ai"
)

const (
	metaVersion = "io.modelcontextprotocol/protocolVersion"
	metaCaps    = "io.modelcontextprotocol/clientCapabilities"
	metaServer  = "io.modelcontextprotocol/serverInfo"

	// cacheTTLms is the caching hint of server/discover, and of tools/list
	// when every caller sees the same tools (server/utilities/caching:
	// MUST, >= 0). The table is fixed once built, so an hour is safe.
	cacheTTLms = 3600000
)

var (
	// legacyVersions are negotiated through initialize, newest first. The
	// three share the initialize/tools surface this server offers.
	legacyVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26"}
	// modernVersions are served without initialize: each request carries
	// its version and the client's capabilities in _meta.
	modernVersions = []string{"2026-07-28"}
)

// SupportedVersions answers the MCP revisions the Server speaks, newest
// first: 2026-07-28, served statelessly with the version in each request's
// _meta, then the revisions negotiated through initialize. A fresh slice
// every call.
func SupportedVersions() []string {
	return append(append([]string{}, modernVersions...), legacyVersions...)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// negotiate follows the initialize lifecycle of the legacy revisions: the
// requested version when supported, otherwise the latest legacy one.
func negotiate(requested string) string {
	if contains(legacyVersions, requested) {
		return requested
	}
	return legacyVersions[0]
}

// metaOf reads params._meta; ok is false when params is not an object.
func metaOf(params json.RawMessage) (map[string]json.RawMessage, bool) {
	var p struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	if len(bytes.TrimSpace(params)) == 0 {
		return nil, true
	}
	if json.Unmarshal(params, &p) != nil {
		return nil, false
	}
	return p.Meta, true
}

// isModern tells a request of the new era (basic/versioning, "A dual-era
// server selects its behavior from how the client opens"): server/discover,
// which only exists there; a request whose _meta carries a per-request
// protocol field; or, on HTTP, a MCP-Protocol-Version header naming a modern
// revision.
func isModern(req request, h http.Header) bool {
	if req.Method == "server/discover" {
		return true
	}
	if h != nil && contains(modernVersions, h.Get("MCP-Protocol-Version")) {
		return true
	}
	meta, _ := metaOf(req.Params)
	_, v := meta[metaVersion]
	_, c := meta[metaCaps]
	return v || c
}

// modernError is a JSON-RPC error the modern path answers.
type modernError struct {
	code int
	msg  string
	data any
}

// handleModern answers one request of the new era. h is the HTTP request's
// header, nil on stdio, where nothing is mirrored into headers.
func (s *Server) handleModern(ctx context.Context, req request, h http.Header) ([]byte, int) {
	fail := func(e modernError) ([]byte, int) {
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: e.code, Message: e.msg, Data: e.data}}), e.code
	}
	meta, ok := metaOf(req.Params)
	if !ok || meta[metaVersion] == nil {
		return fail(modernError{code: codeInvalidParams, msg: "invalid params: _meta must carry " + metaVersion})
	}
	var version string
	if json.Unmarshal(meta[metaVersion], &version) != nil || version == "" {
		return fail(modernError{code: codeInvalidParams, msg: "invalid params: " + metaVersion + " must be a string"})
	}
	if h != nil {
		if e := s.checkHeaders(ctx, req, version, h); e != nil {
			return fail(*e)
		}
	}
	if !contains(modernVersions, version) {
		if contains(legacyVersions, version) {
			// Answering -32022 with this same version in "supported" would
			// send the client round in circles: it is reached through
			// initialize, not per request.
			return fail(modernError{code: codeInvalidParams, msg: "invalid params: protocol version " + version + " is negotiated with initialize, not per request"})
		}
		return fail(modernError{code: codeUnsupportedVersion, msg: "Unsupported protocol version", data: map[string]any{
			"supported": SupportedVersions(),
			"requested": version,
		}})
	}
	if caps := bytes.TrimSpace(meta[metaCaps]); len(caps) == 0 || caps[0] != '{' {
		return fail(modernError{code: codeInvalidParams, msg: "invalid params: _meta must carry " + metaCaps + " (an object)"})
	}
	reply := func(result map[string]any) ([]byte, int) {
		result["resultType"] = "complete"
		result["_meta"] = map[string]any{metaServer: info{s.name, s.version}}
		b, err := json.Marshal(result)
		if err != nil {
			return fail(modernError{code: codeInternal, msg: err.Error()})
		}
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Result: b}), 0
	}
	switch req.Method {
	case "server/discover":
		return reply(map[string]any{
			"supportedVersions": SupportedVersions(),
			"capabilities":      map[string]any{"tools": map[string]any{}},
			"ttlMs":             cacheTTLms,
			"cacheScope":        "public",
		})
	case "tools/list":
		// A server built over the app's routes shows each caller the tools
		// its own authorization reaches, so the list is private and stale at
		// once: a role taken away must not survive in a cache.
		ttl, scope := cacheTTLms, "public"
		if s.visible != nil {
			ttl, scope = 0, "private"
		}
		return reply(map[string]any{"tools": s.toolInfos(ctx), "ttlMs": ttl, "cacheScope": scope})
	case "tools/call":
		t, args, e := s.callTarget(ctx, req.Params)
		if e != nil {
			return fail(*e)
		}
		out, err := safeCall(ctx, t, args)
		if err != nil {
			return reply(map[string]any{"content": []Content{{Type: "text", Text: err.Error()}}, "isError": true})
		}
		return reply(map[string]any{"content": []Content{{Type: "text", Text: out}}, "isError": false})
	default:
		// ping and logging/setLevel are gone in 2026-07-28 (changelog, major
		// 5), and initialize belongs to the legacy era; resources, prompts
		// and subscriptions are not offered.
		return fail(modernError{code: codeMethodNotFound, msg: "method not found: " + req.Method})
	}
}

// callTarget validates a tools/call and finds the tool the caller may run.
func (s *Server) callTarget(ctx context.Context, params json.RawMessage) (*ai.Tool, json.RawMessage, *modernError) {
	var c struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if json.Unmarshal(params, &c) != nil {
		return nil, nil, &modernError{code: codeInvalidParams, msg: "invalid params for tools/call"}
	}
	if c.Name == "" {
		return nil, nil, &modernError{code: codeInvalidParams, msg: "invalid params for tools/call: 'name' is required"}
	}
	args := bytes.TrimSpace(c.Arguments)
	if len(args) == 0 || string(args) == "null" {
		args = []byte("{}")
	}
	if args[0] != '{' {
		return nil, nil, &modernError{code: codeInvalidParams, msg: "invalid params for tools/call: 'arguments' must be an object"}
	}
	t, ok := s.byName[c.Name]
	if !ok || (s.visible != nil && !s.visible(ctx, t)) {
		return nil, nil, &modernError{code: codeInvalidParams, msg: "unknown tool: " + c.Name}
	}
	return t, args, nil
}

// checkHeaders is Server Validation of the Streamable HTTP binding: the
// headers an intermediary may route on must say what the body says, or the
// request is refused with HeaderMismatch (-32020) before anything runs.
func (s *Server) checkHeaders(ctx context.Context, req request, version string, h http.Header) *modernError {
	mismatch := func(msg string) *modernError {
		return &modernError{code: codeHeaderMismatch, msg: "Header mismatch: " + msg}
	}
	switch pv := h.Get("MCP-Protocol-Version"); {
	case pv == "":
		return mismatch("MCP-Protocol-Version header is required")
	case pv != version:
		return mismatch("MCP-Protocol-Version header value '" + pv + "' does not match body value '" + version + "'")
	}
	switch m := h.Get("Mcp-Method"); {
	case m == "":
		return mismatch("Mcp-Method header is required")
	case m != req.Method:
		return mismatch("Mcp-Method header value '" + m + "' does not match body value '" + req.Method + "'")
	}
	if req.Method != "tools/call" {
		return nil
	}
	var c struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	_ = json.Unmarshal(req.Params, &c)
	raw := h.Get("Mcp-Name")
	if raw == "" {
		return mismatch("Mcp-Name header is required for tools/call")
	}
	name, ok := decodeHeaderValue(raw)
	if !ok {
		return mismatch("Mcp-Name header value is not valid")
	}
	if name != c.Name {
		return mismatch("Mcp-Name header value '" + name + "' does not match body value '" + c.Name + "'")
	}
	// Parameters the tool mirrors into headers (x-mcp-header) are checked
	// against the arguments too. An unknown or hidden tool has none to
	// check, and the call itself says it is unknown.
	t, ok := s.byName[c.Name]
	if !ok || (s.visible != nil && !s.visible(ctx, t)) {
		return nil
	}
	var args map[string]any
	if d := json.NewDecoder(bytes.NewReader(c.Arguments)); len(bytes.TrimSpace(c.Arguments)) > 0 {
		d.UseNumber()
		_ = d.Decode(&args)
	}
	for _, p := range headerParams(t.Parameters) {
		want, present := valueAt(args, p.path)
		got, sent := h[http.CanonicalHeaderKey("Mcp-Param-"+p.header)]
		if !present || want == nil {
			continue // the client omits it, and the server must not expect it
		}
		if !sent || len(got) != 1 {
			return mismatch("Mcp-Param-" + p.header + " header is required")
		}
		v, ok := decodeHeaderValue(got[0])
		if !ok {
			return mismatch("Mcp-Param-" + p.header + " header value is not valid")
		}
		if !sameParam(v, want) {
			return mismatch("Mcp-Param-" + p.header + " header value does not match the arguments")
		}
	}
	return nil
}

// decodeHeaderValue undoes the Base64 sentinel of Value Encoding and refuses
// a plain value outside visible ASCII, space and tab.
func decodeHeaderValue(v string) (string, bool) {
	if strings.HasPrefix(v, "=?base64?") && strings.HasSuffix(v, "?=") && len(v) >= len("=?base64??=") {
		b, err := base64.StdEncoding.DecodeString(v[len("=?base64?") : len(v)-len("?=")])
		if err != nil {
			return "", false
		}
		return string(b), true
	}
	for i := 0; i < len(v); i++ {
		if c := v[i]; c != '\t' && (c < 0x20 || c > 0x7e) {
			return "", false
		}
	}
	return v, true
}

// sameParam compares a decoded header with the argument it mirrors: strings
// as they are, booleans lowercase, integers numerically.
func sameParam(header string, want any) bool {
	switch w := want.(type) {
	case string:
		return header == w
	case bool:
		return header == strconv.FormatBool(w)
	case json.Number:
		hf, err1 := strconv.ParseFloat(header, 64)
		wf, err2 := w.Float64()
		return err1 == nil && err2 == nil && hf == wf && !math.IsInf(hf, 0)
	}
	return false
}

type headerParam struct {
	header string
	path   []string
}

// headerParams lists the x-mcp-header annotations reachable from the schema
// root through "properties" keys only, which is where the binding allows
// them.
func headerParams(schema json.RawMessage) []headerParam {
	var root map[string]any
	if json.Unmarshal(schema, &root) != nil {
		return nil
	}
	var out []headerParam
	var walk func(node map[string]any, path []string)
	walk = func(node map[string]any, path []string) {
		props, _ := node["properties"].(map[string]any)
		for name, p := range props {
			child, ok := p.(map[string]any)
			if !ok {
				continue
			}
			at := append(append([]string{}, path...), name)
			if hn, ok := child["x-mcp-header"].(string); ok && hn != "" {
				out = append(out, headerParam{header: hn, path: at})
			}
			walk(child, at)
		}
	}
	walk(root, nil)
	return out
}

// valueAt reads the argument at a chain of property names.
func valueAt(args map[string]any, path []string) (any, bool) {
	var cur any = args
	for _, k := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = m[k]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// statusFor is the HTTP status of a modern reply: the binding wants 400 for
// a malformed request, a header mismatch, a missing capability or an
// unsupported version, and 404 for an unknown method, so that a dual-era
// client can tell a modern server from a legacy one by the body it reads.
func statusFor(code int) int {
	switch code {
	case 0:
		return http.StatusOK
	case codeMethodNotFound:
		return http.StatusNotFound
	case codeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusBadRequest
	}
}
