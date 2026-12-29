package entrar

import (
	"strings"
	"time"

	"github.com/emersonjoe/trilha"
)

// Kind faz desta rota uma página: o POST confere o CSRF e o erro sai em HTML.
var Kind = trilha.KindPage

func POST(c *trilha.Ctx) error {
	nome := strings.TrimSpace(c.Request().PostFormValue("nome"))
	if nome == "" || len(nome) > 40 {
		return &trilha.HTTPError{Code: 422, Message: "nome inválido"}
	}
	if err := c.SetSigned("jogador", nome, 12*time.Hour); err != nil {
		return err
	}
	return trilha.Redirect("/")
}
