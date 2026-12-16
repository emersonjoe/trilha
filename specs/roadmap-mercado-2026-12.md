# Roadmap de mercado — dezembro de 2026

Revisão de stack, segurança e atualizações de **todos os repositórios da Trilha**, feita em
16/12/2026, cruzada com o que o mercado entregou em 2026. Cada item tem a evidência que o
motivou, o repositório dono e o tamanho (mecânico ou de desenho). Este arquivo é a origem da
**Fase 12** do `ROADMAP.md`; o escopo de cada item vive na issue do repositório dono.

## O que a revisão encontrou

| # | Achado | Evidência | Gravidade |
|---|---|---|---|
| 1 | Três versões prontas e não publicadas (0.163.0, 0.164.0, 0.164.1): correções de segurança paradas em PR | PRs #322 → #325 → #326 verdes; última tag `v0.162.1` | alta |
| 2 | `make security` falha: o Go fixado (1.26.10) tem 6 avisos na biblioteca padrão, corrigidos na 1.26.12 | `Makefile:4`; GO-2026-7052, 7051, 7049, 7039, 7037, 6859 | alta |
| 3 | Piso `go 1.22` fora de suporte; só 1.26 e 1.27 recebem correção. Scaffold e receita de Docker ainda entregam 1.22 | `go.mod`, `internal/scaffold/templates/base/go.mod.tmpl:3`, cookbook `docker.md:13`, `ci.yml:12` | alta |
| 4 | Dependabot só olha a raiz; `otel/`, `sqltest/`, `uitest/` e `bench/` ficam de fora (foi de onde veio a #321). Alertas, secret scanning e proteção de push desligados no GitHub | `.github/dependabot.yml`; API devolve 403 "disabled" | alta |
| 5 | `trilha-cloud` em `trilha v0.133.0` e `trilha-runner` em `v0.123.0`: sem as correções da 0.162.0 (SSRF, upload, redirect, CSV) | `go.mod` de cada um | alta |
| 6 | Sandbox do `trilha-runner` com saída livre para a internet (bridge comum), sem limite de disco nem de descritores | `sandbox/sandbox.go:156,292` | alta |
| 7 | `trilha-cloud`: imagem final é a do `golang` inteira, sem digest; Go 1.26.10 fixado no CI e no Dockerfile; Prometheus 2.53 e Grafana 11.1 antigos | `Dockerfile`, `deploy/eoslab` | média |
| 8 | `trilha-spec` anuncia MCP `2025-03-26`; a revisão estável é a `2026-07-28` (sem sessão, `server/discover`, tarefas como extensão) | `mcp/server.go:20` | média |
| 9 | Módulos opcionais atrasados: `sqltest` com sqlite 30 versões atrás, `otel` 1.45 → 1.48, `uitest` com Playwright antigo | `go list -m -u all` | média |
| 10 | Release sem SBOM, sem tag assinada, sem `go mod verify` | `scripts/release.sh` | média |
| 11 | Issues abertas: #323 (causa da recusa no Callback), #324 (parar de ler `trilha_csrf` em HTTPS), #327 (`ui.css` vence a cor de link do app); cloud #26 e #35 | GitHub | média |
| 12 | `trilha-work`: bump para `trilha v0.162.1` e Go 1.26.12 feito e **não commitado**; `instalar-backup.sh` pendente de sudo; CVEs de Nextcloud, Collabora e mailcow aguardando correção do fornecedor | `git status`, `docs/seguranca/2026-11-01-cves-e-incidente.md` | média |
| 13 | `trilha-app`: só plano (specs 000–014) e o deploy do Trilha ID; nenhum código de app | árvore do repositório | — |

## O que o mercado fez em 2026

- **Go**: 1.26 (fev) e 1.27 (ago) são as versões suportadas. 1.27 traz `encoding/json/v2`,
  `uuid`, `MaxHeaderValueCount`, `httptest.NewTestServer` para `synctest`, ML-DSA.
- **Go na web**: sem framework dominante (Gin 48%, Echo 16%, Fiber 11%); htmx 4.0 saiu em
  agosto com morph embutido e `fetch`; templ segue o padrão para SSR.
- **Concorrentes**: Next.js 16.2 embarca `AGENTS.md`, documentação versionada dentro do
  pacote e MCP de desenvolvimento; Laravel Boost faz o mesmo. React2Shell (CVSS 10, RCE em
  RSC) e o bypass de middleware por cabeçalho viraram argumento contra a pilha React. Rails
  8.2 passa a conferir CSRF por `Sec-Fetch-Site` antes do token.
- **Agentes**: MCP `2026-07-28` é uma quebra grande; A2A 1.0 estável; `AGENTS.md` e MCP
  estão na Linux Foundation. Agent HQ, Codex e Cursor rodam o código fora da infraestrutura
  do cliente — o espaço do runner próprio é isolamento auditável: saída negada por padrão,
  DNS filtrado, segredo injetado por proxy.
- **Segurança**: OWASP Top 10:2025 cria "falhas de cadeia de suprimento" (A03) e "condições
  excepcionais mal tratadas" (A10); OWASP Agentic Top 10 2026; CRA europeu com reporte desde
  11/09/2026 para quem comercializa; Shai-Hulud chegou a um módulo Go.

## Fase 12 — o que fazer, em ordem

### Bloco A — agora (mecânico, uma sessão por repositório)

| Item | Repositório | Entrega |
|---|---|---|
| A1 | trilha | Go do portão de segurança na última 1.26.x; publicar 0.163.0, 0.164.0 e 0.164.1; fechar #321, #317, #318 |
| A2 | trilha | 0.165.0: parar de ler o `trilha_csrf` sem prefixo em HTTPS (#324) |
| A3 | trilha | Manutenção de dezembro: Dependabot em todos os módulos, CI também em 1.26 e 1.27, receita de Docker e scaffold sem Go 1.22 no build, dependências de `otel`/`sqltest`/`uitest`, `:where()` no `ui.css` (#327) |
| A4 | trilha | A causa da recusa do Callback chega ao app, com a mensagem pública ainda genérica (#323) |
| A5 | trilha-cloud | Go 1.26.12+, dependências, `trilha` na última tag, teste de transporte corrigido, imagem final enxuta com digest, Dependabot, Prometheus/Grafana atuais; release 0.22.0 |
| A6 | trilha-runner | `trilha` na última tag, `permissions` no `ci.yml`, Dependabot, `--tmpfs` com tamanho e `--ulimit`; release 0.7.1 |
| A7 | trilha-spec | Dependabot; negociação de versão do MCP até `2025-11-25`; issue com o plano da `2026-07-28` |

### Bloco B — desenho (uma spec cada, depois do bloco A)

| Item | Repositório | Por quê |
|---|---|---|
| B1 | trilha-runner | Saída de rede negada por padrão, com lista de destinos por run (0.8.0). É o diferencial frente a Agent HQ, Codex e Cursor |
| B2 | trilha, trilha-spec | MCP `2026-07-28` no `ai/mcp`, no `trilha mcp` e no servidor do spec |
| B3 | trilha | Subir o piso para Go 1.26 (**decisão do dono**: muda o princípio III e o que um consumidor antigo compila) e, com ele, `os.Root` nos caminhos de arquivo e `Sec-Fetch-Site` antes do token no CSRF |
| B4 | trilha | Documentação da versão embutida no binário e MCP de desenvolvimento (rotas, erros, logs), como Next 16.2 e Laravel Boost; reforça o Tokens 70 |
| B5 | trilha | Cadeia de suprimento no `trilha new`: workflow com `govulncheck`, SBOM e Actions por SHA; tag assinada e SBOM na release do próprio framework (OWASP A03, CRA) |
| B6 | trilha-cloud | PR automático e "Aprovar e mesclar" pelo portal (#26); causa do E2E instável no WebKit (#35) |
| B7 | trilha | `SECURITY-MODEL.md` mapeado ao OWASP Top 10:2025 e ao Agentic Top 10; página "saindo do Next depois do React2Shell" no `migrate next` |

### Bloco C — observar, sem compromisso

- A2A 1.0 no `trilha-spec` (SDKs ainda em prévia).
- `encoding/json/v2` (mais estrito por padrão) nas APIs e no `ai`.
- htmx 4 e Datastar: nada a fazer no núcleo, que não embarca nenhum dos dois.
- `trilha-app`: segue em plano; depende do Trilha ID em produção.

## Fora do alcance dos agentes (precisa do dono)

- Ligar alertas do Dependabot, secret scanning, proteção de push e ruleset da `main` nas
  configurações do GitHub dos quatro repositórios.
- `trilha-work`: commitar o bump que já está na árvore e rodar `deploy/instalar-backup.sh`
  com sudo.
- Decidir o piso de Go (B3).

## Modelos por tarefa

| Trabalho | Modelo | Motivo |
|---|---|---|
| Inventário de versões e configuração | Haiku | leitura e tabela, sem julgamento |
| Auditorias, pesquisa de mercado, blocos A1–A7 | Sonnet | mudança guiada por teste, com portão de release |
| B1 (egress do sandbox), B2 (MCP novo), B3 (CSRF) | Opus | desenho de segurança e quebra de protocolo |
| Síntese e roadmap | Fable | cruzar as quatro revisões |
