package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// ArenaProps é o que a ilha recebe.
type ArenaProps struct {
	// Endereco é a rota do WebSocket, com a sala.
	Endereco string `json:"endereco"`
	// Lado é o tamanho do quadrado da simulação.
	Lado int `json:"lado"`
}

func Page(c *trilha.Ctx) (h.Node, error) {
	quem, ok := c.Signed("jogador")
	if !ok {
		return h.Main(h.H1(h.Text("Arena")),
			h.Form(h.Method("post"), h.Action("/entrar"), trilha.CSRFInput(c),
				h.Label(h.For("nome"), h.Text("Seu nome")),
				h.Input(h.ID("nome"), h.Name("nome"), h.Required(), h.Maxlength("20")),
				h.Button(h.Text("Entrar")))), nil
	}
	return h.Main(h.H1(h.Textf("Arena de %s", quem)),
		c.Island("/arena.js", ArenaProps{Endereco: "/ws?sala=central", Lado: 1000},
			h.P(h.Data("estado", ""), h.Role("status"), h.Text("A arena precisa de JavaScript.")),
			h.Canvas(h.Width("500"), h.Height("500"), h.Tabindex("0"), h.Aria("label", "Arena: ande com as setas")))), nil
}
