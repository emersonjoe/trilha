// Package app é uma página com uma ilha que importa um pacote do npm: o
// three.js, empacotado pelo esbuild em islands/ (#338).
package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// CenaProps é o que a ilha recebe.
type CenaProps struct {
	// Cor do cubo, em hexadecimal.
	Cor string `json:"cor"`
}

func Page(c *trilha.Ctx) (h.Node, error) {
	c.Preload("/modelos/piramide.gltf", "fetch")
	return h.Main(h.H1(h.Text("Um cubo do three.js")),
		c.Island("/islands/cena.js", CenaProps{Cor: "#4f46e5"},
			c.IslandAssets("/modelos/*"),
			h.P(h.Data("estado", ""), h.Role("status"), h.Text("Esta parte precisa de JavaScript.")),
			h.Button(h.Type("button"), h.Hidden(), h.Text("Pôr luz")),
			h.Canvas(h.Width("480"), h.Height("320"), h.Role("img"), h.Aria("label", "Um cubo girando")))), nil
}
