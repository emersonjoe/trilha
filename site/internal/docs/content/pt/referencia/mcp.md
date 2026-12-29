---
title: mcp
description: Cliente e servidor do Model Context Protocol (stdio e Streamable HTTP).
---

`import "github.com/emersonjoe/trilha/ai/mcp"` — JSON-RPC 2.0, sem dependências externas. O
servidor fala MCP `2026-07-28` e, para clientes antigos, `2025-11-25`, `2025-06-18` e
`2025-03-26`; o cliente pede `2025-03-26`. Cobre a capacidade *tools* (listar e chamar).

## trilha mcp — o projeto como ferramentas

Agente com shell não precisa disto: `trilha ctx --json` e `trilha check --json` já são a
resposta. Isto é para o agente **sem** shell — um cliente de chat, um editor que fala MCP e
mais nada — que de outro jeito precisa adivinhar o que o seu projeto tem dentro.

```bash
cd meu-projeto
trilha mcp
```

Ele fala MCP por stdin/stdout e responde sobre **o projeto em que foi iniciado**. Aponte seu
cliente para ele:

```json
{
  "mcpServers": {
    "trilha": { "command": "trilha", "args": ["mcp"], "cwd": "/caminho/do/meu-projeto" }
  }
}
```

Esse formato vale no Claude Desktop, no Claude Code e em qualquer cliente que suba um servidor
por stdio. O `cwd` é quem decide o projeto, e nada que o modelo mande muda isso.

### As ferramentas

| Ferramenta | O que responde | O que está por trás |
|---|---|---|
| `describe_project` | rotas, API, tipos e setup, em JSON | `trilha ctx --json` |
| `routes` | a tabela de rotas em ordem de precedência | `trilha routes` |
| `ui_describe` | o catálogo do `ui`: assinatura, para que serve, exemplo que compila | o catálogo que vem no binário — dispensa projeto |
| `check` | gen, `gofmt`, `vet`, testes, auditoria e OpenAPI, em JSON | `trilha check --json` |
| `get_context` | o mapa do projeto recortado para um trabalho (`pack`), com preço em tokens estimados, dentro de um `budget` | `trilha ctx --pack` |
| `search_code` | código em janelas `caminho:linha`, nunca o arquivo inteiro | os arquivos do projeto, só leitura |
| `get_pattern` | um padrão de tela inteiro: componentes, snippet, dados, acessibilidade | `trilha ui patterns <nome>` |
| `search_docs`, `get_page` | a documentação desta versão, por palavras ou por caminho/slug | `trilha docs` — as páginas embutidas no binário |
| `generate` | grava página, rota, teste ou componente | `trilha generate` — **só com `--write`** |

Cada uma é um invólucro: a ferramenta responde o que o comando responde, byte a byte, e há um
teste que segura isso. Não existe uma segunda implementação para sair de sincronia.

### O que ele não faz

**É somente leitura até você dizer o contrário.** Sem `--write`, a ferramenta que grava não é
registrada — ela não aparece no `tools/list`, então o modelo não tem como pedi-la e não há
recusa para discutir. Suba com `trilha mcp --write` quando quiser que o agente gere código; a
ferramenta diz *Writes files* na primeira linha da própria descrição, que é o que a pessoa que
aprova a chamada lê.

**Nunca usa shell.** Todo comando roda como programa mais uma lista de argumentos. Valor vindo
do modelo nunca é concatenado numa linha de comando.

**Confere argumento contra lista do que é permitido**, não contra lista do que é proibido.
Endereço de rota tem que parecer endereço de rota; nome de componente tem que ser
identificador; método tem que ser um dos seis. `/../../etc/passwd`, `/x; rm -rf /` e `--force`
são recusados com o motivo, antes de qualquer coisa rodar.

**Não sai do projeto.** O diretório de trabalho é decidido quando o servidor sobe.

**Um comando por vez**, cada um com prazo (10 minutos para o `check`, que roda a sua suíte; um
minuto para os outros) e teto de 1 MiB de saída, para que uma chamada de ferramenta não vire
bomba de processos nem coma memória.

**Não abre conexão de rede**, e não escreve nada no stdout além do protocolo — toda linha de
log vai para o stderr, onde você acompanha o que o agente pediu:

```
trilha mcp 0.43.0 · /caminho/do/meu-projeto · read-only unless --write; no shell; arguments allow-listed
tools: describe_project, check, routes, ui_describe, get_context, search_code, get_pattern, search_docs, get_page
→ trilha ctx --json
```

### trilha mcp --from-routes

A outra coisa que a CLI responde é *como a minha API ficaria como ferramentas*: a lista que
[`FromRoutes`](#a-sua-api-como-ferramentas) publicaria, derivada de `app/` e do documento
OpenAPI, impressa antes de existir servidor.

```text
$ trilha mcp --from-routes
ferramentas que mcp.FromRoutes exporia (include: /api/*):
  deleteApiPostsId   DELETE /api/posts/{id}   DELETE removes a post.
  getApiPosts        GET /api/posts           GET lists posts.
  getApiPostsId      GET /api/posts/{id}      GET returns one post by slug.
  postApiPosts       POST /api/posts          POST creates a post from JSON.
```

`--include` aceita os mesmos padrões de `FromRoutesOpts.Include`. Uma rota deixada de fora —
um upload multipart, por exemplo — sai com o motivo, a mesma linha que o servidor registra
no log.

### Servidor de documentação

O aplicativo do site serve um endpoint MCP Streamable HTTP somente leitura em `POST /mcp`,
sobre exatamente o Markdown embutido pelo site. A CLI carrega as mesmas páginas da versão
instalada ([`trilha docs`](/pt/referencia/cli#trilha-docs), e `search_docs`/`get_page` no
`trilha mcp` e no [endpoint do `trilha dev`](/pt/referencia/cli#o-app-rodando-como-ferramentas-mcp));
o servidor do site responde pela release mais recente e acrescenta:

| Ferramenta | Resposta |
|---|---|
| `search_docs` | páginas encontradas por título, descrição e corpo; `locale` é `en` ou `pt` |
| `get_page` | uma página pelo caminho do site, como `/pt/referencia/ui` |
| `get_recipe` | uma página de Receitas pelo slug, como `paginacao` |
| `get_context` | a fatia de documentação que uma receita toca — a página da receita e as páginas que ela liga — cada uma com o custo estimado (`est.`, 4 caracteres por token) |
| `search_code` | as fontes Go das Receitas em janelas `caminho:linha`, a linha achada mais uma depois, poucas ocorrências de uma vez — nunca o arquivo inteiro |
| `get_error` | uma entrada do catálogo pelo código — causa, conserto, exemplo — a mesma tabela que o [`trilha check`](/pt/referencia/cli) imprime ao lado de cada falha; um código de família como `E_VULN_GO-2026-0001` responde a entrada da família |
| `get_pattern` | um dos padrões de tela do kit pelo nome — componentes, contrato de dados, notas de acessibilidade e um `page.go` completo de no máximo 60 linhas que compila; o mesmo dado do [`trilha ui patterns`](/pt/referencia/cli) |

`get_recipe` devolve o Markdown canônico da receita. O teste do site já confirma que os blocos
Go aparecem caractere por caractere em `examples/cookbook`, então o MCP e a página publicada não
podem divergir em silêncio do código que compila. Rode o aplicativo `site` num host que aceite
POST; a exportação para GitHub Pages continua sendo o espelho estático da documentação e não
tenta simular MCP com arquivos.

## Cliente

```go
func Dial(ctx, dial Dialer) (*Client, error)     // abre o transporte e faz initialize
func Stdio(name string, args ...string) Dialer    // processo filho, JSON por linha
func HTTP(url string, headers map[string]string) Dialer  // Streamable HTTP (POST por mensagem)
func HTTPWith(url string, client *http.Client, headers map[string]string) Dialer  // o mesmo, sobre um cliente seu
```

| Método | Papel |
|---|---|
| `ListTools(ctx) ([]ToolInfo, error)` | segue a paginação (`nextCursor`) |
| `CallTool(ctx, name, args) (CallResult, error)` | `CallResult.Text()` junta os itens de texto |
| `Tools(ctx) ([]*ai.Tool, error)` | ferramentas prontas para um `ai.Agent`; `isError` vira erro |
| `Server.Name/Version/ProtocolVersion` | preenchidos pelo `initialize` |
| `Close()` | fecha o transporte e encerra o processo filho |

O cliente HTTP guarda o `Mcp-Session-Id` recebido no `initialize` e o envia nas mensagens
seguintes; aceita respostas JSON ou `text/event-stream`.

## Servidor

```go
func NewServer(name, version string, tools ...*ai.Tool) *Server
func (s *Server) ServeHTTP(c *trilha.Ctx) error         // em app/.../route.go: POST
func (s *Server) Handler() http.Handler                  // fora do Trilha
func (s *Server) ServeStdio(ctx, r io.Reader, w io.Writer) error
```

O servidor é **de duas eras**: o jeito como o cliente abre decide como ele é atendido, pedido a
pedido, no mesmo endereço ou processo (`SupportedVersions()` lista as revisões, da mais nova para
a mais antiga).

- **`2026-07-28`, sem sessão.** Um pedido cujo `_meta` traz
  `io.modelcontextprotocol/protocolVersion` e `io.modelcontextprotocol/clientCapabilities` (ou
  `server/discover`, ou um `MCP-Protocol-Version: 2026-07-28` em HTTP) é atendido sozinho: sem
  `initialize`, sem `Mcp-Session-Id` emitido ou lido. Métodos: `server/discover`, `tools/list`,
  `tools/call`. Todo resultado traz `resultType: "complete"` e o nome e a versão do servidor no
  `_meta`; `server/discover` e `tools/list` trazem `ttlMs` e `cacheScope` — `private` e `0`
  quando as ferramentas dependem de quem chama, como no [`FromRoutes`](#a-sua-api-como-ferramentas).
  `_meta` ausente ou malformado é `-32602`; revisão que o servidor não fala é `-32022` com
  `supported` e `requested`. Em HTTP os cabeçalhos `MCP-Protocol-Version`, `Mcp-Method` e, no
  `tools/call`, `Mcp-Name` (puro ou `=?base64?…?=`) são obrigatórios e precisam dizer o que o corpo
  diz, como todo `Mcp-Param-*` de parâmetro cujo esquema tem `x-mcp-header`; senão `400` com
  `-32020` (HeaderMismatch) antes de qualquer ferramenta rodar. Erros respondem `400`, método
  desconhecido `404` com `-32601`.
- **`2025-11-25`, `2025-06-18`, `2025-03-26`, com `initialize`.** A revisão pedida é a
  respondida; uma que o servidor não conhece recebe `2025-11-25`. Métodos: `initialize`, `ping`,
  `tools/list`, `tools/call`; as respostas são byte a byte as das versões anteriores. Em HTTP,
  `initialize` emite `Mcp-Session-Id`; mensagens sem sessão válida recebem `404`; sessões expiram
  após `SessionTTL` (1 h) sem uso; um cabeçalho `MCP-Protocol-Version` com revisão que o servidor
  não fala é `400`.

**Quem pode chamar de um navegador.** Em HTTP, em toda revisão, o pedido cuja `Origin` é outro site
é recusado com `403` antes de existir sessão. Hosts MCP não mandam `Origin` e não são afetados. Três
coisas passam: o host da própria app, uma origem que o [`Config.CORS`](/pt/referencia/app) nomeia, e
uma origem da lista do servidor:

```go
s := mcp.NewServer("orders", "1.0", tools...)
s.AllowedOrigins = []string{"https://inspector.example.com"} // "*" desliga a checagem
```

Um CORS `"*"` não abre o servidor. Esta checagem não barra DNS rebinding, em que o nome do atacante
está na `Origin` e no `Host`: num servidor na máquina de quem desenvolve ou numa rede interna,
defina o [`Config.AllowedHosts`](/pt/referencia/app).

Notificações são aceitas sem resposta (`202`). Só `POST` é aceito (`405` com `Allow: POST` para o
resto). Corpo limitado a 4 MiB. Fora: resources, prompts, `subscriptions/listen`, a extensão de
tarefas, respostas SSE.

Erros e pânicos de ferramentas viram resultado com `isError: true`, como manda o protocolo;
ferramenta desconhecida é erro JSON-RPC `-32602`.

## A sua API como ferramentas

```go
func FromRoutes(app *trilha.App, o FromRoutesOpts) *Server
func Preview(openAPI []byte, routes map[string][]string, o FromRoutesOpts) ([]ToolInfo, []string, error)

type FromRoutesOpts struct {
	Name, Version string   // o que o initialize responde
	Include       []string // padrões a expor; padrão /api/*
	Exclude       []string // padrões a esconder, conferidos depois de Include
	OpenAPI       []byte   // o documento que trilha openapi escreve; obrigatório
}
```

### As ferramentas de contexto

```go
func ContextTools(opts ContextOpts) []*ai.Tool

type ContextOpts struct {
	Root    string // a pasta do projeto
	Module  string // o caminho do módulo; lido do go.mod quando vazio
	Version string // o que o mapa carimba
}
```

`ContextTools` devolve `get_context`, `search_code` e `get_pattern`, as ferramentas que um agente usa
antes de escrever uma linha: o mapa do projeto fatiado por pack e com preço em tokens
estimados (as mesmas fatias que o [`trilha ctx --pack`](/pt/aprender/contexto-sob-orcamento)
responde), código em janelas `caminho:linha` em vez de arquivos inteiros, e um padrão de tela
do kit inteiro — componentes, dados, acessibilidade e um `page.go` que compila
([Padrões](/pt/referencia/ui#padroes)). Junte-as às
ferramentas de domínio no mesmo servidor.

Uma API escrita em `app/api/` já é o que um agente precisa: nome, descrição, esquema de
argumentos, handler. `FromRoutes` a publica como ferramentas MCP sem uma segunda declaração —
uma ferramenta por (método, rota), com o nome do operation id do documento (`getApiPosts`,
`postApiPosts`), a descrição do comentário do próprio handler, e os parâmetros do caminho, a
query e o corpo achatados num esquema de entrada só.

```go
//go:embed mcp/openapi.json
var openAPI []byte

func Setup(a *trilha.App) error {
	trilha.Provide(a, mcp.FromRoutes(a, mcp.FromRoutesOpts{Name: "blog", Version: "1.0", OpenAPI: openAPI}))
	return nil
}
```

```go
// app/mcp/route.go
func POST(c *trilha.Ctx) error { return trilha.Use[*mcp.Server](c).ServeHTTP(c) }
```

O documento é o que dá às ferramentas descrição e esquema — o runtime não os guarda —, por
isso ele mora ao lado da rota, em `app/mcp/openapi.json`, escrito por
`trilha openapi -o app/mcp/openapi.json` e embutido. O `trilha check` compara cada
`openapi.json` dentro de `app/` com as rotas: uma cópia que ficou para trás derruba o build,
não o agente. Sem documento, `FromRoutes` entra em pânico: ferramenta sem descrição é
ferramenta que o modelo usa errado.

**Chamar é chamar a rota.** A ferramenta monta a requisição — `{id}` no caminho, `q` na
query, o resto como corpo JSON — e a passa pelo `app.Handler()`, cadeia incluída: o limite de
taxa, a chave de API, a auditoria e o log veem a mesma requisição que um `curl` mandaria. O
`Authorization`, o `X-Forwarded-For`, o `X-Request-ID` e o `Accept-Language` de quem chamou
viajam junto; o ator do registro de auditoria diz `Via: "mcp"`. Um `4xx`/`5xx` vira resultado
com `isError: true` e o corpo como texto, para o modelo ler o `422` que o handler escreveu.

**O `tools/list` é por chamador.** Antes de listar uma ferramenta o servidor *sonda* a rota
com os cabeçalhos de quem chamou — a cadeia roda, o handler não — e uma rota que responderia
`401` ou `403` não entra na lista. Uma chave com `docs:read` vê as leituras; as escritas não
ficam escondidas atrás de uma recusa, elas não existem. A sonda não gasta token do limite de
taxa nem conta uso (ver [`App.Probe`](/pt/referencia/app#sondar-uma-rota)).

**O que fica de fora**, com o motivo no log e no `trilha mcp --from-routes`: páginas
(`page.go`), rotas fora do `Include`, `OPTIONS`/`HEAD` e handler cujo corpo é multipart — a
ponte manda JSON. `Include` e `Exclude` são prefixos com `*` no fim ou caminhos exatos.

`Preview` é o mesmo plano sem app: entram o documento, as rotas e as opções; saem a lista e os
avisos — o que a CLI imprime.

## Transporte próprio

`Transport` é uma interface (`Send`, `Recv`, `Close`). `Pipe(r, w, closer)` monta o
transporte de linha sobre qualquer par leitor/escritor, o que os testes usam com `io.Pipe`.
