// Package oculto has elements with the kit's own classes and the hidden
// attribute (#336), and a header over a warm, low-chroma background (#335).
package oculto

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

func Page(c *trilha.Ctx) (h.Node, error) {
	return h.Div(h.H1(h.Text("Oculto")),
		h.Div(h.ID("pilha"), h.Class("ui-stack"), h.Hidden(), h.Text("stack")),
		h.Button(h.ID("botao"), h.Class("ui-btn"), h.Hidden(), h.Text("button")),
		h.Div(h.ID("achavel"), h.Class("ui-stack"), h.Attr("hidden", "until-found"), h.Text("find me")),
		h.Header(h.ID("barra"), h.Class("ui-header"), h.StyleAttr("--background:#faf5ef"), h.Text("bar"))), nil
}
