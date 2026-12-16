// Package chip has a link with the classes an app styles itself, on a page
// under the kit's base: its colour has to be the app's (#327).
package chip

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

func Page(c *trilha.Ctx) (h.Node, error) {
	return h.Div(h.H1(h.Text("Chip")),
		h.A(h.ID("chip"), h.Class("chip is-active"), h.Href("/fluxos/chip"), h.Text("EN"))), nil
}
