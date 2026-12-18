package mcp

// Tests for MCP revision 2026-07-28 ("modern": version and capabilities on
// every request, no initialize) served next to 2025-03-26 (spec 194). The
// request and response shapes are the official examples of that revision, as
// trilha-spec copied them (testdata/mcp-2026-07-28 there, spec 017).

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha/ai"
)

const modernMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"ExampleClient","version":"1.0.0"},"io.modelcontextprotocol/clientCapabilities":{}}`

func modernReq(id, method, params string) []byte {
	if params != "" {
		params = "," + params
	}
	return []byte(`{"jsonrpc":"2.0","id":` + id + `,"method":"` + method + `","params":{` + modernMeta + params + `}}`)
}

func decodeObj(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("not a JSON object: %s", b)
	}
	return m
}

func errOf(t *testing.T, out []byte) (int, string, map[string]any) {
	t.Helper()
	var r struct {
		Error *struct {
			Code    int            `json:"code"`
			Message string         `json:"message"`
			Data    map[string]any `json:"data"`
		} `json:"error"`
	}
	if err := json.Unmarshal(out, &r); err != nil || r.Error == nil {
		t.Fatalf("expected an error response, got %s", out)
	}
	return r.Error.Code, r.Error.Message, r.Error.Data
}

// Golden answers recorded from 0.168.2, before 2026-07-28 existed here: the
// initialize path must keep answering them byte for byte. initialize answers
// 2025-03-26 whatever the client asks, as it always did.
func TestLegacyGolden(t *testing.T) {
	s := testServer()
	golden := []struct{ req, want string }{
		{`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`,
			`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26","capabilities":{"tools":{"listChanged":false}},"serverInfo":{"name":"teste","version":"1.0"}}}`},
		{`{"jsonrpc":"2.0","id":7,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`,
			`{"jsonrpc":"2.0","id":7,"result":{"protocolVersion":"2025-03-26","capabilities":{"tools":{"listChanged":false}},"serverInfo":{"name":"teste","version":"1.0"}}}`},
		{`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
			`{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"soma","description":"Soma dois números","inputSchema":{"type":"object","properties":{"a":{"type":"number"},"b":{"type":"number"}},"required":["a","b"]}},{"name":"falha","description":"Sempre falha","inputSchema":{"type":"object","properties":{}}},{"name":"panica","description":"Entra em pânico","inputSchema":{"type":"object","properties":{}}}]}}`},
		{`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"soma","arguments":{"a":2,"b":3}}}`,
			`{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"5"}]}}`},
		{`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"falha"}}`,
			`{"jsonrpc":"2.0","id":4,"result":{"content":[{"type":"text","text":"deu ruim"}],"isError":true}}`},
		{`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nope"}}`,
			`{"jsonrpc":"2.0","id":5,"error":{"code":-32602,"message":"unknown tool: nope"}}`},
		{`{"jsonrpc":"2.0","id":6,"method":"resources/list"}`,
			`{"jsonrpc":"2.0","id":6,"error":{"code":-32601,"message":"method not found: resources/list"}}`},
		{`{"jsonrpc":"2.0","id":8,"method":"ping"}`,
			`{"jsonrpc":"2.0","id":8,"result":{}}`},
	}
	for _, g := range golden {
		if got := string(s.handle(context.Background(), []byte(g.req))); got != g.want {
			t.Errorf("%s\n got  %s\n want %s", g.req, got, g.want)
		}
	}
}

// server/discover without initialize answers the shape of the official
// response: resultType, supportedVersions, capabilities, serverInfo in _meta
// and the caching hints.
func TestModernDiscover(t *testing.T) {
	out := testServer().handle(context.Background(), modernReq(`"discover-1"`, "server/discover", ""))
	got := decodeObj(t, out)
	if got["id"] != "discover-1" || got["jsonrpc"] != "2.0" {
		t.Fatalf("envelope: %s", out)
	}
	res := got["result"].(map[string]any)
	if res["resultType"] != "complete" || res["cacheScope"] != "public" || res["ttlMs"] != float64(3600000) {
		t.Errorf("resultType/caching: %s", out)
	}
	vs, _ := json.Marshal(res["supportedVersions"])
	if string(vs) != `["2026-07-28","2025-03-26"]` {
		t.Errorf("supportedVersions = %s", vs)
	}
	caps := res["capabilities"].(map[string]any)
	if _, ok := caps["tools"]; !ok || len(caps) != 1 {
		t.Errorf("capabilities = %v, want tools only", caps)
	}
	info := res["_meta"].(map[string]any)["io.modelcontextprotocol/serverInfo"].(map[string]any)
	if info["name"] != "teste" || info["version"] != "1.0" {
		t.Errorf("serverInfo = %v", info)
	}
}

// tools/list and tools/call without initialize: the official request shape,
// an answer with resultType, one page (no nextCursor) and isError always set.
func TestModernListAndCall(t *testing.T) {
	s := testServer()
	out := s.handle(context.Background(), modernReq(`"list-tools-example"`, "tools/list", ""))
	res := decodeObj(t, out)["result"].(map[string]any)
	if res["resultType"] != "complete" || res["cacheScope"] != "public" || res["ttlMs"] != float64(3600000) {
		t.Fatalf("result: %s", out)
	}
	if _, ok := res["nextCursor"]; ok {
		t.Errorf("one page only, nextCursor must be absent: %s", out)
	}
	if tools := res["tools"].([]any); len(tools) != 3 || tools[0].(map[string]any)["name"] != "soma" {
		t.Fatalf("tools: %s", out)
	}

	out = s.handle(context.Background(), modernReq(`"call-tool-example"`, "tools/call", `"name":"soma","arguments":{"a":2,"b":3}`))
	got := decodeObj(t, out)
	res = got["result"].(map[string]any)
	if got["id"] != "call-tool-example" || res["resultType"] != "complete" || res["isError"] != false {
		t.Fatalf("call: %s", out)
	}
	if c := res["content"].([]any)[0].(map[string]any); c["type"] != "text" || c["text"] != "5" {
		t.Fatalf("content: %s", out)
	}
	if _, ok := res["ttlMs"]; ok {
		t.Errorf("a call result carries no caching hint: %s", out)
	}

	out = s.handle(context.Background(), modernReq("2", "tools/call", `"name":"panica"`))
	if res := decodeObj(t, out)["result"].(map[string]any); res["isError"] != true || !strings.Contains(string(out), "panicked") {
		t.Fatalf("panic: %s", out)
	}
}

// An unknown version answers UnsupportedProtocolVersionError (-32022) with the
// requested version and the supported list.
func TestModernUnsupportedVersion(t *testing.T) {
	s := testServer()
	for _, method := range []string{"server/discover", "tools/list", "tools/call"} {
		req := []byte(`{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01","io.modelcontextprotocol/clientCapabilities":{}},"name":"soma"}}`)
		code, msg, data := errOf(t, s.handle(context.Background(), req))
		if code != -32022 || msg != "Unsupported protocol version" || data["requested"] != "1900-01-01" {
			t.Fatalf("%s: %d %q %v", method, code, msg, data)
		}
		if sup, _ := json.Marshal(data["supported"]); string(sup) != `["2026-07-28","2025-03-26"]` {
			t.Errorf("%s: supported = %s", method, sup)
		}
	}
}

// A request in the new form that lacks a required _meta field, or carries a
// malformed one, is -32602; so is a tools/call outside the CallToolRequest
// schema, with the message of the official malformed-tool-call example.
func TestModernMalformed(t *testing.T) {
	s := testServer()
	cases := map[string]string{
		"discover without _meta":        `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`,
		"discover with empty _meta":     `{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{}}}`,
		"version without capabilities":  `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`,
		"capabilities without version":  `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/clientCapabilities":{}}}}`,
		"capabilities not an object":    `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":[]}}}`,
		"version not a string":          `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":20260728,"io.modelcontextprotocol/clientCapabilities":{}}}}`,
		"_meta not an object":           `{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":"2026-07-28"}}`,
		"legacy version per request":    `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2025-03-26","io.modelcontextprotocol/clientCapabilities":{}}}}`,
		"call arguments not an object":  string(modernReq("1", "tools/call", `"name":"soma","arguments":5`)),
		"call without name":             string(modernReq("1", "tools/call", `"arguments":{}`)),
		"call with an unknown tool":     string(modernReq("1", "tools/call", `"name":"invalid_tool_name"`)),
		"call with params not decoding": string(modernReq("1", "tools/call", `"name":7`)),
	}
	for name, req := range cases {
		if code, _, _ := errOf(t, s.handle(context.Background(), []byte(req))); code != -32602 {
			t.Errorf("%s: code %d, want -32602", name, code)
		}
	}
	_, msg, _ := errOf(t, s.handle(context.Background(), modernReq("1", "tools/call", `"name":"soma","arguments":5`)))
	if msg != "Invalid params for tools/call: 'arguments' must be an object" {
		t.Errorf("message = %q", msg)
	}
}

// 2026-07-28 removes ping; the modern path answers -32601 for it and for
// what this server does not offer. Notifications get no answer.
func TestModernRemovedAndUnknownMethods(t *testing.T) {
	s := testServer()
	for _, m := range []string{"ping", "logging/setLevel", "prompts/list", "resources/list", "subscriptions/listen"} {
		if code, _, _ := errOf(t, s.handle(context.Background(), modernReq("1", m, ""))); code != -32601 {
			t.Errorf("%s: code %d, want -32601", m, code)
		}
	}
	if out := s.handle(context.Background(), []byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{`+modernMeta+`,"requestId":1}}`)); out != nil {
		t.Errorf("notification answered: %s", out)
	}
}

// Both eras on one stdio process: modern requests before and after a legacy
// session, and the legacy answers keep their pre-2026 shape.
func TestDualEraOneStdioProcess(t *testing.T) {
	in := strings.Join([]string{
		string(modernReq(`"d"`, "server/discover", "")),
		string(modernReq(`"c"`, "tools/call", `"name":"soma","arguments":{"a":1,"b":1}`)),
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"soma","arguments":{"a":1,"b":2}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`,
		string(modernReq(`"c2"`, "tools/call", `"name":"soma","arguments":{"a":2,"b":2}`)),
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := testServer().ServeStdio(context.Background(), strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("%d replies:\n%s", len(lines), out.String())
	}
	for _, i := range []int{0, 1, 5} {
		if !strings.Contains(lines[i], `"resultType":"complete"`) {
			t.Errorf("modern reply %d: %s", i, lines[i])
		}
	}
	want := []string{
		`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26","capabilities":{"tools":{"listChanged":false}},"serverInfo":{"name":"teste","version":"1.0"}}}`,
		`{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"text","text":"3"}]}}`,
		`{"jsonrpc":"2.0","id":3,"result":{}}`,
	}
	for i, w := range want {
		if lines[2+i] != w {
			t.Errorf("legacy reply %d:\n got  %s\n want %s", i, lines[2+i], w)
		}
	}
}

// Over Streamable HTTP a modern request needs no session: it carries its
// version on every message, so it is answered without Mcp-Session-Id and
// none is issued. A legacy message without a session still gets 404.
func TestModernOverHTTPWithoutSession(t *testing.T) {
	hs := httptest.NewServer(testServer().Handler())
	defer hs.Close()
	post := func(body []byte) (*http.Response, []byte) {
		resp, err := http.Post(hs.URL, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, b
	}
	resp, body := post(modernReq("1", "tools/call", `"name":"soma","arguments":{"a":4,"b":5}`))
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"text":"9"`) || resp.Header.Get("Mcp-Session-Id") != "" {
		t.Fatalf("modern over HTTP: %d %s session=%q", resp.StatusCode, body, resp.Header.Get("Mcp-Session-Id"))
	}
	resp, _ = post([]byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("legacy without session: %d", resp.StatusCode)
	}
}

// A server whose tool list depends on the caller (FromRoutes) hides the same
// tools on the modern path, refuses to call them, and does not let a client
// keep the per-caller list: ttlMs is 0.
func TestModernRespectsVisibility(t *testing.T) {
	s := testServer()
	s.visible = func(_ context.Context, t *ai.Tool) bool { return t.Name != "falha" }
	out := s.handle(context.Background(), modernReq("1", "tools/list", ""))
	res := decodeObj(t, out)["result"].(map[string]any)
	if strings.Contains(string(out), `"falha"`) || res["ttlMs"] != float64(0) {
		t.Fatalf("list: %s", out)
	}
	if code, msg, _ := errOf(t, s.handle(context.Background(), modernReq("2", "tools/call", `"name":"falha"`))); code != -32602 || msg != "Unknown tool: falha" {
		t.Fatalf("hidden tool called: %d %s", code, msg)
	}
}
