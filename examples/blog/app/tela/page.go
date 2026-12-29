// Package tela é uma página de aplicativo em tela cheia: um canvas, um worker
// de módulo e um WebAssembly. Ela pede o que precisa da política de segurança,
// e só ela ganha (#341).
package tela

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
	"github.com/emersonjoe/trilha/ui"
)

// TelaProps leva à ilha os endereços com a versão do conteúdo: um endereço
// escrito dentro do .js não passa pelo c.Asset.
type TelaProps struct {
	Worker string `json:"worker"`
	Wasm   string `json:"wasm"`
}

func Page(c *trilha.Ctx) (h.Node, error) {
	c.Bare() // o cabeçalho e o rodapé do site não fazem parte desta tela
	c.SetTitle("Tela cheia")
	c.Head(ui.Head(c))
	c.Stylesheet("/tela.css")
	c.Meta("theme-color", "#0b1020")
	c.BodyClass("tela-corpo")
	c.CrossOriginIsolate()
	c.AllowWasm()
	return c.Island("/tela.js", TelaProps{Worker: c.Asset("/tela-sim.js"), Wasm: c.Asset("/tela.wasm")},
		h.Class("tela"),
		// Enquanto o módulo não assume, ou se o navegador não tem com o que
		// desenhar, isto é a página.
		h.Div(h.Class("tela-reserva ui-stack"),
			h.H1(h.Text("Tela cheia")),
			h.P(h.Data("aviso", ""), h.Text("Esta página desenha num canvas e precisa de JavaScript.")),
			ui.ButtonLink("/", h.Text("Voltar ao blog"))),
		h.Canvas(h.Hidden(), h.Aria("label", "Um ponto atravessando a tela"), h.Role("img")),
	), nil
}
