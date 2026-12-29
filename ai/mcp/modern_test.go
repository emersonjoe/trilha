package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/ai"
)

// modernMeta is the per-request _meta of a 2026-07-28 client, as in the
// official examples.
const modernMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"ExampleClient","version":"1.0.0"},"io.modelcontextprotocol/clientCapabilities":{}}`

// rpcReply is a JSON-RPC answer read back in a test.
type rpcReply struct {
	ID     json.RawMessage `json:"id"`
	Result map[string]any  `json:"result"`
	Error  *struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	} `json:"error"`
}

func decodeReply(t *testing.T, b []byte) rpcReply {
	t.Helper()
	var r rpcReply
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("not JSON-RPC: %s", b)
	}
	return r
}

// Each legacy revision asked for in initialize is the one answered; one the
// server does not know gets the newest legacy revision (lifecycle,
// identical in the three).
func TestInitializeNegotiatesEachLegacyRevision(t *testing.T) {
	s := testServer()
	for asked, want := range map[string]string{
		"2025-03-26": "2025-03-26",
		"2025-06-18": "2025-06-18",
		"2025-11-25": "2025-11-25",
		"2024-11-05": "2025-11-25",
		"1900-01-01": "2025-11-25",
		"":           "2025-11-25",
		// initialize does not reach the modern era: asking for it there
		// is answered with what initialize speaks.
		"2026-07-28": "2025-11-25",
	} {
		msg := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + asked + `","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`
		r := decodeReply(t, s.handle(context.Background(), []byte(msg)))
		if r.Error != nil || r.Result["protocolVersion"] != want {
			t.Errorf("initialize %q: got %+v %+v, want %s", asked, r.Result, r.Error, want)
		}
	}
	if got := SupportedVersions(); !reflect.DeepEqual(got, []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26"}) {
		t.Fatalf("SupportedVersions() = %v", got)
	}
	SupportedVersions()[0] = "x"
	if SupportedVersions()[0] != "2026-07-28" {
		t.Fatal("SupportedVersions hands out its own slice")
	}
}

// The legacy answers stay byte for byte what 0.168.2 answered to a
// 2025-03-26 client: initialize, tools/list, tools/call and ping.
func TestLegacyAnswersAreUnchanged(t *testing.T) {
	s := testServer()
	ctx := context.Background()
	for _, c := range []struct{ in, want string }{
		{`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"trilha","version":"0.1"}}}`,
			`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26","capabilities":{"tools":{"listChanged":false}},"serverInfo":{"name":"teste","version":"1.0"}}}`},
		{`{"jsonrpc":"2.0","id":2,"method":"ping"}`, `{"jsonrpc":"2.0","id":2,"result":{}}`},
		{`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"soma","arguments":{"a":1,"b":2}}}`,
			`{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"3"}]}}`},
		{`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"falha"}}`,
			`{"jsonrpc":"2.0","id":4,"result":{"content":[{"type":"text","text":"deu ruim"}],"isError":true}}`},
		{`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nada"}}`,
			`{"jsonrpc":"2.0","id":5,"error":{"code":-32602,"message":"unknown tool: nada"}}`},
		{`{"jsonrpc":"2.0","id":6,"method":"server/list"}`,
			`{"jsonrpc":"2.0","id":6,"error":{"code":-32601,"message":"method not found: server/list"}}`},
	} {
		if got := string(s.handle(ctx, []byte(c.in))); got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.in, got, c.want)
		}
	}
	list := decodeReply(t, s.handle(ctx, []byte(`{"jsonrpc":"2.0","id":7,"method":"tools/list"}`)))
	if _, has := list.Result["resultType"]; has || len(list.Result) != 1 {
		t.Fatalf("legacy tools/list gained fields: %+v", list.Result)
	}
}

// A 2026-07-28 client on stdio discovers, lists and calls without
// initialize, and every result says resultType and who answered.
func TestModernStdioWithoutInitialize(t *testing.T) {
	s := testServer()
	ctx := context.Background()

	d := decodeReply(t, s.handle(ctx, []byte(`{"jsonrpc":"2.0","id":"discover-1","method":"server/discover","params":{`+modernMeta+`}}`)))
	if d.Error != nil || string(d.ID) != `"discover-1"` {
		t.Fatalf("%+v", d)
	}
	if d.Result["resultType"] != "complete" || d.Result["cacheScope"] != "public" || d.Result["ttlMs"].(float64) <= 0 {
		t.Fatalf("discover: %+v", d.Result)
	}
	if v := d.Result["supportedVersions"].([]any); len(v) != 4 || v[0] != "2026-07-28" {
		t.Fatalf("supportedVersions: %v", v)
	}
	if _, ok := d.Result["capabilities"].(map[string]any)["tools"]; !ok {
		t.Fatalf("capabilities: %+v", d.Result["capabilities"])
	}
	who := d.Result["_meta"].(map[string]any)[metaServer].(map[string]any)
	if who["name"] != "teste" || who["version"] != "1.0" {
		t.Fatalf("serverInfo: %+v", who)
	}

	l := decodeReply(t, s.handle(ctx, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{`+modernMeta+`}}`)))
	tools := l.Result["tools"].([]any)
	if l.Result["resultType"] != "complete" || len(tools) != 3 || tools[0].(map[string]any)["name"] != "soma" {
		t.Fatalf("tools/list: %+v", l.Result)
	}
	if l.Result["cacheScope"] != "public" || l.Result["ttlMs"].(float64) != cacheTTLms {
		t.Fatalf("a fixed tool table is public and cacheable: %+v", l.Result)
	}

	c := decodeReply(t, s.handle(ctx, []byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"soma","arguments":{"a":2,"b":3},`+modernMeta+`}}`)))
	if c.Result["resultType"] != "complete" || c.Result["isError"] != false || c.Result["content"].([]any)[0].(map[string]any)["text"] != "5" {
		t.Fatalf("tools/call: %+v %+v", c.Result, c.Error)
	}
	f := decodeReply(t, s.handle(ctx, []byte(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"panica",`+modernMeta+`}}`)))
	if f.Result["isError"] != true || !strings.Contains(f.Result["content"].([]any)[0].(map[string]any)["text"].(string), "panicked") {
		t.Fatalf("a failing tool is a result with isError: %+v", f.Result)
	}
	// Notifications, such as a cancellation, get no answer.
	if out := s.handle(ctx, []byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":3,`+modernMeta+`}}`)); out != nil {
		t.Fatalf("notification answered: %s", out)
	}
}

// What a modern request gets wrong is refused before any tool runs, with the
// codes of basic/index and basic/versioning.
func TestModernRefusals(t *testing.T) {
	ran := false
	spy := ai.NewTool("spy", "", nil, func(context.Context, json.RawMessage) (string, error) { ran = true; return "", nil })
	s := NewServer("teste", "1.0", spy)
	ctx := context.Background()
	meta := func(version, caps string) string {
		m := `"_meta":{"io.modelcontextprotocol/protocolVersion":` + version
		if caps != "" {
			m += `,"io.modelcontextprotocol/clientCapabilities":` + caps
		}
		return m + "}"
	}
	cases := []struct {
		name, msg string
		code      int
	}{
		{"version missing, capabilities present", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy","_meta":{"io.modelcontextprotocol/clientCapabilities":{}}}}`, codeInvalidParams},
		{"version not a string", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy",` + meta(`7`, `{}`) + `}}`, codeInvalidParams},
		{"capabilities missing", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy",` + meta(`"2026-07-28"`, "") + `}}`, codeInvalidParams},
		{"capabilities not an object", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy",` + meta(`"2026-07-28"`, `[]`) + `}}`, codeInvalidParams},
		{"legacy revision per request", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy",` + meta(`"2025-11-25"`, `{}`) + `}}`, codeInvalidParams},
		{"unknown revision", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy",` + meta(`"1900-01-01"`, `{}`) + `}}`, codeUnsupportedVersion},
		{"discover without _meta", `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`, codeInvalidParams},
		{"arguments not an object", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spy","arguments":[1],` + meta(`"2026-07-28"`, `{}`) + `}}`, codeInvalidParams},
		{"name missing", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{` + meta(`"2026-07-28"`, `{}`) + `}}`, codeInvalidParams},
		{"unknown tool", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"nada",` + meta(`"2026-07-28"`, `{}`) + `}}`, codeInvalidParams},
		{"ping is gone", `{"jsonrpc":"2.0","id":1,"method":"ping","params":{` + meta(`"2026-07-28"`, `{}`) + `}}`, codeMethodNotFound},
		{"initialize is the other era", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{` + meta(`"2026-07-28"`, `{}`) + `}}`, codeMethodNotFound},
	}
	for _, c := range cases {
		r := decodeReply(t, s.handle(ctx, []byte(c.msg)))
		if r.Error == nil || r.Error.Code != c.code {
			t.Errorf("%s: want %d, got %+v", c.name, c.code, r.Error)
		}
	}
	if ran {
		t.Fatal("a refused request ran the tool")
	}
	// UnsupportedProtocolVersionError says what the server speaks and what
	// was asked, as in the specification's own example.
	r := decodeReply(t, s.handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+meta(`"1900-01-01"`, `{}`)+`}}`)))
	if r.Error.Message != "Unsupported protocol version" || r.Error.Data["requested"] != "1900-01-01" || len(r.Error.Data["supported"].([]any)) != 4 {
		t.Fatalf("%+v", r.Error)
	}
}

// post sends one modern request over Streamable HTTP with the standard
// headers; edit changes them before the request leaves.
func post(t *testing.T, h http.Handler, body string, edit func(http.Header)) (*httptest.ResponseRecorder, rpcReply) {
	t.Helper()
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	var probe request
	_ = json.Unmarshal([]byte(body), &probe)
	req.Header.Set("MCP-Protocol-Version", "2026-07-28")
	req.Header.Set("Mcp-Method", probe.Method)
	var p struct{ Name string }
	_ = json.Unmarshal(probe.Params, &p)
	if p.Name != "" {
		req.Header.Set("Mcp-Name", p.Name)
	}
	if edit != nil {
		edit(req.Header)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var r rpcReply
	if rec.Body.Len() > 0 {
		r = decodeReply(t, rec.Body.Bytes())
	}
	return rec, r
}

// Over Streamable HTTP a modern request needs no session, gets none, and
// what the headers mirror must match the body (Server Validation).
func TestModernHTTP(t *testing.T) {
	region := ai.NewTool("regiao", "", ai.Schema(`{"type":"object","properties":{"region":{"type":"string","x-mcp-header":"Region"},"opts":{"type":"object","properties":{"limit":{"type":"integer","x-mcp-header":"Limit"}}},"q":{"type":"string"}}}`),
		func(_ context.Context, args json.RawMessage) (string, error) { return string(args), nil })
	srv := NewServer("teste", "1.0", region)
	for _, tl := range testServer().tools {
		srv.tools, srv.byName[tl.Name] = append(srv.tools, tl), tl
	}
	h := srv.Handler()

	rec, r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"soma","arguments":{"a":1,"b":1},`+modernMeta+`}}`,
		func(h http.Header) { h.Set("Mcp-Session-Id", "abc") })
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" || r.Result["resultType"] != "complete" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Mcp-Session-Id") != "" {
		t.Fatal("2026-07-28 mints no session and echoes none")
	}
	// A name outside the header-safe set travels Base64-encoded.
	rec, _ = post(t, h, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"soma","arguments":{"a":1,"b":1},`+modernMeta+`}}`,
		func(h http.Header) { h.Set("Mcp-Name", "=?base64?c29tYQ==?=") })
	if rec.Code != 200 {
		t.Fatalf("base64 Mcp-Name: %d %s", rec.Code, rec.Body)
	}

	for _, c := range []struct {
		name   string
		body   string
		edit   func(http.Header)
		status int
		code   int
	}{
		{"protocol header missing", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + modernMeta + `}}`,
			func(h http.Header) { h.Del("MCP-Protocol-Version") }, 400, codeHeaderMismatch},
		{"protocol header differs from _meta", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`,
			nil, 400, codeHeaderMismatch},
		{"method header missing", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + modernMeta + `}}`,
			func(h http.Header) { h.Del("Mcp-Method") }, 400, codeHeaderMismatch},
		{"method header differs", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + modernMeta + `}}`,
			func(h http.Header) { h.Set("Mcp-Method", "tools/call") }, 400, codeHeaderMismatch},
		{"name header missing", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"soma",` + modernMeta + `}}`,
			func(h http.Header) { h.Del("Mcp-Name") }, 400, codeHeaderMismatch},
		{"name header differs", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"soma",` + modernMeta + `}}`,
			func(h http.Header) { h.Set("Mcp-Name", "falha") }, 400, codeHeaderMismatch},
		{"name header bad base64", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"soma",` + modernMeta + `}}`,
			func(h http.Header) { h.Set("Mcp-Name", "=?base64?***?=") }, 400, codeHeaderMismatch},
		{"mirrored parameter missing", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"regiao","arguments":{"region":"us-west1"},` + modernMeta + `}}`,
			nil, 400, codeHeaderMismatch},
		{"mirrored parameter differs", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"regiao","arguments":{"region":"us-west1"},` + modernMeta + `}}`,
			func(h http.Header) { h.Set("Mcp-Param-Region", "eu-west1") }, 400, codeHeaderMismatch},
		{"nested mirrored parameter differs", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"regiao","arguments":{"opts":{"limit":42}},` + modernMeta + `}}`,
			func(h http.Header) { h.Set("Mcp-Param-Limit", "41") }, 400, codeHeaderMismatch},
		{"unsupported revision", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`,
			func(h http.Header) { h.Set("MCP-Protocol-Version", "1900-01-01") }, 400, codeUnsupportedVersion},
		{"modern header, _meta missing", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
			nil, 400, codeInvalidParams},
		{"unknown method", `{"jsonrpc":"2.0","id":1,"method":"resources/list","params":{` + modernMeta + `}}`,
			nil, 404, codeMethodNotFound},
	} {
		rec, r := post(t, h, c.body, c.edit)
		if rec.Code != c.status || r.Error == nil || r.Error.Code != c.code {
			t.Errorf("%s: want %d/%d, got %d %s", c.name, c.status, c.code, rec.Code, rec.Body)
		}
	}

	// The mirrored parameters that match pass, integers compared as numbers.
	rec, r = post(t, h, `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"regiao","arguments":{"region":"us-west1","opts":{"limit":42},"q":"x"},`+modernMeta+`}}`,
		func(h http.Header) { h.Set("Mcp-Param-Region", "us-west1"); h.Set("Mcp-Param-Limit", "42.0") })
	if rec.Code != 200 || r.Result["isError"] != false {
		t.Fatalf("matching parameters: %d %s", rec.Code, rec.Body)
	}
	// A parameter absent from the arguments is not expected in a header.
	if rec, _ := post(t, h, `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"regiao","arguments":{"q":"x"},`+modernMeta+`}}`, nil); rec.Code != 200 {
		t.Fatalf("absent parameter: %d %s", rec.Code, rec.Body)
	}
	// A browser page on another origin is refused; the same origin and a
	// client that sends no Origin (every MCP host) are not.
	for origin, want := range map[string]int{"http://evil.example": 403, "null": 403, "http://example.com": 200, "": 200} {
		rec, _ := post(t, h, `{"jsonrpc":"2.0","id":11,"method":"tools/list","params":{`+modernMeta+`}}`, func(h http.Header) {
			if origin != "" {
				h.Set("Origin", origin)
			}
		})
		if rec.Code != want {
			t.Errorf("Origin %q: %d, want %d", origin, rec.Code, want)
		}
	}
	// GET stays 405: there is no standalone stream in either era here.
	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest("GET", "/mcp", nil))
	if get.Code != 405 {
		t.Fatal(get.Code)
	}
}

// One endpoint serves both eras at once: a legacy session keeps working
// while modern requests come and go, and a legacy client that states a
// revision the server does not speak gets the 400 of 2025-06-18.
func TestBothErasOnOneEndpoint(t *testing.T) {
	srv := testServer()
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	ctx := context.Background()
	legacy, err := Dial(ctx, HTTP(hs.URL, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()

	rec, r := post(t, srv.Handler(), `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+modernMeta+`}}`, nil)
	if rec.Code != 200 || len(r.Result["tools"].([]any)) != 3 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if res, err := legacy.CallTool(ctx, "soma", json.RawMessage(`{"a":20,"b":22}`)); err != nil || res.Text() != "42" {
		t.Fatal(err, res)
	}

	// A legacy request inside a session, with a revision header.
	init := httptest.NewRecorder()
	srv.Handler().ServeHTTP(init, httptest.NewRequest("POST", "/", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`)))
	sid := init.Header().Get("Mcp-Session-Id")
	if sid == "" || decodeReply(t, init.Body.Bytes()).Result["protocolVersion"] != "2025-06-18" {
		t.Fatalf("%s", init.Body)
	}
	for v, want := range map[string]int{"2025-06-18": 200, "2025-11-25": 200, "2024-01-01": 400} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
		req.Header.Set("Mcp-Session-Id", sid)
		req.Header.Set("MCP-Protocol-Version", v)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("legacy header %s: %d %s", v, rec.Code, rec.Body)
		}
	}
}

// The stdio loop that trilha mcp runs answers the modern probe a dual-era
// client sends first, and an initialize after it, in the same process.
func TestServeStdioBothEras(t *testing.T) {
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{` + modernMeta + `}}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}` + "\n")
	var out strings.Builder
	if err := testServer().ServeStdio(context.Background(), in, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("%q", out.String())
	}
	if d := decodeReply(t, []byte(lines[0])); d.Result["resultType"] != "complete" {
		t.Fatalf("discover: %s", lines[0])
	}
	if i := decodeReply(t, []byte(lines[1])); i.Result["protocolVersion"] != "2025-06-18" {
		t.Fatalf("initialize: %s", lines[1])
	}
}

// #332: a page on another origin is refused in every revision, before a
// session exists. What passes is what somebody named: the server's own list,
// or the app's CORS policy — and a CORS "*" names nobody.
func TestOriginInEveryRevision(t *testing.T) {
	bodies := map[string]string{
		"2025-11-25": `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
		"2025-03-26": `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		"2026-07-28": `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + modernMeta + `}}`,
	}
	const friend, evil = "https://amigo.example", "http://evil.example"
	app := func(cors trilha.CORS, origins ...string) http.Handler {
		s := NewServer("t", "1")
		s.AllowedOrigins = origins
		a := trilha.New(trilha.Config{Env: trilha.Dev, CORS: cors, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
		a.Register(trilha.Route{Pattern: "/mcp", Kind: trilha.KindAPI, Methods: map[string]trilha.HandlerFunc{"POST": s.ServeHTTP}})
		return a.Handler()
	}
	for _, c := range []struct {
		name string
		h    http.Handler
		want map[string]int
	}{
		{"alone", app(trilha.CORS{}), map[string]int{"": 200, "http://example.com": 200, friend: 403, evil: 403, "null": 403}},
		{"list", app(trilha.CORS{}, friend), map[string]int{"": 200, friend: 200, friend + ".evil.example": 403, evil: 403, "null": 403}},
		{"cors", app(trilha.CORS{Origins: []string{friend}}), map[string]int{friend: 200, evil: 403, "null": 403}},
		{"cors any", app(trilha.CORS{Origins: []string{"*"}}), map[string]int{"": 200, friend: 403}},
		{"off", app(trilha.CORS{}, "*"), map[string]int{evil: 200, "null": 200}},
	} {
		for rev, body := range bodies {
			for origin, want := range c.want {
				rec, _ := post(t, c.h, body, func(h http.Header) {
					if rev != "2026-07-28" {
						h.Del("MCP-Protocol-Version")
					}
					if origin != "" {
						h.Set("Origin", origin)
					}
				})
				if rec.Code != want {
					t.Errorf("%s, %s, Origin %q: %d, want %d: %s", c.name, rev, origin, rec.Code, want, rec.Body)
				}
				if rec.Code == 403 && rec.Header().Get("Mcp-Session-Id") != "" {
					t.Errorf("%s, %s: a refused page got a session", c.name, rev)
				}
			}
		}
	}
}
