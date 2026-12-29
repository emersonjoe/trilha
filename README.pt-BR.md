# Trilha

> 🇧🇷 Português · [🇺🇸 English](README.md)

[![ci](https://github.com/emersonjoe/trilha/actions/workflows/ci.yml/badge.svg)](https://github.com/emersonjoe/trilha/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/emersonjoe/trilha.svg)](https://pkg.go.dev/github.com/emersonjoe/trilha)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**Framework web para Go com roteamento por arquivos.** Layouts aninhados, rotas de API,
middleware por pasta, dev server com recarga automática e um único binário de produção.
Zero dependências fora da biblioteca padrão. A organização por pastas segue o modelo
popularizado pelo Next.js\*, traduzido para as convenções do Go.

```
app/
├── layout.go            → <html> raiz (envolve tudo)
├── page.go              → GET /
├── middleware.go        → roda em toda requisição
├── not_found.go         → página 404
├── error.go             → página 500
├── setup.go             → inicialização (banco, cache...)
├── blog/
│   ├── layout.go        → envolve /blog/**
│   ├── page.go          → GET /blog
│   ├── novo/page.go     → GET /blog/novo  (+ POST do formulário)
│   └── slug_/page.go    → GET /blog/{slug}
├── docs/path__/page.go  → GET /docs/{path...}
├── marketing-/          → grupo: não aparece na URL
│   ├── layout.go        → envolve /precos e /sobre
│   ├── precos/page.go   → GET /precos
│   └── sobre/page.go    → GET /sobre
├── admin/
│   ├── middleware.go    → só para /admin/**
│   └── page.go
└── api/posts/route.go   → GET/POST /api/posts
public/style.css         → servido em /style.css
```

## Documentação

**<https://emersonjoe.github.io/trilha/pt>** — trilha "Aprender" (do `trilha new` ao deploy, com
desafios) e "Referência" por pacote. O site é um app Trilha, exportado com `trilha export`, em inglês (`/`) e português (`/pt`).

## Começando

```bash
go install github.com/emersonjoe/trilha/cmd/trilha@latest
trilha new meu-app --lang pt && cd meu-app   # --lang pt gera os textos em português
trilha dev              # → http://localhost:3000, recarrega ao salvar
trilha build            # → bin/meu-app, com public/ embutido
```

Toda release é uma tag, então `@latest` é sempre uma versão publicada; para experimentar uma
build não lançada a partir de um checkout, `trilha new meu-app --trilha-dir ../trilha` aponta o
projeto novo para essa cópia.

## Convenções

| Arquivo | Exporta | Assinatura |
|---------|---------|------------|
| `page.go` | `Page` | `func(c *trilha.Ctx) (h.Node, error)` |
| `page.go` | `POST`, `PUT`, `PATCH`, `DELETE` (opcionais) | `func(c *trilha.Ctx) error` — formulários, com CSRF |
| `route.go` | `GET`, `POST`, `PUT`, `PATCH`, `DELETE` | `func(c *trilha.Ctx) error` — API |
| `layout.go` | `Layout` | `func(c *trilha.Ctx, children h.Node) (h.Node, error)` |
| `middleware.go` | `Middleware` | `func(c *trilha.Ctx, next trilha.Next) error` |
| `not_found.go` (raiz) | `NotFound` | `func(c *trilha.Ctx) (h.Node, error)` |
| `error.go` (raiz) | `Error` | `func(c *trilha.Ctx, err error) (h.Node, error)` |
| `setup.go` (raiz) | `Setup` | `func(a *trilha.App) error` |
| `setup.go` (opcional) | `Config` | `func(cfg *trilha.Config)`, antes de `trilha.New` |

Pastas viram segmentos: `blog` → `/blog`; `slug_` → `/{slug}`; `path__` → `/{path...}`
(catch-all, precisa ser folha); `marketing-` → **grupo de rota**: não entra na URL, mas
seu `layout.go`/`middleware.go` valem para tudo abaixo (o equivalente ao `(marketing)` do Next.js).
`[slug]` e `(grupo)` não são válidos em import path do Go, por isso os sufixos `_` e `-`.
Pastas iniciadas por `_` ou `.` são ignoradas. Duas pastas que gerem a mesma URL são erro
de geração (`E_DUPLICATE_ROUTE`).

Ordem de execução para `GET /admin`:
`middleware(app) → middleware(app/admin) → Page → layout(app/admin)? → layout(app)`.

## Uma página

```go
package sobre

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

func Page(c *trilha.Ctx) (h.Node, error) {
	c.SetTitle("Sobre")
	return h.Main(
		h.H1(h.Text("Sobre")),
		h.P(h.Textf("Você é a requisição %s.", c.RequestID())),
	), nil
}
```

`h` é um DSL de HTML tipado: elementos e atributos são funções, texto é escapado por
padrão e `h.Raw` é a única porta sem escape. `h.If`, `h.Map` e `h.Fragment` cobrem o
fluxo de controle.

Prefere `html/template`? O pacote `tmpl` encaixa templates no mesmo pipeline (layouts,
título, escape contextual do próprio `html/template`):

```go
//go:embed relatorio.html
var files embed.FS
var t = tmpl.Must(files, "*.html") // falha na subida, nunca no request

func Page(c *trilha.Ctx) (h.Node, error) {
	return tmpl.Node(t, "relatorio", dados), nil
}
```

## Formulários e APIs

```go
// app/blog/novo/page.go
func Page(c *trilha.Ctx) (h.Node, error) {
	return h.Form(h.Method("post"), trilha.CSRFInput(c),
		h.Input(h.Name("titulo")), h.Button(h.Text("Publicar"))), nil
}

func POST(c *trilha.Ctx) error {
	p := posts.Create(c.Form("titulo"), c.Form("corpo"))
	return c.Redirect("/blog/" + p.Slug) // 303: POST → redirect → GET
}

// app/api/posts/route.go
func GET(c *trilha.Ctx) error { return c.JSON(200, posts.All()) }
func POST(c *trilha.Ctx) error {
	var in struct{ Title string `json:"title"` }
	if err := c.BindJSON(&in); err != nil { return err } // 400 / 413
	return c.JSON(201, posts.Create(in.Title, ""))
}
```

Erros são valores: `trilha.ErrNotFound` → 404 (HTML ou JSON conforme a rota),
`trilha.Redirect(url)` → 303, `trilha.Errorf(422, "...")` → status com mensagem,
qualquer outro `error` → 500 com stack só em dev. Métodos não exportados respondem 405
com `Allow`.

## Middleware

```go
// app/admin/middleware.go
func Middleware(c *trilha.Ctx, next trilha.Next) error {
	if ck, err := c.Cookie("session"); err != nil || ck.Value != "ok" {
		return trilha.RedirectCode("/login", 302)
	}
	c.Set("user", "admin") // páginas leem com c.Get("user")
	return next()
}
```

## Interface

Projetos novos vêm com o kit `ui`: componentes tipados (`ui.Button`, `ui.Card`, `ui.Field`,
`ui.Tabs`, `ui.Dialog`...) sobre um CSS prefixado e um JS de 200 linhas, ambos copiados
para `public/` e seus para editar. O tema usa as mesmas variáveis do
[shadcn/ui](https://ui.shadcn.com) (MIT): cole um tema pronto em `public/ui.theme.css` e
nada em Go muda. `trilha ui` atualiza o kit sem tocar no seu tema.

```go
ui.Card(
	ui.CardHeader(ui.CardTitle("Novo post")),
	ui.CardContent(h.Form(h.Method("post"), trilha.CSRFInput(c),
		ui.Field("titulo", "Título", ui.Input(h.ID("titulo"), h.Name("titulo"), h.Required())),
		ui.Submit(h.Text("Publicar")))),
)
```

## Exemplos

| Nível | Pasta | Ensina |
|---|---|---|
| Básico | `examples/blog` | convenções, layouts, API, middleware, sessão |
| Médio | `examples/cadastro` | formulário com regras: campos condicionais, validação por campo (`c.Bind`, `trilha.FieldErrors`, `c.Render`), seleção dependente, aviso que some |
| Complexo | `examples/orcamento` | plano de contas em árvore, drill-down, componentes recursivos, diálogo, CSV |
| SSO | `examples/sso` | login OpenID Connect (Entra ID/Keycloak), área protegida, papel exigido |
| Tempo real | `examples/tempo-real` | um jogo pequeno por WebSocket: salas, laço de 30 passos/s, encerramento com 1001; `go.mod` próprio |
| Ilha empacotada | `examples/ilha-empacotada` | three.js empacotado pelo esbuild numa ilha, com um pedaço que só carrega quando pedem; sem node para fazer o binário |
| Go no navegador | `examples/ilha-go` | um pacote Go rodado pelo servidor e por uma ilha, compilado para WebAssembly, com os testes dos dois lados |
| Login próprio | `examples/local-login` | sessão sem OIDC (PBKDF2 no formato que o Python grava) e `/api/` encaminhado para uma API existente com a credencial da sessão |
| IA | `examples/assistente` | chat em streaming, agente com ferramentas, MCP |

## Em produção

Apps feitos na Trilha e rodando de verdade — os exemplos mostram os idiomas, estes mostram a escala.

| App | O que é | O que exercita |
|---|---|---|
| [Partiu](https://partiu.eoslab.com.br) | PWA de viagem em grupo (gastos com recibo, acerto, roteiro, listas com IA, servidor MCP). Portado do Next.js para Go em 2026; o porte é medido tela a tela contra o original (texto visível, árvore de acessibilidade, cabeçalhos, pixels, em WebKit e Chromium). | 102 rotas geradas pelo `trilha gen` a partir da árvore `servidor/app/**` (`middleware.go`, `layout.go`, `error.go`, `not_found.go` por pasta), ilhas `KindPage`, `NoTimeout` para upload de foto, `ErrNotFound` como o 404 que o não-membro recebe, cabeçalhos CSP com nonce próprios ao lado dos do framework, e um servidor MCP sobre a mesma sessão. O relatório de adoção, com os dez atritos que achou e o que cada um mudou aqui, é o [DEMANDA-PARTIU.md](docs/decisions/DEMANDA-PARTIU.md). |
| Farol | Retaguarda compartilhada dos apps acima (CRM, funil, pixel, políticas, alertas). | `LayoutFunc`, `CSRFInput`, `Off` para as peças que não quer, o pixel servido a outras origens. |

Os dois são repositórios privados; o relatório é público porque é sobre a Trilha.

## IA e agentes

`ai` fala o protocolo de chat da OpenAI (funciona com OpenAI, Groq, Mistral, OpenRouter, Ollama,
LM Studio, vLLM...), com ferramentas tipadas, agentes, handoffs e streaming; `ai/mcp` usa e
expõe ferramentas pelo Model Context Protocol. Tudo sem dependências externas.

```go
clima := ai.NewTool("clima", "Temperatura em uma cidade.",
    ai.Schema(`{"type":"object","properties":{"cidade":{"type":"string"}},"required":["cidade"]}`),
    ai.Typed(func(ctx context.Context, in struct{ Cidade string }) (string, error) {
        return buscarTemperatura(ctx, in.Cidade)
    }))
agente := &ai.Agent{Name: "Assistente", Instructions: "Responda em português.", Tools: []*ai.Tool{clima}}
res, err := ai.Run(ctx, ai.NewFromEnv(), agente, "Está frio em Curitiba?")
```

Veja `examples/assistente` (chat em streaming com `c.Stream()`, handoff para um tradutor e
servidor MCP em `/mcp`) e o capítulo [IA e agentes](https://emersonjoe.github.io/trilha/pt/aprender/ia-e-agentes).

Para o agente que *edita* sua aplicação, e não o que ela executa, o `trilha agents` grava um
`AGENTS.md` com as convenções, os comandos, dez regras de como o código é escrito (desempenho,
padrões de projeto, código limpo, reúso, revisão pelo tamanho, OWASP e NIST) e o que não fazer,
além do checklist das regras como a skill `trilha-quality`. É opt-in: `trilha new` sozinho
não grava nada. Esta documentação também é publicada em texto puro, em
[/pt/llms.txt](https://emersonjoe.github.io/trilha/pt/llms.txt) e
[/pt/llms-full.txt](https://emersonjoe.github.io/trilha/pt/llms-full.txt).

## Como funciona

`trilha gen` varre `app/` com `go/ast` e escreve `trilha_gen.go` (commitado): um
`package main` que importa cada pacote de rota e chama `a.Register(...)` com tipos
verificados pelo compilador. Nada de `reflect`, nada de mágica em runtime; `go build .`
funciona sem a CLI. O roteador é o `http.ServeMux` do Go 1.22+.

`trilha dev` escuta em `127.0.0.1:3000` (só nesta máquina; `--addr :3000` abre para a rede), compila o app numa porta interna, faz proxy e injeta um
script de live-reload (SSE). Ao salvar: regenera, recompila, troca o processo e avisa o
navegador — cerca de 1 s no exemplo. Mudanças só em `public/` não recompilam: o navegador
recarrega em dezenas de milissegundos. Erro de compilação vira uma página com a saída do
`go build` que some sozinha quando você corrige.

Segurança por padrão: escape de HTML, `nosniff`/`X-Frame-Options`/`Referrer-Policy`,
limite de corpo (1 MiB), CSRF por double-submit cookie em formulários, estáticos sem path
traversal, logs `slog` sem corpo nem cookies.

## Saúde e observabilidade

Todo app já responde `/_trilha/health/live` (o processo atende) e `/_trilha/health/ready`
(as dependências que você registrou com `a.Check` respondem, com prazo e cache). Para quem
não está autorizado, a resposta é só `{"status":"fail"}`: nome de dependência e mensagem de
erro ficam no log, não na rede.

```go
a.Check("banco", func(ctx context.Context) error { return db.PingContext(ctx) })
```

O endereço de métricas é opt-in (`TRILHA_METRICS` ou `Observability.Metrics`) e exige token
ou rede confiável. Ele fala o formato de texto do Prometheus, com requisições, latência,
requisições em voo, eventos de segurança, pânicos e runtime do Go — mais as suas
(`a.Metrics().Counter(...)`). O rótulo de rota é sempre o padrão registrado, nunca o
caminho concreto. Detalhes em
[Saúde e observabilidade](https://emersonjoe.github.io/trilha/pt/aprender/observabilidade).

## Login corporativo

O pacote `auth` faz OpenID Connect (Entra ID, Keycloak ou qualquer provedor conforme) com a
biblioteca padrão: PKCE, `state`, `nonce`, validação do `id_token` com JWKS e rotação de
chave, sessão em cookie assinado e papéis lidos de onde cada provedor os guarda.

```go
// app/entrar/route.go — o fluxo inteiro são três rotas de duas linhas
func GET(c *trilha.Ctx) error { return sso.Start(c) }

// app/painel/middleware.go
func Middleware(c *trilha.Ctx, next trilha.Next) error { return sso.Require(c, next) }
```

Navegador anônimo vai para o login; chamada de API recebe 401. Quem está logado sem o papel
exigido recebe 403. Exemplo executável em `examples/sso`, detalhes em
[Autenticação](https://emersonjoe.github.io/trilha/pt/aprender/autenticacao).

## Desempenho

`make bench` mede o custo do Trilha sobre `net/http` + `html/template` (módulo `bench/`,
separado). Resumo na máquina de referência: `h` renderiza a página de exemplo ~34 % mais
rápido que `html/template`; o custo fixo por requisição (id, nonce da CSP, cabeçalhos, log
estruturado) é de ~3 µs, e a instrumentação de métricas, quando ligada, não acrescenta
nenhuma alocação. Metodologia, números e uma comparação de abordagem com outros
frameworks em [Desempenho e comparação](https://emersonjoe.github.io/trilha/pt/referencia/desempenho).

## Para onde vai

[`ROADMAP.md`](ROADMAP.md) responde a uma avaliação externa item a item: o que já existe, o
que está planejado (issues com o rótulo `roadmap`, agrupadas por fase) e o que decidimos
**não** fazer, com o motivo. O maior buraco reconhecido é interatividade sem virar SPA;
e autenticação com OIDC (spec 016) já entrou.

## Fora do escopo (por enquanto)

Componentes cliente/hidratação e rotas paralelas. Interatividade no cliente fica em `public/*.js` (ou htmx).

## Licença

MIT (`LICENSE`). Os arquivos do spec-kit em `.specify/` e `.claude/skills` são MIT da GitHub,
Inc.; veja `THIRD_PARTY_NOTICES.md`.

\* Next.js é marca da Vercel, Inc. O Trilha é um projeto independente, sem afiliação, e não
contém código do Next.js.

Contribuições são bem-vindas: veja [CONTRIBUTING](docs/pt-BR/CONTRIBUTING.md), o
[código de conduta](docs/pt-BR/CODE_OF_CONDUCT.md), a [política de segurança](docs/pt-BR/SECURITY.md) e a
[governança](docs/pt-BR/GOVERNANCE.md) (originais em inglês na raiz). Mudanças de comportamento seguem o fluxo spec-kit em `specs/`.

## Desenvolvimento

```bash
make test        # gofmt + vet + go test ./... (inclui e2e da CLI e o exemplo)
make test-ui     # o app num navegador de verdade (módulo uitest/; UITEST_BROWSERS=all para Chromium, Firefox, WebKit)
make test-sql    # as stores SQL em SQLite e num PostgreSQL temporário (módulo sqltest/)
make dev-example # trilha dev em examples/blog
make reload      # mede o ciclo editar→ver
```

As telas são testadas em duas camadas. O `trilha.PageSnapshot` segura o HTML servido num
arquivo golden, sem o nonce, o token e os ids, e confere o que a página promete — token CSRF,
nonce da CSP, cookies seguros, o foco depois de um 422 — em todo `go test`. O módulo
`github.com/emersonjoe/trilha/uitest` dirige o app rodando no Chromium, no Firefox e no WebKit
(Playwright), e um cenário que falha grava um relatório com que um agente consegue agir; cada
cenário é um caso de teste em `uitest/JORNADAS.md`. Veja
[Testes](https://emersonjoe.github.io/trilha/pt/aprender/testes).

Projeto guiado por spec-kit: veja `specs/` (uma pasta por spec) e
`.specify/memory/constitution.md`. Specs e constituição ficam em português; tudo o que é
público (site, README, CLI) sai em inglês por padrão com tradução para o português.

