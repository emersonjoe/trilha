package ui

import (
	"strings"
	"testing"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// #341 — a page that relaxed its policy loads for real and is left for real:
// the navigation script stays out of it.
func TestNavigateScriptLeavesARelaxedPageAlone(t *testing.T) {
	a := trilha.New(trilha.Config{Env: trilha.Prod})
	a.Register(trilha.Route{Pattern: "/", Page: func(c *trilha.Ctx) (h.Node, error) {
		c.AllowWasm()
		return h.Div(NavigateScript(c)), nil
	}})
	if body := trilha.TestRequest(t, a, "GET", "/").Body.String(); strings.Contains(body, "ui.nav.js") {
		t.Fatalf("the relaxation would follow whoever navigates away:\n%s", body)
	}
}
