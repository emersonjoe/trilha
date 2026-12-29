// Package tardia is a page with one island far below the first screen.
package tardia

import (
	"strings"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

func Page(c *trilha.Ctx) (h.Node, error) {
	return h.Div(h.H1(h.Text("Ilha tardia")), h.Pre(h.Text(strings.Repeat("linha\n", 300))),
		c.Island("/ilha-contador.js", map[string]int{"start": 5}, trilha.IslandLazy, h.P(h.Text("fallback")))), nil
}
