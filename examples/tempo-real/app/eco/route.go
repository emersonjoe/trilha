// Package eco devolve o que recebe: o menor WebSocket completo.
package eco

import (
	"github.com/coder/websocket"

	"github.com/emersonjoe/trilha"
)

func GET(c *trilha.Ctx) error {
	quem, ok := c.Signed("jogador")
	if !ok {
		return &trilha.HTTPError{Code: 401, Message: "entre primeiro"}
	}
	s, err := c.Socket(trilha.SocketOpts{Key: quem, MaxPerKey: 3})
	if err != nil {
		return err // 403 para outra origem, 429 acima do limite, 503 no encerramento
	}
	defer s.Done()
	conn, err := websocket.Accept(c.Writer(), c.Request(), nil)
	if err != nil {
		return nil // o Accept já respondeu
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 10)
	s.OnEnd(func(code int, reason string) { conn.Close(websocket.StatusCode(code), reason) })
	for {
		tipo, msg, err := conn.Read(s.Context())
		if err != nil {
			return nil
		}
		if err := conn.Write(s.Context(), tipo, msg); err != nil {
			return nil
		}
	}
}
