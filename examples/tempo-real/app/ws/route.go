// Package ws é a porta da partida: quem pode entrar, quanto pode mandar e como
// sai. A simulação está em internal/arena.
package ws

import (
	"context"

	"github.com/coder/websocket"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/examples/tempo-real/internal/arena"
)

func GET(c *trilha.Ctx) error {
	quem, ok := c.Signed("jogador")
	if !ok {
		return &trilha.HTTPError{Code: 401, Message: "entre primeiro"}
	}
	sala := c.Query("sala")
	if sala == "" || len(sala) > 40 {
		return &trilha.HTTPError{Code: 400, Message: "qual sala?"}
	}
	s, err := c.Socket(trilha.SocketOpts{
		Key: quem, MaxPerKey: 3,
		Messages: trilha.RateLimit{RPS: 40, Burst: 60}, // a ilha manda no máximo 30 por segundo
	})
	if err != nil {
		return err
	}
	defer s.Done()

	m, err := arena.Partidas.Join(sala, quem)
	if err != nil {
		return &trilha.HTTPError{Code: 503, Message: err.Error()}
	}
	defer m.Leave()

	conn, err := websocket.Accept(c.Writer(), c.Request(), nil)
	if err != nil {
		return nil // o Accept já respondeu
	}
	defer conn.CloseNow()
	conn.SetReadLimit(64) // acima disto a biblioteca fecha com 1009
	s.OnEnd(func(code int, reason string) { conn.Close(websocket.StatusCode(code), reason) })

	go escrever(s, conn, m.C())
	for {
		_, msg, err := conn.Read(s.Context())
		if err != nil {
			return nil // o cliente saiu, ou o servidor está saindo
		}
		if !s.Allow() {
			continue // manda mais do que pode: a mensagem não conta
		}
		m.Say(msg)
	}
}

// escrever leva a fila da sala para a conexão. Quando a fila fecha, a sala
// acabou para esta pessoa.
func escrever(s *trilha.Socket, conn *websocket.Conn, fila <-chan []byte) {
	for msg := range fila {
		ctx, cancel := context.WithTimeout(s.Context(), arena.Prazo)
		err := conn.Write(ctx, websocket.MessageBinary, msg)
		cancel()
		if err != nil {
			s.Done()
			return
		}
	}
	s.End(trilha.SocketGoingAway, "partida encerrada")
}
