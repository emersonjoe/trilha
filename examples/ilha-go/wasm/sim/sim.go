// Package sim é a simulação do jogo. O servidor a importa e o navegador roda o
// mesmo código compilado para WebAssembly (#342): a resposta ao clique é
// imediata, e a do servidor é a que vale.
//
//trilha:wasm maxGzipKB=700
package sim

import (
	"errors"
	"math"
)

// Atrito é quanto da velocidade sobra depois de um passo.
const Atrito = 0.97

// Passo avança n corpos de um passo. O estado tem quatro números por corpo: x,
// y e a velocidade em cada eixo. As bordas da arena, de 0 a 1, devolvem.
func Passo(estado []float32, n int) ([]float32, error) {
	if len(estado) != 4*n {
		return nil, errors.New("sim: o estado não tem quatro números por corpo")
	}
	fora := make([]float32, len(estado))
	for i := 0; i < len(estado); i += 4 {
		for e := 0; e < 2; e++ {
			p, v := float64(estado[i+e]), float64(estado[i+2+e])
			p += v / 30
			if p < 0 || p > 1 {
				p, v = math.Min(1, math.Max(0, p)), -v
			}
			fora[i+e], fora[i+2+e] = float32(p), float32(v*Atrito)
		}
	}
	return fora, nil
}

// Impulso é a velocidade que um clique dá a quem está a uma distância. A
// conversão em volta do produto proíbe o compilador de juntá-lo à soma numa
// instrução só, o que o arm64 faz e o WebAssembly não: o último bit mudaria.
func Impulso(distancia float64) float64 {
	return 1 / (1 + float64(9*distancia*distancia))
}
