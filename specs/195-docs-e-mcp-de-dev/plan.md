# Plano — spec 195

## Contexto técnico

Go (piso do `go.mod`: 1.22), só biblioteca padrão. Testes: `go test` (unidade em
`site/manual`, `internal/dev`, `cmd/trilha`; E2E em `cmd/trilha/e2e_test.go` com a CLI
compilada e um `trilha dev` de verdade).

## Desenho

- **Páginas**: `site/internal/docs` já embute `content/` (en e pt). `cmd/trilha` não pode
  importar um `internal` de `site/`; o pacote `site/manual` é a porta: converte `docs.Page` no
  seu `Page`, resolve tópico (`Find`: caminho de qualquer locale, depois slug do locale; slug
  ambíguo devolve candidatos) e busca (`Search`: todas as palavras, título pesa mais), e monta
  as duas ferramentas MCP.
- **`trilha docs`** (`cmd/trilha/docs.go`): `--lang` em qualquer posição (como no `add`,
  #254); escrita num `io.Writer` para teste.
- **MCP de dev** (`internal/dev/devmcp.go`): `devLog` é um `io.Writer` ao lado do terminal
  (`tee`): linhas inteiras, redigidas, num anel; erros classificados por prefixo/marcador; o
  `fail` registra o build inteiro. `inspect` passa a ser a função que o inspetor e o
  `list_routes` compartilham (uma varredura, dois leitores; JSON por tags). O servidor MCP é
  construído uma vez (`sync.Once`) com as ferramentas do supervisor mais `Server.Tools`, que a
  CLI preenche com `manual.Tools(version)`. `localOnly` decide o 403.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| I — convenção sobre configuração | nenhuma convenção nova em `app/`; o endpoint aparece sem configurar |
| II — só biblioteca padrão | `embed`, `net/http`, `regexp`; `TestNoExternalDeps` segue verde |
| III — piso do Go | nada acima de 1.22 |
| IV — gerador determinístico | não tocado |
| VI — teste primeiro | testes de `internal/dev` escritos antes (não compilavam); `site/manual` e `trilha docs` com teste de unidade; E2E com processo real |
| VII — segurança por padrão | loopback/Host/Origin, redação, nada em produção, sem ambiente |
| Idioma | código e mensagens em inglês; CLI en/pt; referência `cli` e `mcp` em en e pt no mesmo commit; specs em pt-BR |

## Complexity Tracking

| Exceção | Por quê | Alternativa recusada |
|---|---|---|
| pacote público sob `site/` | as páginas estão em `site/internal/docs` e `internal` só é visível sob `site/` | mover `content/` para fora do site: mexe no site inteiro e nos testes de navegação |
| +2,2 MB no binário da CLI | as duas línguas, todas as páginas | só en: o público pt perderia a documentação offline |
