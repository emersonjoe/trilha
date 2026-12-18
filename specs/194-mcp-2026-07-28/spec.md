# Spec 194 — MCP 2026-07-28 no `ai/mcp`, servidor de duas eras

- **Issue**: #331 — a issue é a fonte do escopo e registra, com a página citada, o que a
  especificação diz. Achado lateral: #332 (Origin nas revisões antigas).
- **Branch**: `194-mcp-2026-07-28`
- **Versão**: 0.169.0 (símbolo novo `mcp.SupportedVersions`; comportamento novo no servidor)
- **Roadmap**: B2, parte do núcleo (`ai/mcp` e, por herança, `trilha mcp`). O servidor do
  `trilha-spec` já fez a sua parte na 0.4.2.

## Por quê

Hosts MCP que adotam a revisão 2026-07-28 abrem sem `initialize` e sem sessão. O servidor do
núcleo só falava 2025-03-26 (e respondia essa revisão a qualquer pedido): um cliente só-moderno
recebia `404` "send initialize first" no HTTP e `-32601` no stdio.

## Jornada e risco

Jornada: um agente lista e chama as ferramentas de uma app Trilha (`mcp.FromRoutes` em `/mcp`) ou
do projeto (`trilha mcp`). Pior impacto: um cliente antigo deixar de conectar, ou um pedido com
cabeçalho que diz uma coisa e corpo que diz outra rodar uma ferramenta. Mitigação: respostas
antigas conferidas byte a byte contra o código da 0.168.2; validação de cabeçalho antes de
qualquer ferramenta.

## O que muda

- **Duas eras, decididas pedido a pedido** (`basic/versioning`, *Backward Compatibility*): `_meta`
  com `io.modelcontextprotocol/protocolVersion` ou `clientCapabilities`, `server/discover`, ou
  (HTTP) `MCP-Protocol-Version: 2026-07-28` → atendido sem estado; o resto → semântica antiga.
- **Moderno**: `server/discover`, `tools/list`, `tools/call`; `resultType: "complete"` e
  `serverInfo` no `_meta` de todo resultado; `ttlMs`/`cacheScope` (`public` 1 h; `private` e `0`
  quando há filtro por quem chama, que é o caso do `FromRoutes`). Erros: `-32602` (`_meta`
  ausente/malformado, revisão antiga por pedido, argumentos), `-32022` com `supported`/`requested`,
  `-32601` (inclusive `ping` e `initialize` com `_meta` moderno).
- **HTTP moderno**: `MCP-Protocol-Version`, `Mcp-Method`, `Mcp-Name` (com Base64 sentinela) e
  `Mcp-Param-*` de `x-mcp-header` conferidos contra o corpo → `400`/`-32020`; outros erros `400`,
  método desconhecido `404`, interno `500`. Sem `Mcp-Session-Id`. `Origin` de outro host → `403`.
- **Antigo**: `initialize` negocia (a pedida se for 2025-03-26/06-18/11-25, senão 2025-11-25);
  `MCP-Protocol-Version` desconhecido numa sessão → `400` (regra da 2025-06-18). O resto igual.
- `func SupportedVersions() []string` (cópia nova a cada chamada). `ProtocolVersion` continua
  `2025-03-26`: é o que o **cliente** pede; o doc comment diz isso.

## Fora de escopo

O `Client` na revisão nova (continua com `initialize`, funciona contra servidor de duas eras);
resources, prompts, `subscriptions/listen`, extensão de tarefas, MRTR, respostas SSE, logging por
pedido; validação de `Origin` nas revisões antigas (#332, decisão do dono).

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | `encoding/base64`, `net/url`, `math`, `strconv`; `TestNoExternalDeps` verde |
| IV — superfície pública | um símbolo novo, aditivo, em `api/current.txt`; nada removido |
| VI — teste primeiro | unidade por revisão e por recusa; integração pela rota `/mcp` do `examples/blog` |
| VII — segurança | cabeçalho × corpo antes de rodar; `Origin`; limite de corpo de 4 MiB mantido |
| Idioma | referência `mcp` en e pt-BR no mesmo commit |

## Segurança e privacidade

- Fronteira: cliente MCP → `POST /mcp` da app (HTTP) e host → `trilha mcp` (stdio). Entrada nova:
  `_meta`, cabeçalhos espelhados, `arguments`.
- ASVS 5.0 N2: V1/V2 validação de entrada (tipos e presença antes de usar); V3/V4 — `Origin`
  contra DNS rebinding no caminho sem sessão; V13 configuração (nada novo).
- Top 10:2025: A01 (o filtro por quem chama do `FromRoutes` vale nas duas eras, e a lista filtrada
  é `private`/`0` para não vazar por cache), A05 (injeção — cabeçalho divergente do corpo recusado),
  A06 (desenho inseguro — pedido moderno não tem sessão a segurar, por isso `Origin`).
- Sem segredos, sem dado pessoal, sem log novo.

## Tarefas

- [x] T001 Ler a especificação 2026-07-28 (páginas na #331)
- [x] T002 Testes de unidade: negociação de cada revisão, respostas antigas byte a byte, stdio
  moderno, recusas, HTTP moderno (cabeçalhos, Base64, `x-mcp-header`, `Origin`, 404/400), as duas
  eras no mesmo endereço, `ServeStdio` com as duas
- [x] T003 Implementação (`ai/mcp/modern.go`, `server.go`)
- [x] T004 Integração: `TestMCPRevisaoNovaSemSessao` pela rota `/mcp` do `examples/blog`
- [x] T005 Referência `mcp` en/pt-BR, `api/current.txt`
- [x] T006 `CHANGELOG.md`, `version`, `ROADMAP.md`; suíte inteira; release 0.169.0

## Aceitação

- **SC-001** Um cliente 2026-07-28 descobre, lista e chama sem `initialize` e sem sessão, por stdio
  e pela rota `/mcp` do exemplo.
- **SC-002** Clientes 2025-03-26, 2025-06-18 e 2025-11-25 recebem a revisão que pediram; a resposta
  a um cliente 2025-03-26 é byte a byte a da 0.168.2.
- **SC-003** Cabeçalho que diverge do corpo é `400`/`-32020` e nenhuma ferramenta roda.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `make test` (verde) e `go test -count=1 -json ./...` (com subtestes) | 1676 | 0 | 2 |
| `ai/mcp` com detector de corrida | `go test -race -count=1 ./ai/mcp` | verde | 0 | 0 |

Como o "teste primeiro" foi feito: os testes de unidade e o de integração foram escritos logo
depois do código, não antes; o que prova que eles reprovariam é que o servidor da 0.168.2
responde `-32601` a `server/discover` e `404` a qualquer pedido sem sessão. O teste das respostas
antigas (`TestLegacyAnswersAreUnchanged`) foi rodado contra o código da 0.168.2 e passou — é ele
que prova SC-002.

Sem teste: nenhum cliente real da 2026-07-28 (só as mensagens dos exemplos oficiais e as nossas);
respostas SSE e `subscriptions/listen` (não oferecidos); `Origin` atrás de proxy que reescreve
`Host` (a app que faz isso e recebe clientes de navegador verá `403`).
