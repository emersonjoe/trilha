package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	multipartlib "mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/ai/mcp"
	"github.com/emersonjoe/trilha/examples/blog/internal/anexos"
	"github.com/emersonjoe/trilha/examples/blog/internal/documentos"
	"github.com/emersonjoe/trilha/examples/blog/internal/posts"
	"github.com/emersonjoe/trilha/ui"
)

type client struct {
	*trilha.TestClient
	app *trilha.App
}

func newClient(t *testing.T, env string) *client {
	t.Setenv("TRILHA_ENV", env)
	t.Setenv("TRILHA_SECRET", "segredo-de-teste-com-mais-de-32-bytes!!")
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Os posts nascem no Setup, dentro do app: cada cliente de teste tem o
	// seu store, e nenhum teste depende da ordem em que os outros rodaram.
	a := newApp()
	return &client{trilha.NewTestClient(t, a), a}
}

// posts devolve o store deste app — o mesmo que as páginas recebem com
// trilha.Use, alcançado aqui pelo app em vez de por uma requisição.
func (c *client) posts() *posts.Store { return trilha.Use[*posts.Store](c.app) }

// postForm manda o formulário no formato cru dos testes daqui; o token do CSRF
// vai junto sozinho, como no navegador.
func (c *client) postForm(path, form string, opts ...trilha.TestOption) *trilha.TestResponse {
	return c.Request("POST", path, append([]trilha.TestOption{
		trilha.WithBody("application/x-www-form-urlencoded", form)}, opts...)...)
}

// #17 — o ícone mora em internal/icones e é servido em /icones/ por
// Config.Mounts; public/ continua servindo a raiz.
func TestMontagemServeArvoreForaDePublic(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/icones/favicon.svg")
	rec.WantStatus(200).WantContains("<svg")
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "image/svg") {
		t.Errorf("content-type %q", ct)
	}
	if rec := c.Get("/style.css"); rec.Code != 200 {
		t.Errorf("public/ continua na raiz: %d", rec.Code)
	}
	if rec := c.Get("/icones/nao-existe.svg"); rec.Code != 404 {
		t.Errorf("arquivo ausente na montagem: %d", rec.Code)
	}
}

// #203 — public/blog/capa.svg mora debaixo de uma rota com curinga
// (/blog/{slug}). Antes o arquivo nunca saía: o mux entregava o caminho para a
// página, que respondia 404 por não achar o post "capa.svg".
func TestArquivoDePublicRespondeDebaixoDeRotaComCuringa(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/blog/capa.svg")
	rec.WantStatus(200).WantContains("<svg")
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "image/svg") {
		t.Errorf("content-type %q", ct)
	}
	// A rota continua respondendo o que é dela.
	c.Get("/blog/ola-trilha").WantStatus(200).WantContains(`<h1 class="ui-h1">Olá, Trilha</h1>`)
	c.Get("/blog/capa.png").WantStatus(404)
}

// #204 — /oficinas/{slug}/inscricao e /{secao}/inscricao/{id} se cruzam sem que
// nenhuma seja mais específica pela regra do mux, que recusaria registrar as
// duas. O segmento estático ganha do curinga, posição por posição.
func TestEspecificidadePorSegmentoEntreDuasRotasQueSeCruzam(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/oficinas/ceramica/inscricao").WantStatus(200).
		WantContains("<h1 class=\"ui-h1\">Inscrição na oficina ceramica</h1>")
	c.Get("/eventos/inscricao/42").WantStatus(200).
		WantContains("<h1 class=\"ui-h1\">Inscrição 42</h1>", "Seção eventos, inscrição 42.")
	// O caminho que as duas casam: o "oficinas" literal decide.
	c.Get("/oficinas/inscricao/inscricao").WantStatus(200).
		WantContains("<h1 class=\"ui-h1\">Inscrição na oficina inscricao</h1>")
	// E a rota despachada pelo kit responde como qualquer outra.
	c.Request("POST", "/oficinas/ceramica/inscricao").WantStatus(405).
		WantHeader("Allow", "GET, HEAD")
	c.Get("/oficinas/ceramica/inscricao/").WantStatus(301).
		WantHeader("Location", "/oficinas/ceramica/inscricao")
}

// ---- US1: páginas por arquivo ---------------------------------------------

func TestUS1_HomeInsideRootLayout(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/")
	rec.WantStatus(200).WantContains("<!doctype html><html lang=\"pt-BR\">", "<title>Início · Trilha Blog</title>", `<h1 class="ui-h1">Trilha</h1>`, `href="/ui.css?v=`, `href="/style.css?v=`)
	if rec.Header().Get("Content-Type") != "text/html; charset=utf-8" || rec.Header().Get("Server-Timing") == "" {
		t.Fatal(rec.Header())
	}
	if strings.Contains(rec.Body.String(), "_trilha/events") {
		t.Fatal("no dev script in prod")
	}
}

func TestUS1_DynamicSegmentWithNestedLayouts(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/blog/ola-trilha")
	rec.WantStatus(200).WantContains("<title>Olá, Trilha · Trilha Blog</title>", `<main id="conteudo"><div class="ui-container"><section class="blog"><aside>`, `<h1 class="ui-h1">Olá, Trilha</h1>`)
	c.Get("/blog").WantStatus(200).WantContains(`<ul class="posts">`, `href="/blog/layouts"`)
}

func TestUS1_CatchAll(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/docs/guia/rotas/dinamicas").WantStatus(200).WantContains("<li><code>guia</code></li><li><code>rotas</code></li><li><code>dinamicas</code></li>", "<title>Docs: dinamicas")
}

func TestUS1_NotFoundPageInsideLayout(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/nada").WantStatus(404).WantContains("<title>Não encontrado · Trilha Blog</title>", "Nada em /nada.")
	c.Get("/blog/inexistente").WantStatus(404).WantContains("<h1>404</h1>")
}

func TestUS1_ErrorPageStackOnlyInDev(t *testing.T) {
	dev := newClient(t, "dev")
	dev.posts().Create("boom", "x")
	dev.Get("/blog/boom").WantStatus(500).WantContains("<h1>Algo deu errado</h1>", "post explodiu", "_trilha/events")
	prod := newClient(t, "prod")
	prod.posts().Create("boom", "x")
	rec := prod.Get("/blog/boom")
	rec.WantStatus(500).WantContains("<h1>Algo deu errado</h1>")
	if strings.Contains(rec.Body.String(), "post explodiu") {
		t.Fatal("prod leaked the error")
	}
}

func TestUS1_StaticRouteBeatsDynamic(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/blog/novo").WantStatus(200).WantContains(`<h1 class="ui-card-title">Novo post</h1>`)
}

// ---- US2: API e formulários -----------------------------------------------

func TestUS2_APIGetPostDelete(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/api/posts")
	rec.WantStatus(200).WantContains(`"slug":"layouts"`)
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatal(rec.Header().Get("Content-Type"))
	}
	rec = c.PostJSON("/api/posts", map[string]string{"title": "Via API", "body": "b"})
	rec.WantStatus(201).WantContains(`"slug":"via-api"`)
	if rec.Header().Get("Location") != "/api/posts/via-api" {
		t.Fatal(rec.Header().Get("Location"))
	}
	c.Get("/api/posts/via-api").WantStatus(200).WantContains(`"title":"Via API"`)
	c.Request("POST", "/api/posts", trilha.WithBody("", `{"title":""}`)).WantStatus(422).WantContains(`"title":"obrigatório"`)
	c.Request("POST", "/api/posts", trilha.WithBody("", `{"nope":1}`)).WantStatus(400).WantContains("invalid JSON")
	if rec := c.Request("DELETE", "/api/posts/via-api"); rec.Code != 204 {
		t.Fatal(rec.Code)
	}
	c.Request("DELETE", "/api/posts/via-api").WantStatus(404).WantContains(`"title":"Not Found"`)
	c.Get("/api/nada").WantStatus(404).WantContains(`"status":404`)
}

// Apagar um post: o formulário não tem JavaScript aqui, então ele envia direto
// — é o caminho sem script — e o aviso do c.Flash atravessa o redirect.
func TestUS2_ApagarAvisaNaPaginaSeguinte(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/blog/layouts").WantStatus(200).
		WantContains(`data-ui-confirm="Apagar este post?"`).
		WantContains("Não dá para desfazer.")
	c.postForm("/blog/layouts", "").WantStatus(303)
	c.Get("/blog").WantStatus(200).WantContains("ui-toast-success").WantContains("Post apagado")
	// Lido é gasto: a próxima página já não repete o aviso.
	if body := c.Get("/blog").WantStatus(200).Body.String(); strings.Contains(body, "Post apagado") {
		t.Fatal("o aviso apareceu duas vezes")
	}
}

func TestUS2_MethodNotAllowed(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Request("PUT", "/api/posts")
	if rec.Code != 405 || rec.Header().Get("Allow") != "GET, POST" {
		t.Fatalf("%d %q", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestUS2_FormPostRedirectGetWithCSRF(t *testing.T) {
	c := newClient(t, "prod")
	if rec := c.postForm("/blog/novo", "titulo=Sem+token", trilha.WithoutCSRF()); rec.Code != 403 {
		t.Fatal(rec.Code)
	}
	if _, ok := c.posts().Get("sem-token"); ok {
		t.Fatal("handler ran without CSRF")
	}
	// O formulário que a página tem, enviado como o navegador envia: o token
	// sai do campo, não do cabeçalho (#337).
	page := c.Get("/blog/novo").WantStatus(200)
	rec := c.SubmitForm(page, "form[action=/blog/novo]", url.Values{"titulo": {"Meu Post"}, "corpo": {"Texto"}})
	if rec.Code != 303 || rec.Header().Get("Location") != "/blog/meu-post" {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Location"))
	}
	c.Get("/blog/meu-post").WantStatus(200).WantContains(`<h1 class="ui-h1">Meu Post</h1>`, "<p>Texto</p>")
	// Cookie de um lado, campo de outro: o par não bate e a rota recusa.
	rec = c.postForm("/blog/novo", "titulo=x&_csrf=errado",
		trilha.WithoutCSRF(), trilha.WithCookie(trilha.CSRFCookie, strings.Repeat("t", 32)))
	if rec.Code != 403 {
		t.Fatal(rec.Code)
	}
	// Issue #27: o formulário volta com a mensagem ao lado do campo, no lugar
	// de um redirecionamento carregando o erro na URL.
	semTitulo := c.postForm("/blog/novo", "titulo=+&corpo=Texto")
	semTitulo.WantStatus(422).WantContains(`role="alert">obrigatório<`, `aria-invalid="true"`, `name="titulo"`)
	curto := c.postForm("/blog/novo", "titulo=ab&corpo=Texto")
	curto.WantStatus(422).WantContains("precisa ter ao menos 3 caracteres", `value="ab"`)
	if rec := c.postForm("/blog/meu-post", ""); rec.Code != 303 || rec.Header().Get("Location") != "/blog" {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := c.Get("/blog/meu-post"); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
}

func TestUS2_BodyTooLarge(t *testing.T) {
	c := newClient(t, "prod")
	big := `{"title":"` + strings.Repeat("x", 2<<20) + `"}`
	if rec := c.Request("POST", "/api/posts", trilha.WithBody("", big)); rec.Code != 413 {
		t.Fatal(rec.Code)
	}
}

// ---- US3: middleware --------------------------------------------------------

func TestUS3_AdminGuard(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/admin")
	if rec.Code != 302 || rec.Header().Get("Location") != "/login?next=/admin" {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec.Header().Get("Server-Timing") == "" {
		t.Fatal("root middleware should still run")
	}
	c.Get("/login").WantStatus(200).WantContains(`name="_csrf"`)
	if rec := c.postForm("/login", "usuario=admin&senha=errada"); rec.Code != 401 {
		t.Fatal(rec.Code)
	}
	rec = c.postForm("/login", "usuario=admin&senha=trilha&next=/admin")
	if rec.Code != 303 || rec.Header().Get("Location") != "/admin" || rec.Cookie("sessao") == nil {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Location"))
	}
	if !strings.Contains(rec.Cookie("sessao").Value, "|") {
		t.Fatalf("sessão sem assinatura: %q", rec.Cookie("sessao").Value)
	}
	c.Get("/admin").WantStatus(200).WantContains(`<h1 class="ui-h1">Olá, admin</h1>`, "2 posts publicados.")
	if rec := c.postForm("/login", "sair=1"); rec.Code != 303 {
		t.Fatal(rec.Code)
	}
	if rec := c.Get("/admin"); rec.Code != 302 {
		t.Fatal("logout should revoke access")
	}
}

func TestSetupSeededValues(t *testing.T) {
	c := newClient(t, "prod")
	var list []posts.Post
	_ = json.Unmarshal(c.Get("/api/posts").Body.Bytes(), &list)
	if len(list) != 2 {
		t.Fatal(len(list))
	}
}

func TestPublicAndTraversal(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/style.css")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=86400" {
		t.Fatal("Config() in setup.go not applied:", cc)
	}
	// Spec 177: a guessed version is not the file's; freezing it for a year
	// would keep the wrong CSS in the browser that clicked it.
	if cc := c.Get("/style.css?v=deadbeef").Header().Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Fatal("wrong ?v= cached as immutable:", cc)
	}
	// Um caminho sujo não passa por httptest.NewRequest: ele é montado aqui e
	// entregue direto ao handler.
	req := httptest.NewRequest("GET", "/x", nil)
	req.URL.Path = "/../go.mod"
	cru := httptest.NewRecorder()
	c.app.Handler().ServeHTTP(cru, req)
	if cru.Code == 200 {
		t.Fatal("traversal")
	}
}

func TestTrailingSlash(t *testing.T) {
	c := newClient(t, "prod")
	if rec := c.Get("/blog/"); rec.Code != 301 || rec.Header().Get("Location") != "/blog" {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Location"))
	}
}

// ---- 002: grupos de rota ---------------------------------------------------

func TestGroups_LayoutWithoutURLSegment(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/precos").WantStatus(200).WantContains(`<main id="conteudo"><div class="ui-container"><section class="marketing"><nav class="sub ui-nav">`, `<h1 class="ui-h1">Preços</h1>`, "<title>Preços · Trilha Blog</title>")
	c.Get("/sobre").WantStatus(200).WantContains(`<section class="marketing">`, `<h1 class="ui-h1">Sobre</h1>`)
	if rec := c.Get("/marketing-/precos"); rec.Code != 404 {
		t.Fatalf("group name must not be a URL segment: %d", rec.Code)
	}
}

func TestGroups_MiddlewareOrder(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/painel")
	rec.WantStatus(200).WantContains(`<section class="app" data-area="painel" data-trilha-nav="conteudo">`, `<h1 class="ui-h1">Painel</h1>`)
	if rec.Header().Get("X-Area") != "painel" || rec.Header().Get("Server-Timing") == "" {
		t.Fatalf("root and group middlewares must both run: %v", rec.Header())
	}
	if rec := c.Get("/precos"); rec.Header().Get("X-Area") != "" {
		t.Fatal("painel middleware leaked into marketing group")
	}
}

// Issue #23: a área do app navega no cliente, mas o servidor continua
// respondendo a página inteira — o link é um link, e o endereço é o mesmo.
func TestNavegacaoNoClienteDegradaSemScript(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/painel")
	rec.WantStatus(200).WantContains(`data-trilha-nav="conteudo"`, `<script src="/ui.nav.js`, `<a href="/relatorio">Relatório</a>`)
	// O mesmo endereço, pedido direto, devolve o documento inteiro: recarregar
	// ou abrir em outra aba dá a mesma página.
	direct := c.Get("/relatorio")
	direct.WantStatus(200).WantContains("<!doctype html>", `id="conteudo"`, "<title>Relatório · Trilha Blog</title>")
	// O post abre ao lado da lista num painel fora do <main> (#296): o link é
	// o do post, e a mesma rota responde só o corpo quando o painel pede.
	rec.WantContains(`<aside id="leitor"`, `role="complementary"`, `data-ui-sheet-open="leitor"`, `<script src="/ui.sheet.js`)
	frag := c.Get("/blog/ola-trilha", trilha.WithHeader("Trilha-Fragment", "leitor-body"))
	frag.WantStatus(200).WantContains(`<div class="ui-sheet-body" id="leitor-body"><h3>`)
	if strings.Contains(frag.Body.String(), "<!doctype") {
		t.Fatal("the panel's fragment came with the whole document")
	}
	// O arquivo do comportamento é servido como qualquer estático do projeto.
	if js := c.Get("/ui.nav.js"); js.Code != 200 || !strings.Contains(js.Body.String(), "data-trilha-nav") {
		t.Fatalf("ui.nav.js: %d", js.Code)
	}
}

// Issue #24: o anexo passa do limite global de 1 MiB porque a rota levantou o
// dela, e a mesma rota responde fragmento ou página conforme quem pergunta.
func TestUploadComProgressoDegradaSemScript(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/anexos")
	rec.WantStatus(200).WantContains(`data-trilha-upload="lista"`, `data-ui-dropzone=""`, `<ul class="ui-queue"`, `id="anexos"`, `id="lista"`, `<script src="/ui.upload.js`)

	// 2 MiB: acima do MaxBodyBytes padrão, dentro do que a rota permitiu.
	body, ct := multipart(t, "planilha.csv", strings.Repeat("a", 2<<20))
	frag := c.Request("POST", "/anexos", trilha.WithBody(ct, body), fragmento)
	frag.WantStatus(200).WantContains(`id="lista"`, "planilha.csv", "2,0 MB", "text/plain")
	if strings.Contains(frag.Body.String(), "<!doctype") {
		t.Fatal("o fragmento não pode vir com o documento inteiro")
	}

	// O mesmo envio sem JavaScript (sem o cabeçalho) volta para a página.
	body, ct = multipart(t, "sem-js.txt", "oi")
	plain := c.Request("POST", "/anexos", trilha.WithBody(ct, body))
	if plain.Code != 303 || plain.Header().Get("Location") != "/anexos" {
		t.Fatalf("envio normal deve redirecionar: %d %s", plain.Code, plain.Header().Get("Location"))
	}
	c.Get("/anexos").WantStatus(200).WantContains("sem-js.txt")

	// O limite continua valendo para o resto do app.
	huge := c.postForm("/blog/novo", strings.Repeat("x", 2<<20))
	if huge.Code == 200 {
		t.Fatal("o limite global tem de continuar de pé fora da rota de anexos")
	}
}

// Issue #28: o arquivo grande demais e o tipo mentido param no c.File, com a
// mensagem no campo e em português — não em 500 nem na lista.
func TestUploadRecusaTamanhoETipo(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/anexos")

	// Para a fila, a mensagem daquele arquivo vem em texto: a linha dele mostra
	// o que o servidor disse, e o resto da página não se mexe.
	body, ct := multipart(t, "grande.txt", strings.Repeat("a", 5<<20))
	grande := c.Request("POST", "/anexos", trilha.WithBody(ct, body), fragmento)
	grande.WantStatus(422).WantContains("no máximo 4 MB")
	if strings.Contains(grande.Body.String(), "<") {
		t.Fatalf("a fila espera texto, não HTML: %q", grande.Body.String())
	}

	// Um binário qualquer com nome de imagem: o tipo sai do conteúdo.
	body, ct = multipart(t, "foto.png", "\x00\x01\x02\x03rmnop\x00\xff")
	mentido := c.Request("POST", "/anexos", trilha.WithBody(ct, body), fragmento)
	mentido.WantStatus(422).WantContains("tipo de arquivo não permitido")

	// Sem script os arquivos vão todos juntos, e a página volta com a mensagem
	// na posição do arquivo que falhou.
	body, ct = multipartN(t, [2]string{"ok.txt", "oi"}, [2]string{"outro.png", "\x00\x01\x02\x03rmnop\x00\xff"})
	juntos := c.Request("POST", "/anexos", trilha.WithBody(ct, body))
	juntos.WantStatus(422).WantContains("arquivos[1]", "tipo de arquivo não permitido")
	if strings.Contains(c.Get("/anexos").Body.String(), "ok.txt") {
		t.Fatal("um arquivo recusado recusa o lote: nada entra pela metade")
	}

	if strings.Contains(c.Get("/anexos").Body.String(), "grande.txt") {
		t.Fatal("arquivo recusado não pode entrar na lista")
	}
}

// Issue #71: o anexo volta com nome seguro, tipo do conteúdo e nosniff — e o
// que o navegador rodaria em vez de mostrar não abre no visor.
func TestAnexoBaixaEAbre(t *testing.T) {
	c := newClient(t, "prod")
	body, ct := multipart(t, "relatório \"final\".txt", "linha um\n")
	c.Request("POST", "/anexos", trilha.WithBody(ct, body), fragmento).WantStatus(200)

	// A lista oferece baixar e, para o que abre, ver.
	c.Get("/anexos").WantStatus(200).WantContains(`href="/anexos/relat%C3%B3rio%20%22final%22.txt"`, "/ver\"")

	const url = "/anexos/relat%C3%B3rio%20%22final%22.txt"
	baixa := c.Get(url)
	baixa.WantStatus(200).WantContains("linha um")
	d := baixa.Header().Get("Content-Disposition")
	if !strings.HasPrefix(d, `attachment; filename="relat_rio _final_.txt"`) || !strings.Contains(d, "filename*=UTF-8''") {
		t.Fatalf("Content-Disposition %q", d)
	}
	if baixa.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("download sem nosniff")
	}

	ver := c.Get(url + "?ver=1")
	if !strings.HasPrefix(ver.Header().Get("Content-Disposition"), "inline; ") {
		t.Fatalf("?ver devia abrir no visor: %q", ver.Header().Get("Content-Disposition"))
	}

	c.Get("/anexos/nao-existe.txt").WantStatus(404)
}

// Issue #102: quem bloqueia o iframe é a resposta enquadrada, não a página. O
// c.Inline é o que diz que aquele documento pode ser mostrado dentro de uma
// página desta mesma origem — e o resto das respostas continua com DENY.
func TestPreviewMostraOArquivoNoLugar(t *testing.T) {
	c := newClient(t, "prod")
	body, ct := multipart(t, "nota.txt", "linha um\n")
	c.Request("POST", "/anexos", trilha.WithBody(ct, body), fragmento).WantStatus(200)

	tela := c.Get("/anexos/nota.txt/ver")
	tela.WantStatus(200).WantContains(
		`class="ui-preview"`,
		`<iframe class="ui-preview-frame" src="/anexos/nota.txt?ver=1"`,
		`title="nota.txt"`,
		// Texto fica com o sandbox; o PDF não, porque o visualizador do
		// navegador recusa rodar dentro de um.
		`sandbox="allow-same-origin"`,
		"Baixar",
		"Abrir em nova aba",
	)

	// A resposta enquadrada é a que precisa permitir: sem isto o quadro fica
	// branco e o console culpa o frame-ancestors do arquivo, não a página.
	arquivo := c.Get("/anexos/nota.txt?ver=1")
	if xfo := arquivo.Header().Get("X-Frame-Options"); xfo != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options do inline = %q", xfo)
	}
	if csp := arquivo.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'self'") {
		t.Fatalf("CSP do inline = %q", csp)
	}

	// E o download continua recusando ser enquadrado: a folga é do inline, não
	// da app inteira.
	baixa := c.Get("/anexos/nota.txt")
	if xfo := baixa.Header().Get("X-Frame-Options"); xfo != "DENY" {
		t.Fatalf("X-Frame-Options do attachment = %q", xfo)
	}
	if csp := baixa.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("CSP do attachment = %q", csp)
	}
}

// fragmento pede só o pedaço da página, como a fila do upload faz.
var fragmento = trilha.WithHeader("Trilha-Fragment", "lista")

// multipartN monta um corpo com vários arquivos no mesmo campo, como o
// navegador manda quando não há script para fazer a fila.
func multipartN(t *testing.T, files ...[2]string) (body, contentType string) {
	t.Helper()
	var sb strings.Builder
	w := multipartlib.NewWriter(&sb)
	for _, f := range files {
		fw, err := w.CreateFormFile("arquivos", f[0])
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(fw, f[1])
	}
	w.Close()
	return sb.String(), w.FormDataContentType()
}

// multipart monta um corpo multipart/form-data com um arquivo dentro. O token
// do CSRF vai no cabeçalho, posto pelo cliente.
func multipart(t *testing.T, name, content string) (body, contentType string) {
	t.Helper()
	var sb strings.Builder
	w := multipartlib.NewWriter(&sb)
	f, err := w.CreateFormFile("arquivos", name)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(f, content)
	w.Close()
	return sb.String(), w.FormDataContentType()
}

// ---- 002: html/template ---------------------------------------------------

func TestTemplatePageInsideLayouts(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/relatorio")
	rec.WantStatus(200).WantContains(`<section class="app" data-area="painel" data-trilha-nav="conteudo">`, "<h1>Relatório &lt;de posts&gt;</h1>", `<a href="/blog/layouts">Layouts aninhados</a>`, "<title>Relatório · Trilha Blog</title>")
}

func TestTemplateErrorIs500(t *testing.T) {
	c := newClient(t, "dev")
	c.Get("/relatorio?t=nao-existe").WantStatus(500).WantContains("<h1>Algo deu errado</h1>", "nao-existe")
}

// ---- 004: segurança -------------------------------------------------------

func TestSecurityHeadersOnExample(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/")
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "img-src 'self' data: https:") || rec.Header().Get("Permissions-Policy") == "" {
		t.Fatalf("csp=%q", csp)
	}
}

func TestSignedSessionCannotBeForged(t *testing.T) {
	c := newClient(t, "prod")
	forjada := trilha.WithCookie("sessao", "admin|9999999999|assinatura-falsa")
	if rec := c.Get("/admin", forjada); rec.Code != 302 {
		t.Fatalf("forged session accepted: %d", rec.Code)
	}
}

func TestAPIRateLimit(t *testing.T) {
	c := newClient(t, "prod")
	var last int
	for i := 0; i < 25; i++ {
		last = c.Get("/api/posts").Code
	}
	if last != 429 {
		t.Fatalf("expected 429 after burst, got %d", last)
	}
}

// Spec 014: as sondas e o endereço de métricas no app de exemplo.
func TestHealthProbesOnExample(t *testing.T) {
	c := newClient(t, "prod")
	live := c.Get("/_trilha/health/live")
	if live.Code != 200 || live.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %v", live.Code, live.Header())
	}
	ready := c.Get("/_trilha/health/ready")
	if ready.Code != 200 || !strings.Contains(ready.Body.String(), `"status":"pass"`) {
		t.Fatalf("%d %s", ready.Code, ready.Body.String())
	}
	// Anônimo em produção não vê o nome da verificação.
	if strings.Contains(ready.Body.String(), "posts") {
		t.Fatal("detalhe vazou: " + ready.Body.String())
	}
	// Sem posts, a prontidão falha e o balanceador tira o processo da roda.
	c.posts().Delete("ola-trilha")
	c.posts().Delete("layouts")
	time.Sleep(2100 * time.Millisecond) // o resultado fica em cache por 2s
	if rec := c.Get("/_trilha/health/ready"); rec.Code != 503 {
		t.Fatalf("prontidão deveria falhar sem posts: %d %s", rec.Code, rec.Body.String())
	}
	if rec := c.Get("/_trilha/health/live"); rec.Code != 200 {
		t.Fatal("vivacidade não pode cair junto com uma dependência")
	}
}

func TestMetricsOnExample(t *testing.T) {
	t.Setenv("TRILHA_METRICS", "/_trilha/metrics")
	t.Setenv("TRILHA_OBS_TOKEN", "0123456789abcdef0123456789abcdef")
	c := newClient(t, "prod")
	c.Get("/")
	c.Get("/blog")
	c.posts().Create("Métrica de domínio", "corpo")
	if rec := c.Get("/_trilha/metrics"); rec.Code != 401 {
		t.Fatalf("raspagem anônima: %d", rec.Code)
	}
	rec := c.Get("/_trilha/metrics", trilha.WithHeader("Authorization", "Bearer 0123456789abcdef0123456789abcdef"))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	for _, want := range []string{
		`trilha_requests_total{method="GET",route="/",status="200"}`,
		`trilha_requests_total{method="GET",route="/blog",status="200"}`,
		"blog_posts_total 1",
		"trilha_request_duration_seconds_bucket",
		"go_goroutines",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("falta %q", want)
		}
	}
}

// Ilha (#22): a página manda o formulário pronto e o módulo da ilha ao lado.
// O que prova a convenção é o que sobra sem script: o textarea, com nome e
// tudo, servido pelo servidor.
func TestIlhaDoEditorDegradaSemScript(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/blog/novo")
	body := rec.Body.String()
	for _, want := range []string{
		`data-trilha-island="/ilha-editor.js`,
		`data-trilha-props="{&#34;palavrasPorMinuto&#34;:200,&#34;rascunho&#34;:&#34;/blog/novo/rascunho&#34;}"`,
		`data-trilha-csrf="`,
		`<textarea class="ui-textarea" id="corpo" name="corpo" rows="6"></textarea>`,
		`data-info=""`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("falta %s na página:\n%s", want, body)
		}
	}
	// O carregador é inline e precisa do nonce da requisição, senão a CSP
	// padrão o recusa.
	nonce := rec.Header().Get("Content-Security-Policy")
	i := strings.Index(nonce, "'nonce-")
	if i < 0 {
		t.Fatal("sem nonce na CSP")
	}
	n := nonce[i+7 : i+7+strings.Index(nonce[i+7:], "'")]
	if !strings.Contains(body, `<script nonce="`+n+`">`) {
		t.Fatal("o carregador da ilha não levou o nonce da requisição")
	}
}

// Issue #25: a lista de posts vem do cache, e publicar não pode atrasar. O
// que o cache resolve (a segunda visita não vai ao banco) e o que ele não pode
// quebrar (quem publicou vê o post) cabem no mesmo teste.
func TestCacheDaListaDePosts(t *testing.T) {
	t.Setenv("TRILHA_METRICS", "/_trilha/metrics")
	t.Setenv("TRILHA_OBS_TOKEN", "0123456789abcdef0123456789abcdef")
	c := newClient(t, "prod")
	c.Get("/blog").WantStatus(200).WantContains(`href="/blog/layouts"`, "2 posts")
	c.Get("/blog").WantStatus(200).WantContains(`href="/blog/layouts"`)

	c.Get("/blog/novo")
	if rec := c.postForm("/blog/novo", "titulo=Cache+quente&corpo=x"); rec.Code != 303 {
		t.Fatalf("publicar: %d", rec.Code)
	}
	c.Get("/blog").WantStatus(200).WantContains(`href="/blog/cache-quente"`, "3 posts")

	rec := c.Get("/_trilha/metrics", trilha.WithHeader("Authorization", "Bearer 0123456789abcdef0123456789abcdef"))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`trilha_cache_hits_total{cache="posts"} 1`,
		`trilha_cache_misses_total{cache="posts"} 2`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("falta %q em\n%s", want, body)
		}
	}
}

// Issue #26: a página do post carrega a versão do dado, então um F5 devolve
// 304 e o corpo não viaja de novo. Republicar muda a versão e a página volta.
func TestPostRespondeComETag(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/blog/ola-trilha")
	tag := rec.Header().Get("ETag")
	if rec.Code != 200 || tag == "" {
		t.Fatalf("%d %q", rec.Code, tag)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "private") {
		t.Fatalf("página de post sem private: %q", cc)
	}

	again := c.Get("/blog/ola-trilha", trilha.WithHeader("If-None-Match", tag))
	if again.Code != 304 || again.Body.Len() != 0 {
		t.Fatalf("revalidação: %d, %d bytes", again.Code, again.Body.Len())
	}

	c.posts().Create("Ola Trilha", "outro corpo")
	novo := c.Get("/blog/ola-trilha", trilha.WithHeader("If-None-Match", tag))
	if novo.Code != 200 || !strings.Contains(novo.Body.String(), "outro corpo") {
		t.Fatalf("depois de republicar: %d", novo.Code)
	}
}

// #29 — o preflight do painel de outra origem é respondido pelo framework, e
// quem não está na lista não passa dele.
func TestCORSDoPainel(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Request("OPTIONS", "/api/posts",
		trilha.WithHeader("Origin", "https://painel.exemplo.com"),
		trilha.WithHeader("Access-Control-Request-Method", "POST"))
	if rec.Code != 204 {
		t.Fatalf("preflight = %d, quero 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://painel.exemplo.com" {
		t.Errorf("allow-origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Max-Age"); got != "600" {
		t.Errorf("max-age = %q", got)
	}
	rec = c.Request("OPTIONS", "/api/posts",
		trilha.WithHeader("Origin", "https://atacante.net"),
		trilha.WithHeader("Access-Control-Request-Method", "POST"))
	if rec.Code != 403 || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("origem de fora: %d %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}
	// A leitura simples do painel continua funcionando, agora com o cabeçalho.
	rec = c.Get("/api/posts", trilha.WithHeader("Origin", "https://painel.exemplo.com"))
	if rec.Code != 200 || rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Errorf("GET do painel: %d sem allow-origin", rec.Code)
	}
}

// #30 — o erro da API é problem+json, com o type e o membro de extensão que o
// handler escolheu.
func TestProblemJSONDaAPI(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.PostJSON("/api/posts", map[string]string{"title": "Repetido", "body": "b"})
	if rec.Code != 201 {
		t.Fatalf("primeiro POST = %d", rec.Code)
	}
	rec = c.PostJSON("/api/posts", map[string]string{"title": "Repetido", "body": "b"})
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), trilha.ProblemMediaType) {
		t.Fatalf("content-type = %q", rec.Header().Get("Content-Type"))
	}
	rec.WantStatus(409).WantContains(`"type":"https://trilha.dev/probs/slug-em-uso"`, `"slug":"repetido"`, `"instance":"/api/posts"`)
	// A validação continua respondendo fields, no mesmo corpo.
	c.Request("POST", "/api/posts", trilha.WithBody("", `{"title":""}`)).WantStatus(422).WantContains(`"fields":{"title":"obrigatório"}`)
}

// #56 e #53 — a rota de papel misto do painel. A leitura é de quem chegou, a
// escrita é de quem entrou, e a regra da escrita mora em middleware.go, não na
// primeira linha do handler. A recusa sai com a cara do app.
func TestPainelPOSTGuardadoPorMetodo(t *testing.T) {
	c := newClient(t, "prod")
	// O middleware do POST não toca no GET: a leitura segue aberta.
	c.Get("/painel").WantStatus(200).WantContains(`<h1 class="ui-h1">Painel</h1>`, `name="meta"`)
	// Sem sessão, o POST para na regra do grupo e o 403 é a página do app.
	rec := c.postForm("/painel", "meta=20")
	rec.WantStatus(403).WantContains("<h1>Sem acesso</h1>", "<title>Sem acesso · Trilha Blog</title>",
		"só quem entrou pode mudar a meta do mês", `href="/login?next=/painel"`)
	// Depois de entrar, o mesmo POST passa e o painel mostra a meta nova.
	if rec := c.postForm("/login", "usuario=admin&senha=trilha"); rec.Code != 303 {
		t.Fatalf("login: %d", rec.Code)
	}
	if rec := c.postForm("/painel", "meta=20"); rec.Code != 303 {
		t.Fatalf("POST autorizado: %d %s", rec.Code, rec.Body.String())
	}
	c.Get("/painel").WantStatus(200).WantContains("de 20")
}

// Spec 046 (#55): dois apps no mesmo processo não enxergam as dependências um
// do outro. É o que o estado de pacote impedia — e é o formato de qualquer
// suíte que sobe um servidor por teste.
func TestDoisAppsNoMesmoProcesso(t *testing.T) {
	um := newClient(t, "prod")
	dois := newClient(t, "prod")
	um.posts().Create("Só no primeiro", "corpo")

	if _, ok := dois.posts().Get("so-no-primeiro"); ok {
		t.Fatal("o segundo app enxergou o post do primeiro")
	}
	if body := dois.Get("/blog").Body.String(); strings.Contains(body, "Só no primeiro") {
		t.Fatal("a lista do segundo app trouxe o post do primeiro")
	}
	if body := um.Get("/blog").Body.String(); !strings.Contains(body, "Só no primeiro") {
		t.Fatal("o primeiro app perdeu o próprio post")
	}
}

// #75 — /.well-known/ é a exceção do ponto no começo do nome: a pasta vira
// rota como qualquer outra, e a URL que a RFC 9116 exige responde de verdade.
func TestWellKnownSecurityTxt(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/.well-known/security.txt")
	rec.WantStatus(200).WantContains("Contact: mailto:")
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/plain") {
		t.Errorf("content-type %q", ct)
	}
}

// #76/#78 — o documento do /.well-known/ é buscado de outra origem, e a
// política é dele: o preflight responde aqui sem que as outras 14 rotas do blog
// deixem de ser de mesma origem.
func TestWellKnownRespondePreflight(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Request("OPTIONS", "/.well-known/security.txt",
		trilha.WithHeader("Origin", "https://cliente.exemplo.com"),
		trilha.WithHeader("Access-Control-Request-Method", "GET"))
	rec.WantStatus(204).WantHeader("Access-Control-Allow-Origin", "*")

	doc := c.Get("/.well-known/security.txt", trilha.WithHeader("Origin", "https://cliente.exemplo.com"))
	doc.WantStatus(200).WantHeader("Access-Control-Allow-Origin", "*")

	// A rota vizinha continua fechada, que é a razão de a política ser por rota.
	if got := c.Get("/api/posts", trilha.WithHeader("Origin", "https://cliente.exemplo.com")).
		Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("a API do blog ganhou a política do documento: %q", got)
	}
}

// A casca velha em html/template com o miolo novo em h: o nonce e o token de
// CSRF chegam ao template só pelo *http.Request, sem middleware do app.
func TestUS2_CascaAntigaComMioloNovo(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/legado").WantStatus(200)
	body := rec.Body.String()
	nonce := entre(t, body, `<script nonce="`, `"`)
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "'nonce-"+nonce+"'") {
		t.Fatalf("nonce %q fora da CSP %q", nonce, rec.Header().Get("Content-Security-Policy"))
	}
	// O token chega mascarado (BREACH, 0.157.0): é o segredo do cookie com um
	// pad novo, nunca o segredo à vista. Que a checagem o aceita, a suíte do
	// framework prova (TestCSRFTokenMaskedPerResponse).
	token := entre(t, body, `<meta name="csrf-token" content="`, `"`)
	if ck := rec.Cookie(trilha.CSRFCookie); ck == nil || !strings.HasPrefix(token, "m.") || strings.Contains(token, ck.Value) {
		t.Fatalf("o token do template não é o do cookie mascarado: %q", token)
	}
	// O miolo em h entrou no slot da casca, e a casca não vazou o marcador.
	if !strings.Contains(body, `<main id="legado-conteudo">`) || !strings.Contains(body, "Tela nova, casca velha") {
		t.Fatal(body)
	}
	if strings.Contains(body, "trilha-slot-") {
		t.Fatal("o marcador do slot vazou para a página")
	}
	c.postForm("/legado", "nome=Ana").WantStatus(303)
	c.Get("/legado").WantStatus(200).WantContains("Salvo Ana")
}

// #43 — Kind é herdado pela subárvore. A escrita de /legado/apagar mora num
// route.go, que nasce API e não confere o token; ela só cobra CSRF porque
// app/legado-/kind.go diz que aquele ramo é de páginas, uma linha acima de
// todas as folhas. Sem a herança essa rota responderia 200 a um formulário de
// outro site, em silêncio.
func TestUS3_KindHerdadoLigaOCSRFNoRouteGo(t *testing.T) {
	c := newClient(t, "prod")
	c.Get("/legado").WantStatus(200).WantContains(`action="/legado/apagar"`)
	if rec := c.postForm("/legado/apagar", "", trilha.WithoutCSRF()); rec.Code != 403 {
		t.Fatalf("escrita em route.go sem token: %d", rec.Code)
	}
	c.postForm("/legado/apagar", "").WantStatus(303)
	c.Get("/legado").WantStatus(200).WantContains("Apagado")
}

// entre devolve o que está entre dois pedaços de texto, ou falha o teste.
func entre(t *testing.T, s, abre, fecha string) string {
	t.Helper()
	i := strings.Index(s, abre)
	if i < 0 {
		t.Fatalf("não achei %q", abre)
	}
	rest := s[i+len(abre):]
	j := strings.Index(rest, fecha)
	if j < 0 {
		t.Fatalf("não achei %q depois de %q", fecha, abre)
	}
	return rest[:j]
}

// Spec 057 (#83) — o teto da interatividade. Arrastar é estado contínuo no
// cliente, então há uma ilha; mas a ilha não é dona dos dados, e a página
// continua servindo sem ela.
func TestOrdemDosPostsAtravessaOTeto(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/blog/ordem")
	rec.WantStatus(200).WantContains(
		`data-trilha-island="/ilha-ordem.js`, // a ilha desta página (o Asset versiona a URL)
		`name="ordem"`,                       // o campo escondido que ela escreve
		`name="mover"`,                       // e o caminho sem ponteiro, que sobrevive a ela
	)

	padrao := c.posts().All()
	if len(padrao) < 2 {
		t.Fatalf("o exemplo precisa de dois posts para ter ordem: %d", len(padrao))
	}
	invertida := make([]string, 0, len(padrao))
	for i := len(padrao) - 1; i >= 0; i-- {
		invertida = append(invertida, padrao[i].Slug)
	}

	// O que a ilha faria: a ordem inteira num campo só.
	if rec := c.postForm("/blog/ordem", "ordem="+strings.Join(invertida, ",")); rec.Code != 303 {
		t.Fatalf("salvar a ordem: %d", rec.Code)
	}
	if got := c.posts().All()[0].Slug; got != invertida[0] {
		t.Fatalf("primeiro post = %q, queria %q", got, invertida[0])
	}

	// O que o botão faz sem script: um passo, e o handler é o mesmo.
	segundo := invertida[1]
	if rec := c.postForm("/blog/ordem", "ordem="+strings.Join(invertida, ",")+"&mover=cima:"+segundo); rec.Code != 303 {
		t.Fatalf("mover uma linha: %d", rec.Code)
	}
	if got := c.posts().All()[0].Slug; got != segundo {
		t.Fatalf("depois de subir, primeiro = %q, queria %q", got, segundo)
	}

	// Um slug que não existe não inventa post nem derruba a rota.
	if rec := c.postForm("/blog/ordem", "ordem=nao-existe,"+segundo); rec.Code != 303 {
		t.Fatalf("slug desconhecido: %d", rec.Code)
	}
	if n := len(c.posts().All()); n != len(padrao) {
		t.Fatalf("a lista mudou de tamanho: %d, queria %d", n, len(padrao))
	}
}

// A listagem é uma convenção nova (spec 057): o estado inteiro vive na URL, a
// ordem só aceita coluna declarada e o fragmento troca sem recarregar.
func TestListagemComDataTable(t *testing.T) {
	documentos.Reset()
	c := newClient(t, "prod")
	// Spec 132 (#175): o app fala português (Locale pt-BR em setup.go), então
	// as palavras do próprio kit — o botão de filtro, a contagem — têm que
	// acompanhar, não só o texto que a tela escreve.
	c.Get("/documentos").WantStatus(200).WantContains(`class="ui-list" id="lista"`,
		"23 resultados", "Filtrar", `data-trilha-target="lista"`, "Documentos recebidos")

	// Ordenar por uma coluna declarada marca a coluna e inverte o link; a
	// página volta para a primeira, senão a ordem nova cai numa página que
	// não existe mais.
	ord := c.Get("/documentos?sort=tamanho&dir=desc&tipo=nota")
	ord.WantStatus(200).WantContains(`aria-sort="descending"`, `href="?dir=asc&amp;sort=tamanho&amp;tipo=nota"`)
	if strings.Contains(ord.Body.String(), "page=") {
		t.Fatal("o link de ordenação levou a página junto")
	}

	// Coluna que ninguém declarou não é 500: é uma URL torta, e a lista
	// responde sem ordem nenhuma.
	if b := c.Get("/documentos?sort=senha").WantStatus(200).Body.String(); strings.Contains(b, "aria-sort") {
		t.Fatal("ordenou por uma coluna que a tela não declarou")
	}

	// O fragmento é só a tabela — a mesma rota, o mesmo handler.
	frag := c.Get("/documentos?per_page=5&page=2", trilha.WithHeader("Trilha-Fragment", "lista"))
	frag.WantStatus(200).WantContains(`class="ui-list" id="lista"`, `<span aria-current="page">2</span>`)
	if b := frag.Body.String(); strings.Contains(b, "<html") || strings.Contains(b, "ui-h1") {
		t.Fatal("o fragmento veio com a página em volta")
	}
}

// O fragmento vivo: o ui.Poll pede o mesmo pedaço, e o servidor manda parar
// quando não há mais o que esperar.
func TestFilaViva(t *testing.T) {
	documentos.Reset()
	c := newClient(t, "prod")
	c.Get("/documentos").WantStatus(200).WantContains(`id="fila" data-trilha-poll="2s"`, `src="/ui.live.js?v=`)

	var res *trilha.TestResponse
	for i := 0; i < 40 && (res == nil || res.Header().Get("Trilha-Poll") != "stop"); i++ {
		res = c.Get("/documentos", trilha.WithHeader("Trilha-Fragment", "fila")).WantStatus(200)
	}
	if res.Header().Get("Trilha-Poll") != "stop" {
		t.Fatal("a fila nunca acabou; o polling ia ficar pedindo para sempre")
	}
	if b := res.Body.String(); !strings.Contains(b, "Fila vazia") || strings.Contains(b, "<html") {
		t.Fatalf("último fragmento: %s", b)
	}
}

// Spec 066: a ilha fala com o servidor pelo island.post, e o que ela ouve de
// volta é o que o formulário ouviria: 422 com os erros por campo, 200 com a
// resposta da rota. O token vai no cabeçalho porque o cookie é HttpOnly.
func TestRascunhoDaIlhaResponde(t *testing.T) {
	c := newClient(t, "prod")
	rec := c.Get("/blog/novo")
	body := rec.Body.String()
	tok := regexp.MustCompile(`data-trilha-csrf="([^"]+)"`).FindStringSubmatch(body)
	if tok == nil {
		t.Fatalf("a ilha não levou o token:\n%s", body)
	}
	token := html.UnescapeString(tok[1])

	post := func(payload string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/blog/novo/rascunho", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", token)
		for _, ck := range rec.Result().Cookies() {
			req.AddCookie(ck)
		}
		out := httptest.NewRecorder()
		c.app.Handler().ServeHTTP(out, req)
		return out
	}

	// Sem o token, a rota nem chega ao handler.
	sem := httptest.NewRequest("POST", "/blog/novo/rascunho", strings.NewReader(`{"titulo":"Um título","corpo":"ok"}`))
	sem.Header.Set("Content-Type", "application/json")
	semRec := httptest.NewRecorder()
	c.app.Handler().ServeHTTP(semRec, sem)
	if semRec.Code != http.StatusForbidden {
		t.Fatalf("rascunho sem CSRF: %d", semRec.Code)
	}

	ruim := post(`{"titulo":"ab","corpo":""}`)
	if ruim.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d: %s", ruim.Code, ruim.Body)
	}
	var problema struct {
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal(ruim.Body.Bytes(), &problema); err != nil {
		t.Fatal(err)
	}
	if problema.Fields["titulo"] == "" || problema.Fields["corpo"] == "" {
		t.Fatalf("os erros por campo são o que a ilha mostra: %s", ruim.Body)
	}

	bom := post(`{"titulo":"Um título","corpo":"duas palavras aqui"}`)
	if bom.Code != http.StatusOK {
		t.Fatalf("status %d: %s", bom.Code, bom.Body)
	}
	var salvo struct {
		Palavras int    `json:"palavras"`
		SalvoEm  string `json:"salvoEm"`
	}
	if err := json.Unmarshal(bom.Body.Bytes(), &salvo); err != nil {
		t.Fatal(err)
	}
	if salvo.Palavras != 3 || salvo.SalvoEm == "" {
		t.Fatalf("resposta do rascunho: %+v", salvo)
	}
}

// multipartCampo é o multipart com o nome do campo escolhido: a rota da
// planilha recebe um arquivo em "arquivo", não a fila de "arquivos".
func multipartCampo(t *testing.T, campo, name, content string) (body, contentType string) {
	t.Helper()
	var sb strings.Builder
	w := multipartlib.NewWriter(&sb)
	f, err := w.CreateFormFile(campo, name)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(f, content)
	w.Close()
	return sb.String(), w.FormDataContentType()
}

// Issue #109: a planilha dos dois lados. O que o GET baixa, o POST aceita de
// volta — que é o caminho real: a pessoa exporta, edita no Excel e sobe.
func TestPlanilhaExportaEImporta(t *testing.T) {
	documentos.Reset()
	c := newClient(t, "prod")

	rec := c.Get("/documentos/planilha")
	rec.WantStatus(200).WantContains("Documento;Tipo;Bytes;Status", "\ufeff")
	if d := rec.Header().Get("Content-Disposition"); !strings.Contains(d, `filename="documentos.csv"`) {
		t.Fatalf("nome do arquivo: %q", d)
	}

	// A planilha de volta com duas linhas novas, no formato que o próprio
	// export escreveu.
	arquivo := "\ufeffDocumento;Tipo;Bytes;Status\r\ncontrato-2026.pdf;contrato;2048;fila\r\n"
	body, ct := multipartCampo(t, "arquivo", "planilha.csv", arquivo)
	env := c.Request("POST", "/documentos/planilha", trilha.WithBody(ct, body))
	if env.Code != 303 {
		t.Fatalf("importação boa deve redirecionar: %d %s", env.Code, env.Body.String())
	}
	c.Get("/documentos?q=contrato-2026").WantStatus(200).WantContains("contrato-2026.pdf")

	// E a planilha com uma célula inválida diz qual linha e qual coluna, em vez
	// de "erro no arquivo".
	ruim := "Documento;Tipo;Bytes\r\n;xisto;2048\r\n"
	body, ct = multipartCampo(t, "arquivo", "planilha.csv", ruim)
	erro := c.Request("POST", "/documentos/planilha", trilha.WithBody(ct, body))
	erro.WantStatus(422).WantContains("Documento", "Tipo", "obrigatório", "opção inválida", ">2<")
}

// Issue #98: a parte cara da tela não segura a página. O GET responde com o
// placeholder e o fragmento chega numa segunda requisição — e o link do
// <noscript> aponta para a mesma rota, que responde como página.
func TestDeferServeAPaginaSemAParteLenta(t *testing.T) {
	documentos.Reset()
	c := newClient(t, "prod")

	pagina := c.Get("/documentos")
	pagina.WantStatus(200).WantContains(
		`id="resumo" data-trilha-defer="" data-trilha-src="/documentos/resumo"`,
		`data-trilha-defer-wait=""`,
		`class="ui-skeleton" aria-hidden="true" style="height: 9rem"`,
		`<noscript><a href="/documentos/resumo"`,
		`data-trilha-defer-fail="" hidden`,
		"Tentar de novo",
	)
	if strings.Contains(pagina.Body.String(), `class="ui-card-title">Resumo<`) {
		t.Fatal("o bloco lento veio junto com a página; o Defer não adiantou nada")
	}

	// O fragmento: só o bloco, com o id que vai ser trocado.
	frag := c.Request("GET", "/documentos/resumo", trilha.WithHeader("Trilha-Fragment", "resumo"))
	frag.WantStatus(200).WantContains(`id="resumo"`, "Resumo", "ainda na fila")
	if strings.Contains(frag.Body.String(), "<!doctype") {
		t.Fatal("o fragmento não pode vir com o documento inteiro")
	}

	// E a mesma rota sem o cabeçalho é uma página, que é para onde o link do
	// <noscript> leva.
	c.Get("/documentos/resumo").WantStatus(200).WantContains("<!doctype", "Resumo dos documentos")
}

// A cópia do kit em public/ é o que o navegador baixa. Quando ela fica para
// trás do que o pacote embute, o atributo existe no HTML e o comportamento não
// — e o exemplo passa a mostrar uma versão do kit que ninguém mais tem. O
// local-login já tinha essa guarda para um arquivo; aqui ela vale para todos,
// porque foi o ui.css do blog, parado desde a spec 064, que mostrou que uma
// guarda por arquivo não cobre a estante.
func TestCopiaDoKitEstaAtualizada(t *testing.T) {
	nomes, err := filepath.Glob("public/ui*")
	if err != nil {
		t.Fatal(err)
	}
	if len(nomes) < 5 {
		t.Fatalf("o exemplo devia carregar a cópia do kit: %v", nomes)
	}
	for _, nome := range nomes {
		b, err := os.ReadFile(nome)
		if err != nil {
			t.Fatal(err)
		}
		// A cópia sai com um cabeçalho de versão do `trilha ui` na frente; o
		// que tem de bater é o corpo.
		if !bytes.Contains(b, ui.Asset(filepath.Base(nome))) {
			t.Errorf("%s está desatualizado: rode `cd examples/blog && trilha ui --force`", nome)
		}
	}
}

// #114 — o anexo agora mora no blob: a chave é o digest do conteúdo, o mesmo
// arquivo duas vezes ocupa espaço uma vez, e o nome do cliente nunca vira
// caminho.
func TestAnexoVaiParaOBlob(t *testing.T) {
	// A lista é global ao processo, como o store de um app de verdade: sem
	// isto o teste conta o que os outros subiram.
	anexos.Reset()
	c := newClient(t, "prod")

	body, ct := multipart(t, "../../etc/passwd", "conteúdo do arquivo")
	c.Request("POST", "/anexos", trilha.WithBody(ct, body), fragmento).WantStatus(200)

	lista := anexos.All()
	if len(lista) != 1 {
		t.Fatalf("anexos = %d", len(lista))
	}
	a := lista[0]
	// A chave é o digest, em dois níveis — e não tem nada do nome.
	if strings.Contains(a.Chave, "passwd") || strings.Contains(a.Chave, "..") {
		t.Fatalf("chave = %q", a.Chave)
	}
	if !strings.HasSuffix(a.Chave, ".txt") || strings.Count(a.Chave, "/") != 2 {
		t.Fatalf("formato da chave = %q", a.Chave)
	}

	// O mesmo conteúdo com outro nome é a mesma chave.
	body2, ct2 := multipart(t, "outro-nome.txt", "conteúdo do arquivo")
	c.Request("POST", "/anexos", trilha.WithBody(ct2, body2), fragmento).WantStatus(200)
	todos := anexos.All()
	if len(todos) != 2 || todos[0].Chave != todos[1].Chave {
		t.Fatalf("deduplicação: %q %q", todos[0].Chave, todos[1].Chave)
	}

	// E a entrega vem do blob, com o nome saneado e o tipo lido do conteúdo.
	rec := c.Get("/anexos/" + url.PathEscape(a.Nome))
	rec.WantStatus(200).WantContains("conteúdo do arquivo")
	if d := rec.Header().Get("Content-Disposition"); !strings.Contains(d, "attachment") {
		t.Fatalf("Content-Disposition = %q", d)
	}
}

// #142 — o assistente da área do app. Ele é montado uma vez no layout, o
// launcher é um link antes de ser um botão, e o que a página sabe — a rota —
// viaja com a pergunta até o servidor.
func TestAssistenteDaAreaDoApp(t *testing.T) {
	c := newClient(t, "prod")

	// Montado no layout: está em todas as telas da área, com a dica da rota.
	c.Get("/painel").WantStatus(200).WantContains(
		`aria-expanded="false"`,
		`aria-controls="assistant-dialog"`,
		`href="/assistente"`,
		"Perguntando sobre o painel",
		`<input type="hidden" name="ctx.rota" value="/painel">`,
	)
	c.Get("/relatorio").WantStatus(200).WantContains("Perguntando sobre o relatório",
		`<input type="hidden" name="ctx.rota" value="/relatorio">`)

	// Sem JavaScript o link é um link: a mesma conversa como página.
	c.Get("/assistente").WantStatus(200).WantContains(
		`<h1 class="ui-h1">Assistente</h1>`, `data-trilha-chat="/assistente"`)

	// Perguntar é escrever, e escrever nesta área é de quem entrou: o mesmo
	// MiddlewarePOST que guarda a meta do mês guarda o assistente.
	c.postForm("/assistente", "message=onde+estou%3F").WantStatus(403)
	if rec := c.postForm("/login", "usuario=admin&senha=trilha"); rec.Code != 303 {
		t.Fatalf("login: %d", rec.Code)
	}

	// E o contexto chega à rota pelos dois caminhos. Primeiro o do formulário,
	// que é o que um navegador sem script manda.
	c.postForm("/assistente", "message=onde+estou%3F&ctx.rota=%2Fpainel").
		WantStatus(200).WantContains("a partir de", "/painel")

	// Depois o do script, que pede o stream e recebe os mesmos eventos que o
	// ui.chat.js já sabe ler.
	rec := c.postForm("/assistente", "message=onde+estou%3F&ctx.rota=%2Frelatorio",
		trilha.WithHeader("Accept", "text/event-stream"))
	rec.WantStatus(200).WantContains("event: text", "event: done", "/relatorio")
}

// #152 — a /api é também um servidor MCP em /mcp: as ferramentas nascem das
// rotas e do openapi.json embutido, e chamar uma é chamar a rota.
func TestAPIComoFerramentasMCP(t *testing.T) {
	c := newClient(t, "prod")
	hs := httptest.NewServer(c.app.Handler())
	defer hs.Close()
	cl, err := mcp.Dial(context.Background(), mcp.HTTP(hs.URL+"/mcp", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()
	tools, err := cl.ListTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range tools {
		names = append(names, tl.Name)
	}
	if got := strings.Join(names, " "); got != "deleteApiPostsId getApiPosts getApiPostsId postApiPosts" {
		t.Fatalf("ferramentas: %s", got)
	}
	// A descrição e o esquema vêm do documento, não de um segundo cadastro.
	for _, tl := range tools {
		if tl.Name == "postApiPosts" && !strings.Contains(string(tl.InputSchema), `"title"`) {
			t.Fatalf("postApiPosts sem o campo title: %s", tl.InputSchema)
		}
	}
	res, err := cl.CallTool(context.Background(), "getApiPosts", nil)
	if err != nil || res.IsError {
		t.Fatal(err, res)
	}
	if want := strings.TrimSpace(c.Get("/api/posts").Body.String()); res.Text() != want {
		t.Fatalf("a ferramenta não respondeu o que a rota responde:\n%s\n%s", res.Text(), want)
	}
	res, err = cl.CallTool(context.Background(), "postApiPosts", json.RawMessage(`{"title": "Via MCP", "body": "b"}`))
	if err != nil || res.IsError {
		t.Fatal(err, res)
	}
	c.Get("/api/posts/via-mcp").WantStatus(200).WantContains(`"title":"Via MCP"`)
	// Um id que não existe é o mesmo 404 da rota, dentro do resultado.
	res, _ = cl.CallTool(context.Background(), "getApiPostsId", json.RawMessage(`{"id": "nada"}`))
	if !res.IsError || !strings.Contains(res.Text(), "404") && !strings.Contains(res.Text(), "Not Found") {
		t.Fatalf("esperava o 404 da rota: %+v", res)
	}
}

// MCP 2026-07-28 na mesma rota /mcp: um cliente da revisão nova descobre,
// lista e chama sem initialize e sem sessão, com a versão no _meta de cada
// pedido e os cabeçalhos que a espelham. O cliente antigo do teste acima
// continua funcionando no mesmo endereço.
func TestMCPRevisaoNovaSemSessao(t *testing.T) {
	c := newClient(t, "prod")
	hs := httptest.NewServer(c.app.Handler())
	defer hs.Close()
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"teste","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}`
	pede := func(metodo, nome, params string) (*http.Response, map[string]any) {
		t.Helper()
		corpo := `{"jsonrpc":"2.0","id":1,"method":"` + metodo + `","params":{` + params + meta + `}}`
		req, _ := http.NewRequest("POST", hs.URL+"/mcp", strings.NewReader(corpo))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2026-07-28")
		req.Header.Set("Mcp-Method", metodo)
		if nome != "" {
			req.Header.Set("Mcp-Name", nome)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var r map[string]any
		_ = json.NewDecoder(res.Body).Decode(&r)
		return res, r
	}

	res, r := pede("server/discover", "", "")
	if res.StatusCode != 200 || res.Header.Get("Mcp-Session-Id") != "" {
		t.Fatalf("discover: %d sessão=%q %v", res.StatusCode, res.Header.Get("Mcp-Session-Id"), r)
	}
	// O que o servidor anuncia é o que o pacote diz que fala, a nova primeiro.
	if v, quero := fmt.Sprint(r["result"].(map[string]any)["supportedVersions"]), fmt.Sprint(mcp.SupportedVersions()); v != quero || mcp.SupportedVersions()[0] != "2026-07-28" {
		t.Fatalf("versões: %s, quero %s", v, quero)
	}

	// As ferramentas dependem de quem pergunta, então a lista é privada e
	// não fica em cache.
	_, r = pede("tools/list", "", "")
	lista := r["result"].(map[string]any)
	if lista["cacheScope"] != "private" || lista["ttlMs"].(float64) != 0 || len(lista["tools"].([]any)) != 4 {
		t.Fatalf("tools/list: %v", lista)
	}

	res, r = pede("tools/call", "postApiPosts", `"name":"postApiPosts","arguments":{"title":"Via MCP novo","body":"b"},`)
	if res.StatusCode != 200 || r["result"].(map[string]any)["isError"] != false {
		t.Fatalf("tools/call: %d %v", res.StatusCode, r)
	}
	c.Get("/api/posts/via-mcp-novo").WantStatus(200).WantContains(`"title":"Via MCP novo"`)

	// O cabeçalho que diverge do corpo é recusado antes de a rota rodar.
	res, r = pede("tools/call", "getApiPosts", `"name":"deleteApiPostsId","arguments":{"id":"via-mcp-novo"},`)
	if res.StatusCode != 400 || r["error"].(map[string]any)["code"].(float64) != -32020 {
		t.Fatalf("cabeçalho divergente: %d %v", res.StatusCode, r)
	}
	c.Get("/api/posts/via-mcp-novo").WantStatus(200)
}

// #268 — a tela de coleta declara `var Offline = true`, e é isso que o
// service worker recebe: a lista sai do app, não de um arquivo escrito à mão.
func TestRotasOfflineSaemDaConvencao(t *testing.T) {
	c := newClient(t, "prod")
	rotas := c.app.OfflineRoutes()
	if len(rotas) != 1 || rotas[0] != "/coleta" {
		t.Fatalf("OfflineRoutes() = %v", rotas)
	}
	// E a página manda a lista para o navegador junto com a versão do kit.
	corpo := c.Get("/coleta").WantStatus(200).Body.String()
	for _, quero := range []string{
		`data-ui-offline-routes="/coleta"`, "ui.offline.js",
		`data-trilha-offline=""`, `name="_idempotency_key"`, `data-ui-outbox=""`,
	} {
		if !strings.Contains(corpo, quero) {
			t.Fatalf("a tela não tem %q:\n%s", quero, corpo)
		}
	}
}

// O reenvio do outbox chega com a mesma chave: uma anotação só, e a segunda
// resposta é igual à primeira.
func TestColetaReenviadaNaoDuplica(t *testing.T) {
	c := newClient(t, "prod")
	campos := "_idempotency_key=chave-do-aparelho&_queued_at=2026-01-02T03%3A04%3A05Z&texto=poste+4+sem+placa"
	primeira := c.postForm("/coleta", campos).WantStatus(303)
	segunda := c.postForm("/coleta", campos).WantStatus(303)
	if primeira.Header().Get("Location") != segunda.Header().Get("Location") {
		t.Fatalf("o reenvio foi respondido de outro jeito: %q e %q",
			primeira.Header().Get("Location"), segunda.Header().Get("Location"))
	}
	tela := c.Get("/coleta").WantStatus(200).Body.String()
	if n := strings.Count(tela, "poste 4 sem placa"); n != 1 {
		t.Fatalf("a anotação aparece %d vezes:\n%s", n, tela)
	}
}

// #270 — /idiomas é o posto de atendimento: a mesma página no idioma de quem
// pergunta. Aqui estão as fontes da negociação e a cadeia de fallback do
// catálogo, contra o app de verdade.
func TestIdiomaDoPedidoEMensagensDoApp(t *testing.T) {
	c := newClient(t, "prod")
	// Sem dizer nada: o padrão, que é o primeiro de Config.Locales.
	c.Get("/idiomas").WantStatus(200).WantContains("Atendimento ao migrante", "3 protocolos abertos")
	// O navegador pede francês.
	c.Get("/idiomas", trilha.WithHeader("Accept-Language", "fr-CA,fr;q=0.9")).
		WantStatus(200).WantContains("Service aux migrants", "3 dossiers ouverts")
	// A pessoa clica no link do crioulo: a tela traduzida sai em crioulo e o
	// que o crioulo não traduziu cai no francês, nunca na chave crua.
	rec := c.Get("/idiomas?lang=ht")
	rec.WantStatus(200).WantContains("Sèvis pou migran", "Byenveni, Jean.", "3 dossiers ouverts")
	if strings.Contains(rec.Body.String(), "atendimento.") {
		t.Fatalf("chave crua na tela:\n%s", rec.Body.String())
	}
	// E a escolha volta num cookie, então o clique seguinte continua em crioulo.
	if ck := rec.Cookie("trilha_lang"); ck == nil || ck.Value != "ht" {
		t.Fatalf("o ?lang não deixou preferência: %+v", ck)
	}
	c.Get("/idiomas", trilha.WithCookie("trilha_lang", "ht")).WantContains("Sèvis pou migran")
	// O <html lang> do layout segue o pedido.
	c.Get("/idiomas?lang=fr").WantContains(`<html lang="fr">`)
}

// #341 — a tela cheia pede isolamento e WebAssembly; o worker dela declara os
// seus, e a página vizinha continua com a política estrita.
func TestTelaCheiaRelaxaSoAsiMesma(t *testing.T) {
	c := newClient(t, "prod")
	tela := c.Get("/tela").WantStatus(200).
		WantHeader("Cross-Origin-Embedder-Policy", "require-corp").
		WantContains(`data-trilha-island="/tela.js?v=`, "/tela-sim.js?v=", "/tela.wasm?v=",
			`<link rel="stylesheet" href="/tela.css?v=`, `<body class="tela-corpo">`, `content="#0b1020"`)
	if s := tela.Body.String(); strings.Contains(s, "ui-header") || strings.Contains(s, "/style.css") {
		t.Errorf("a moldura do site entrou na tela cheia (#347):\n%s", s)
	}
	if csp := tela.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "'wasm-unsafe-eval'") {
		t.Errorf("a tela não executa wasm: %s", csp)
	}
	c.Get("/tela-sim.js").WantStatus(200).WantHeader("Cross-Origin-Embedder-Policy", "require-corp")
	c.Get("/tela.wasm").WantStatus(200).WantHeader("Content-Type", "application/wasm")

	vizinha := c.Get("/blog").WantStatus(200).WantHeader("Cross-Origin-Embedder-Policy", "").
		WantContains("ui-header", "/style.css")
	if s := vizinha.Body.String(); strings.Contains(s, "tela.css") || strings.Contains(s, "tela-corpo") {
		t.Errorf("a folha da tela cheia vazou:\n%s", s)
	}
	if csp := vizinha.Header().Get("Content-Security-Policy"); strings.Contains(csp, "wasm") {
		t.Errorf("a política relaxada vazou: %s", csp)
	}
}
