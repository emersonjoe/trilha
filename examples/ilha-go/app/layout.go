package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// Layout é o documento.
func Layout(c *trilha.Ctx, children h.Node) (h.Node, error) {
	return h.Html(h.Lang("pt-BR"),
		h.Head(h.Meta(h.Charset("utf-8")), h.Title(h.Text("Ilha em Go")),
			h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1"))),
		h.Body(children)), nil
}
