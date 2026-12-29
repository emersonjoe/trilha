package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/examples/tempo-real/internal/arena"
)

// Setup prende as salas ao app: o encerramento fecha as partidas e espera os
// laços, e as métricas saem com hub="partidas".
func Setup(a *trilha.App) error {
	arena.Partidas.Attach(a, "partidas")
	return nil
}
