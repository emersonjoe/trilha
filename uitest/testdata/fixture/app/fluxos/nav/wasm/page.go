// Package wasm is a page that relaxed its own policy, reached by a link of a
// region with client navigation: the browser has to load it for real, or the
// policy of the page it came from stays in force (#341).
package wasm

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
	"github.com/emersonjoe/trilha/ui"
)

func Page(c *trilha.Ctx) (h.Node, error) {
	c.AllowWasm()
	c.SetTitle("Wasm page")
	return h.Div(ui.NavigateScript(c),
		h.Section(h.ID("regiao"), ui.Navigate(""),
			h.H1(h.Text("Page with wasm")),
			h.A(h.ID("voltar"), h.Href("/fluxos/nav"), h.Text("back to A")))), nil
}
