package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/examples/ilha-go/wasm/sim"
)

// A rota do servidor usa o mesmo pacote que o navegador roda.
func TestARotaDaOQueOPacoteDa(t *testing.T) {
	t.Setenv("TRILHA_ENV", "prod")
	t.Setenv("TRILHA_SECRET", strings.Repeat("s", 40))
	c := trilha.NewTestClient(t, newApp())
	estado := []float32{0.5, 0.5, 0.9, -0.4}
	var r struct{ Estado []float32 }
	if err := json.Unmarshal(c.PostJSON("/api/passo", map[string]any{"estado": estado, "passos": 30}).WantStatus(200).Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		estado, _ = sim.Passo(estado, 1)
	}
	for i, v := range estado {
		if r.Estado[i] != v {
			t.Errorf("%d: a rota deu %v, o pacote %v", i, r.Estado[i], v)
		}
	}
	c.PostJSON("/api/passo", map[string]any{"estado": []float32{1, 2, 3}, "passos": 1}).WantStatus(400)
}
