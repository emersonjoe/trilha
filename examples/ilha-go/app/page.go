// Package app é uma página com uma ilha que prevê, em Go, o que o servidor vai
// responder, também em Go: os dois rodam o pacote wasm/sim (#342).
package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// ArenaProps é o que a ilha recebe.
type ArenaProps struct {
	// Passo é a rota que responde pelo servidor.
	Passo string `json:"passo"`
}

func Page(c *trilha.Ctx) (h.Node, error) {
	c.AllowWasm()
	return h.Main(h.H1(h.Text("A mesma conta dos dois lados")),
		c.Island("/arena.js", ArenaProps{Passo: "/api/passo"},
			h.P(h.Data("estado", ""), h.Role("status"), h.Text("Esta parte precisa de JavaScript.")),
			h.Button(h.Type("button"), h.Hidden(), h.Text("Dar 30 passos")))), nil
}
