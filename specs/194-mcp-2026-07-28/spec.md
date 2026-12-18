# Spec 194 — MCP 2026-07-28 no `ai/mcp`, num servidor de duas eras

- **Issue**: item B2 de `specs/roadmap-mercado-2026-12.md` (parte do núcleo; a do `trilha-spec`
  saiu na 0.4.2, spec 017 de lá, que é a referência portada aqui). Sem issue própria aberta.
- **Branch**: `193-tarefa-instavel-wlbqvm` (o branch desta sessão)
- **Versão**: 0.169.0 (minor: símbolo público novo, `mcp.ModernVersions`; nada removido)

## Por quê

Hosts MCP que adotam a revisão 2026-07-28 abrem a conexão sem `initialize`: cada requisição
leva versão e capacidades em `params._meta`, e a descoberta é `server/discover`. Hoje o
`ai/mcp` responde -32601 a `server/discover`; um cliente que ainda sabe cair para o
`initialize` funciona, um só-moderno não conecta. Isso vale para todo servidor feito com o
framework: `NewServer`, `FromRoutes`, `trilha mcp` e o servidor de documentação do site.

## Jornada e risco

Jornada: um agente (Claude Code, Cursor, `ai.Agent`) lista e chama as ferramentas de um app
Trilha ou do `trilha mcp`. Pior impacto: um cliente 2025-03-26 deixar de conectar, ou o
`FromRoutes` mostrar a um chamador ferramenta que a cadeia da rota esconde. Mitigação: goldens
gravados da 0.168.2 antes da mudança; a visibilidade por chamador é a mesma função nos dois
caminhos, com teste.

## O que muda

- Servidor de duas eras. `initialize` segue respondendo `2025-03-26` seja qual for o pedido
  (byte a byte o que a 0.168.2 respondia). Requisição com `io.modelcontextprotocol/protocolVersion`
  ou `io.modelcontextprotocol/clientCapabilities` em `_meta`, ou `server/discover`, vai para o
  caminho novo, sem estado.
- Caminho novo: `server/discover` (`supportedVersions` `["2026-07-28","2025-03-26"]`, capacidade
  `tools`), `tools/list` e `tools/call`; todo resultado com `resultType: "complete"` e
  `serverInfo` em `_meta`; `ttlMs`/`cacheScope` em `server/discover` e `tools/list`
  (`ttlMs: 0` quando a lista depende de quem chama). Erros: -32602 para `_meta` ausente ou
  malformado, versão antiga por requisição e `tools/call` fora do esquema; -32022 com
  `supported`/`requested` para versão desconhecida; -32601 para `ping` e o resto.
- HTTP: requisição 2026-07-28 dispensa `Mcp-Session-Id` e não recebe um. A regra antiga
  (sessão do `initialize`, 404 sem ela) não muda.
- Novo: `var ModernVersions = []string{"2026-07-28"}`. Detalhe para quem usa:
  `/reference/mcp#two-eras-2026-07-28-and-2025-03-26` (en) e a seção espelhada em pt.

## Fora de escopo

- Negociar 2025-06-18/2025-11-25 no `initialize`: mudaria a resposta antiga byte a byte, e o
  servidor não implementa o cabeçalho `MCP-Protocol-Version` delas.
- O **cliente** continua abrindo com `initialize` 2025-03-26: é o que todo servidor de hoje
  entende; cliente moderno fica para quando houver servidor só-moderno a alcançar.
- Paginação, `subscriptions/listen`, requisições de várias voltas, extensão de tasks, log por
  requisição: opcionais num servidor só de ferramentas (mesma decisão do `trilha-spec`).
- Cabeçalhos HTTP próprios da 2026-07-28: não verificados contra o texto da especificação nesta
  sessão (sem acesso ao repositório da especificação); o servidor não os exige.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | lógica portada do `trilha-spec`, sem importá-lo |
| VI — teste primeiro | goldens gravados do código antigo e testes do caminho novo escritos antes; reprovaram (`TestModernDiscover`) antes da implementação |
| VII — segurança por padrão | `_meta` e `arguments` validados antes de qualquer ferramenta; `FromRoutes` esconde e recusa nos dois caminhos; lista por chamador não é cacheável |
| Idioma | referência `mcp` em en e pt no mesmo commit |

## Segurança e privacidade

- Ativos e fronteiras: host MCP → servidor (stdio do `trilha mcp`; HTTP de um app com
  `ServeHTTP`/`FromRoutes`). Entrada nova: `params._meta`.
- ASVS 5.0 N2: V1/V2 validação de entrada (tipo e presença de `_meta`, `arguments` objeto);
  V8 autorização (visibilidade por chamador inalterada, com teste no caminho novo).
- OWASP Top 10:2025: A01 (controle de acesso: `FromRoutes` segue pela cadeia da rota, inclusive
  sem sessão MCP, porque a sessão nunca foi controle de acesso — a cadeia é); A04/A05 sem
  mudança.
- Sessão HTTP: dispensar `Mcp-Session-Id` no caminho novo não abre acesso: o ID era emitido a
  quem mandasse `initialize`, sem autenticação; a autorização é a da rota que monta o servidor.
- Segredos, dados pessoais, logs: nenhum novo.

## Tarefas

- [x] T001 Goldens do caminho antigo gravados da 0.168.2; testes do caminho novo (descoberta,
  lista, chamada, -32022, -32602, -32601, stdio com as duas eras, HTTP sem sessão,
  visibilidade); reprovaram
- [x] T002 `ai/mcp/modern.go` e o desvio em `handle`/`serve`
- [x] T003 E2E: o binário `trilha mcp` responde `server/discover` e `tools/call` sem `initialize`
- [x] T004 Referência `mcp` (en, pt)
- [x] T005 `CHANGELOG.md`, `version`, `ROADMAP.md`
- [x] T006 `make test` (números abaixo); release fica para o dono

## Aceitação

- **SC-001** Cliente 2026-07-28 descobre, lista e chama sem `initialize`, em stdio e em HTTP.
- **SC-002** Versão desconhecida → -32022 com `supported`/`requested`; `_meta` ausente ou
  malformado → -32602.
- **SC-003** O caminho 2025-03-26 responde igual à 0.168.2 (goldens).
- **SC-004** `FromRoutes` esconde e recusa a mesma ferramenta nos dois caminhos.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI | `make vet` + `go test -json ./...` (o que `make test` roda) | 1669 | 8 | 2 |

As 8 falhas, nesta máquina: `TestSuperficiePublica` (o `ModernVersions` novo; `make api`
regravou `api/current.txt` e o teste passou em seguida) e 7 que falham igual no `origin/main`
intocado, nesta mesma máquina — conferido num worktree limpo: os 6 `TestRelease*` (o
`git config --global` daqui assina todo commit por SSH sem chave) e
`webhook.TestADiscagemConfereOEnderecoDeVerdade` (o ambiente tem `HTTPS_PROXY`). Os 2 pulados
são `TestOIDCAoVivo` e `TestS3AoVivo` (só com serviço de verdade). Essa rodada não pegou
`TestReferenceCoversAPI` (ele lê `api/current.txt`, regravado depois dela): o símbolo ficou sem
linha na referência e foi coberto no commit seguinte, achado pela rodada da spec 195. A suíte inteira roda de novo
no fechamento da spec 195, com as duas mudanças.
