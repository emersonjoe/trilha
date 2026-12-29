package cookbook

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// ArenaProps carries the versioned addresses of what the island loads itself.
type ArenaProps struct {
	Worker string `json:"worker"`
	Wasm   string `json:"wasm"`
}

func ArenaPage(c *trilha.Ctx) (h.Node, error) {
	c.Bare() // no header, no footer: the page is the whole document
	c.SetTitle("The arena")
	c.Stylesheet("/game.css")
	c.BodyClass("game-body")
	c.CrossOriginIsolate() // only with SharedArrayBuffer
	c.AllowWasm()          // only with WebAssembly
	return c.Island("/game.js", ArenaProps{Worker: c.Asset("/sim.js"), Wasm: c.Asset("/sim.wasm")},
		h.Class("game"),
		h.Div(h.Class("game-fallback"),
			h.H1(h.Text("The arena")),
			h.P(h.Data("why", ""), h.Text("This page draws on a canvas and needs JavaScript."))),
		h.Canvas(h.Hidden()),
	), nil
}

// ArenaConfig goes in app/setup.go, as Config.
func ArenaConfig(cfg *trilha.Config) {
	cfg.Workers = map[string]trilha.WorkerPolicy{"/sim.js": {Isolated: true, Wasm: true}}
}
