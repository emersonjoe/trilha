// Package arena é a simulação: um ponto por jogador, andando num quadrado. O
// servidor manda; o navegador só diz para onde quer ir.
package arena

import (
	"context"
	"encoding/binary"
	"time"

	"github.com/emersonjoe/trilha/room"
)

// Passo é a duração de um passo da simulação.
const Passo = time.Second / 30

// Prazo é quanto um quadro pode levar para sair antes de a conexão ser dada por
// perdida.
const Prazo = 5 * time.Second

// Lado é o tamanho do quadrado, e Velocidade quanto se anda num passo.
const (
	Lado       = 1000
	Velocidade = 8
)

// Partidas são as salas abertas. O quadro que vai é o estado inteiro, então
// perder um não faz falta: o cliente lento pula quadros (DropOldest). O Linger
// é o tempo de recarregar a página sem acabar com a partida.
var Partidas = room.New(room.Options[string, []byte]{
	Run:        rodar,
	Linger:     10 * time.Second,
	Buffer:     8,
	Slow:       room.DropOldest,
	MaxMembers: 10,
})

type ponto struct{ x, y int32 }

func rodar(ctx context.Context, r *room.Room[string, []byte]) error {
	pontos := map[string]*ponto{}
	return r.Loop(ctx, Passo, func(tick uint64) error {
		for _, dito := range r.Inbox() {
			if p := pontos[dito.From.Who()]; p != nil && len(dito.Msg) == 1 {
				p.andar(dito.Msg[0])
			}
		}
		presentes := r.Presence()
		for _, quem := range presentes {
			if pontos[quem] == nil {
				pontos[quem] = &ponto{Lado / 2, Lado / 2}
			}
		}
		r.Broadcast(quadro(tick, presentes, pontos))
		return nil
	})
}

func (p *ponto) andar(direcao byte) {
	switch direcao {
	case 'n':
		p.y = max(0, p.y-Velocidade)
	case 's':
		p.y = min(Lado, p.y+Velocidade)
	case 'o':
		p.x = max(0, p.x-Velocidade)
	case 'l':
		p.x = min(Lado, p.x+Velocidade)
	}
}

// quadro escreve o estado: o passo (u32), quantos são (u8) e, para cada um, o
// tamanho do nome (u8), o nome, x e y (u16). Tudo em little-endian, que é o que
// o DataView do navegador lê com true.
func quadro(tick uint64, presentes []string, pontos map[string]*ponto) []byte {
	b := binary.LittleEndian.AppendUint32(nil, uint32(tick))
	b = append(b, byte(len(presentes)))
	for _, quem := range presentes {
		p := pontos[quem]
		b = append(b, byte(len(quem)))
		b = append(b, quem...)
		b = binary.LittleEndian.AppendUint16(b, uint16(p.x))
		b = binary.LittleEndian.AppendUint16(b, uint16(p.y))
	}
	return b
}
