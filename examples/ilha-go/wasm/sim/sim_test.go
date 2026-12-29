package sim

import (
	"hash/fnv"
	"math"
	"testing"
)

// Os valores estão escritos aqui, então o trilha wasm test, que roda isto no
// servidor e no WebAssembly, reprova o lado que calcular outra coisa — um bit
// que seja.
func TestMilPassosDaoOMesmoEstado(t *testing.T) {
	estado := []float32{0.5, 0.5, 0.9, -0.4, 0.1, 0.9, float32(Impulso(0.2)), float32(-Impulso(0.7))}
	h := fnv.New64a()
	for i := 0; i < 1000; i++ {
		var err error
		if estado, err = Passo(estado, 2); err != nil {
			t.Fatal(err)
		}
		if i%30 == 0 {
			estado[2] += float32(Impulso(float64(i) / 1000))
		}
		for _, v := range estado {
			b := math.Float32bits(v)
			_, _ = h.Write([]byte{byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24)})
		}
	}
	if got := h.Sum64(); got != 0x2269b058a83f05e7 {
		t.Errorf("a simulação deu %#x", got)
	}
}

func TestPassoRecusaEstadoTruncado(t *testing.T) {
	if _, err := Passo([]float32{1, 2, 3}, 1); err == nil {
		t.Error("aceitou três números")
	}
}
