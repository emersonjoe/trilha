package trilha

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha/h"
)

// submitApp serves body as a page at /f and echoes what POST /f, /f/salvar and
// GET /busca receive.
func submitApp(body func(c *Ctx) h.Node) *App {
	a := New(Config{Env: Prod, Logger: quiet(), Secret: []byte("0123456789abcdef0123456789abcdef")})
	echo := func(c *Ctx) error {
		if err := c.Request().ParseMultipartForm(1 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		}
		v := url.Values{}
		for k, vs := range c.Request().Form {
			if k != CSRFField {
				v[k] = vs
			}
		}
		return c.Text(200, c.Request().URL.Path+" "+v.Encode())
	}
	a.Register(Route{Pattern: "/f", Page: func(c *Ctx) (h.Node, error) { return body(c), nil },
		Methods: map[string]HandlerFunc{"POST": echo}})
	a.Register(Route{Pattern: "/f/salvar", Kind: KindPage, Methods: map[string]HandlerFunc{"POST": echo}})
	a.Register(Route{Pattern: "/busca", Methods: map[string]HandlerFunc{"GET": echo}})
	return a
}

// #337 — o caso que chegou ao ar: um formulário sem _csrf passa no PostForm e
// dá 403 no navegador. O SubmitForm e o WithFormCSRF respondem como o navegador.
func TestSubmitFormSemOCampoDaCSRFE403(t *testing.T) {
	a := submitApp(func(c *Ctx) h.Node {
		return h.Group(
			h.Form(h.ID("sem"), h.Method("post"), h.Input(h.Name("nome"))),
			h.Form(h.ID("com"), h.Method("post"), CSRFInput(c), h.Input(h.Name("nome"))))
	})
	c := NewTestClient(t, a)
	page := c.Get("/f").WantStatus(200)
	nome := url.Values{"nome": {"Ana"}}

	c.PostForm("/f", nome).WantStatus(200) // o cabeçalho esconde o defeito
	c.PostForm("/f", nome, WithFormCSRF()).WantStatus(403)
	c.SubmitForm(page, "#sem", nome).WantStatus(403)
	c.SubmitForm(page, "#com", nome).WantStatus(200).WantContains("/f nome=Ana")

	// Um cliente que nunca abriu a página não tem o cookie, e não ganha um.
	NewTestClient(t, a).SubmitForm(page, "#com", nome).WantStatus(403)
}

// O que vai no corpo é o que o navegador mandaria.
func TestSubmitFormMandaOQueOHTMLCarrega(t *testing.T) {
	const campos = `
<input name="a" value="1 &amp; 2"><input type="hidden" name="h" value="oculto">
<input name="fora" disabled value="x"><input value="sem nome">
<input type="checkbox" name="marcada" checked><input type="checkbox" name="solta" value="s">
<input type="radio" name="r" value="1"><input type="radio" name="r" value="2" checked>
<textarea name="t">
linha &lt;1&gt;</textarea>
<select name="s"><option>Primeira  opção</option><option value="2">b</option></select>
<select name="s2"><option value="1">a</option><option value="2" selected>b</option></select>
<select name="m" multiple><option value="1">a</option></select>
<fieldset disabled><fieldset><input name="f1"></fieldset><input name="f2"></fieldset>
<button name="acao" value="salvar">Salvar</button><input type="file" name="anexo">`
	page := func(attrs string) func(*Ctx) h.Node {
		return func(c *Ctx) h.Node {
			return h.Raw(fmt.Sprintf(`<form id="x" %s><input type="hidden" name="_csrf" value="%s">%s</form>
<input name="longe" form="x" value="perto"><input name="solto" value="nada">`, attrs, c.CSRFToken(), campos))
		}
	}
	base := url.Values{"a": {"1 & 2"}, "h": {"oculto"}, "marcada": {"on"}, "r": {"2"}, "t": {"linha <1>"},
		"s": {"Primeira opção"}, "s2": {"2"}, "longe": {"perto"}}

	for nome, caso := range map[string]struct{ attrs, path string }{
		"action vazia":     {`method="POST"`, "/f"},
		"action relativa":  {`method="post" action="f/salvar#topo"`, "/f/salvar"},
		"multipart":        {`method="post" action="/f/salvar" enctype="multipart/form-data"`, "/f/salvar"},
		"action com query": {`method="post" action="/f?q=1"`, "/f"},
	} {
		t.Run(nome, func(t *testing.T) {
			c := NewTestClient(t, submitApp(page(caso.attrs)))
			want := url.Values{}
			for k, v := range base {
				want[k] = v
			}
			if strings.Contains(caso.attrs, "q=1") {
				want.Set("q", "1")
			}
			res := c.SubmitForm(c.Get("/f"), "#x", nil).WantStatus(200)
			if got := res.Body.String(); got != caso.path+" "+want.Encode() {
				t.Errorf("mandou\n%s\nqueria\n%s", got, caso.path+" "+want.Encode())
			}
		})
	}

	c := NewTestClient(t, submitApp(page(`method="post"`)))
	res := c.SubmitForm(c.Get("/f"), "#x", url.Values{"a": {"z"}, "marcada": nil, "solta": {"s"}, "acao": {"salvar"}})
	got, _ := url.ParseQuery(strings.TrimPrefix(res.Body.String(), "/f "))
	if got.Get("a") != "z" || got.Has("marcada") || got.Get("solta") != "s" || got.Get("acao") != "salvar" || got.Get("h") != "oculto" {
		t.Errorf("valores por cima do HTML: %v", got)
	}
}

func TestSubmitFormGETVaiNaQuery(t *testing.T) {
	a := submitApp(func(*Ctx) h.Node {
		return h.Raw(`<form action="/busca?velho=1"><input name="q"></form>`)
	})
	c := NewTestClient(t, a)
	c.SubmitForm(c.Get("/f"), "form", url.Values{"q": {"trilha go"}}).
		WantStatus(200).WantContains("/busca q=trilha+go")
}

// O que ninguém conseguiria fazer na tela para o teste, dizendo o porquê.
func TestSubmitFormRecusaOQueATelaNaoPermite(t *testing.T) {
	a := submitApp(func(*Ctx) h.Node {
		return h.Raw(`<form id="um" method="post"><input name="nome"></form><form id="dois" method="dialog"></form>`)
	})
	page := NewTestClient(t, a).Get("/f")
	for _, caso := range []struct {
		sel    string
		values url.Values
		want   string
	}{
		{"#nada", nil, "matches 0 forms"},
		{"form", nil, "matches 2 forms"},
		{"#um", url.Values{"apelido": {"x"}}, `no enabled control named "apelido"; it has: nome`},
		{"#dois", nil, "closes a dialog"},
		{"form > input", nil, "selector"},
	} {
		ft := &fakeT{}
		func() {
			defer func() { _ = recover() }()
			NewTestClient(ft, a).SubmitForm(page, caso.sel, caso.values)
		}()
		if !strings.Contains(ft.msg, caso.want) {
			t.Errorf("%s %v: %q não diz %q", caso.sel, caso.values, ft.msg, caso.want)
		}
	}
}
