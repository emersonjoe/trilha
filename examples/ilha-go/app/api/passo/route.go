// Package passo é o servidor autoritativo: recebe o estado e devolve o que vale.
package passo

import (
	"net/http"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/examples/ilha-go/wasm/sim"
)

type pedido struct {
	Estado []float32 `json:"estado"`
	Passos int       `json:"passos" validate:"min=1,max=300"`
}

// POST /api/passo
func POST(c *trilha.Ctx) error {
	var p pedido
	if err := c.BindJSON(&p); err != nil {
		return err
	}
	if len(p.Estado) > 4*64 {
		return &trilha.HTTPError{Code: http.StatusBadRequest, Message: "corpos demais"}
	}
	estado := p.Estado
	for i := 0; i < p.Passos; i++ {
		var err error
		if estado, err = sim.Passo(estado, len(estado)/4); err != nil {
			return &trilha.HTTPError{Code: http.StatusBadRequest, Message: err.Error()}
		}
	}
	return c.JSON(http.StatusOK, map[string]any{"estado": estado})
}
