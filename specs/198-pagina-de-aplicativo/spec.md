# Spec 198 — Página de aplicativo em tela cheia: isolamento e CSP por rota

- **Issue**: #341 — a fonte do escopo.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.172.0

## Por quê

Uma página que desenha num canvas com worker e WebAssembly precisa do que a CSP padrão recusa, e o
único caminho era o `CSPExtra`, que abre o site inteiro.

## Jornada e risco

Interação rica (o jogo não abre) e segurança percebida: a permissão de uma página não pode seguir
quem navega para as outras.

## O que foi conferido no navegador (Chromium, política padrão)

| Afirmação da issue | Resultado |
|---|---|
| a CSP padrão bloqueia `new Worker(new URL('./sim.js', …))` | **não bloqueia**: `script-src 'self'` cobre o worker de arquivo; só o de `blob:` é recusado |
| o WASM pede `'wasm-unsafe-eval'` | confirmado, **e também dentro do worker**, que tem política própria |
| sem CORP, os arquivos de `public/` quebram numa página com COEP | **não quebram**: mesma origem não precisa de CORP |
| — (não estava na issue) | numa página isolada o **worker** não inicia se a resposta dele não levar COEP |

## O que muda

- `c.AllowWasm()`, `c.AllowBlobWorkers()`, `c.AllowBlobImages()`, `c.CrossOriginIsolate()`.
- `Security.COEP`, `Security.CORP`; `Config.Workers map[string]WorkerPolicy{Isolated, Wasm}`.
- Tipo de mídia de `.wasm`, `.js` e `.mjs` fixo; COEP recusado aparece no terminal do `trilha dev`.
- A navegação no cliente carrega de verdade a página relaxada, e ela não leva o script de navegação.

### Diferenças em relação à proposta

- `AllowWorkers` virou `AllowBlobWorkers`, porque o worker de arquivo já passa: o nome da issue faria
  todo mundo abrir `blob:` sem precisar.
- CORP automático em `public/` não entrou: não resolve nada e quebraria quem deixa outro site mostrar
  o seu logotipo. O que faltava era o COEP do worker, em `Config.Workers`.
- `AllowBlobImages` abre também `connect-src blob:`: o carregador de texturas do three.js busca o blob
  com `fetch`.
- A política do worker entra na versão do `Asset`: o cabeçalho é guardado com o arquivo por um ano.

## Fora de escopo

COEP `credentialless` por página (o Safari não tem; `Security.COEP` aceita) e CSP em `<meta>`.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| I — convenção | nada novo em `app/`; exemplo `/tela` e teste de integração |
| II — só biblioteca padrão | sim |
| VI — teste primeiro | premissas medidas no navegador antes da API; dois cenários no catálogo |
| VII — segurança por padrão | o padrão não muda; a relaxação é por resposta e por arquivo nomeado |

## Segurança e privacidade

- **Fronteira**: o script da origem. ASVS 5.0 V3.4 (cabeçalhos do navegador); Top 10:2025 A02.
- **Risco aceito**: `connect-src blob:` e `worker-src blob:` só alcançam endereços criados por script
  da própria origem, que já executa; um script injetado continua barrado pelo nonce.
- **Exceção**: a relaxação vale sobre `Security.CSP` do app, porque a chamada na rota é a decisão.

## Tarefas

- [x] T001 Medir as premissas; `isolate_test.go`, `internal/dev`, `ui/spec198_test.go`
- [x] T002 `isolate.go`, `security.go`, `static.go`, `ui.nav.js`, `internal/dev/report.go`
- [x] T003 `examples/blog/app/tela`, dois cenários em `uitest/`
- [x] T004 Receita e referência en e pt; `SECURITY-MODEL.md` nas duas línguas
- [x] T005 `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** `/tela` responde com COOP e COEP; `/blog` não muda.
- **SC-002** No navegador, `crossOriginIsolated` é verdadeiro na página e no worker, e o WASM roda.
- **SC-003** Saindo da página relaxada por um link da região, a seguinte recusa WASM.
- **SC-004** `.wasm` sai como `application/wasm`, comprimido.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1695 | 0 | 2 |
| Navegador | `uitest/` (motor: Chromium) | 48 cenários | 0 | 0 |

Ficou para a CI: Firefox e WebKit, `make test-sql` e `make security`.
