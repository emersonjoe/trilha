# Tarefas — spec 195

- [x] T001 Teste que falha: `internal/dev/devmcp_test.go` (ferramentas, logs e erros com
  redação, 403 por par/Host/Origin, `redact`) — não compilava antes do código
- [x] T002 `site/manual` + `manual_test.go` (todas as páginas, `Find`, `Search`, `Tools`)
- [x] T003 `internal/dev/devmcp.go`; `inspect` compartilhado com o inspetor; `Server.Version`,
  `Server.Tools`; endereço impresso
- [x] T004 `trilha docs` + `docs_test.go`; `search_docs`/`get_page` no `trilha mcp`; ajuda en/pt
- [x] T005 E2E: lista de ferramentas do `trilha mcp`, `get_page` = `trilha docs` byte a byte,
  `trilha dev` real respondendo por MCP
- [x] T006 Referência `cli` e `mcp` (en, pt)
- [x] T007 `CHANGELOG.md`, `version`, `ROADMAP.md`
- [x] T008 `make test` (números abaixo); `go test -race` em `internal/dev`, `ai/mcp`,
  `site/manual`; release fica para o dono

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `make vet` + `go test -json ./...` (o que `make test` roda), com as specs 194 e 195 e o capítulo do PR #304 | 1679 | 7 | 2 |
| Corrida | `go test -race ./internal/dev ./ai/mcp ./site/manual` | 3 pacotes ok | 0 | — |

As 7 falhas são do ambiente desta máquina e falham igual no `origin/main` intocado: os 6
`TestRelease*` (o `git config --global` daqui assina todo commit por SSH sem chave; com
`GIT_CONFIG_GLOBAL=/dev/null` os 6 passam) e `webhook.TestADiscagemConfereOEnderecoDeVerdade`
(o ambiente tem `HTTPS_PROXY`; sem as variáveis de proxy, passa). Pulados: `TestOIDCAoVivo` e
`TestS3AoVivo` (só com serviço de verdade). Não rodados: `make test-ui`, `make test-sql`,
`make security` e o E2E do `trilha dev` no Windows (pulado por desenho).
