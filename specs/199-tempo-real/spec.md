# Spec 199 — Tempo real: a guarda do WebSocket, as salas e o serviço de longa duração

- **Issues**: #339, #340 — a fonte do escopo. Uma spec só porque o encerramento é um só: sockets,
  salas e serviços saem em ordem.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.173.0

## Por quê

Quem abre um WebSocket numa rota reescreve a conferência de Origin, os limites, a contagem e o
encerramento, e é nessa parte que se erra em segurança. Depois reescreve salas e laço, que é onde
nascem o vazamento de goroutine e a condição de corrida.

## Jornada e risco

Interação rica, para quem usa; para quem escreve, o pior caso é outro site abrir um WebSocket com a
sessão do visitante (CSWSH) e agir por ele.

## Decisões

- **#339: alternativa (b)**, biblioteca do app. A referência do `ctx` já registra por que o protocolo
  fica fora do framework (fragmentação, controle intercalado, UTF-8, os 500 casos da Autobahn): a app
  pode pôr uma biblioteca no `go.mod` dela, mas não pode tirar essas linhas do framework. O que a
  issue pede — Origin, sessão, limites, métricas, encerramento, teste — não depende do protocolo.
  A (a) continua possível depois, sobre o mesmo `Ctx.Socket`.
- **Tamanho da mensagem fica com a biblioteca** (`SetReadLimit` fecha com 1009); provado no exemplo.
- **`Service` morto não é reiniciado**: só quem escreveu sabe se repetir é seguro. Ele derruba a
  prontidão, como a issue pede; `nil` é ter terminado, e não derruba.
- **Chave da sala não vira rótulo de métrica**: seria uma série por partida.
- **O `room` tem entrada além da saída** (`Say`/`Inbox`), que a issue descreve em prosa e não estava
  na lista de métodos: sem ela cada projeto voltaria a guardar um canal por sala.
- **CSP**: `connect-src 'self'` cobre `ws:`/`wss:` do mesmo host. Provado no Chromium por
  `TestUIWebSocketUnderTheDefaultPolicy`; no WebKit e no Firefox a prova é a CI. O defeito do WebKit
  é o 201591, fechado como duplicata do 235873; há relato, não verificado, de que ia até o 15.3.

## O que muda

`Ctx.Socket(SocketOpts)`, `Socket.{Context,OnEnd,End,Allow,Done}`, `App.Service`,
`App.StartServices`, `TestClient.WebSocket`, pacote `room`. Encerramento: sockets (1001) → serviços →
ganchos do `OnShutdown`, com um `Timeouts.Shutdown` por parte; um cliente que não responde é cortado
na metade do prazo.

## Fora de escopo

Difusão entre instâncias (documentada: afinidade pelo caminho, ou um intermediário) e o protocolo.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | `room` e o núcleo sim; `coder/websocket` só em `examples/tempo-real`, com `go.mod` próprio |
| IV — superfície vigiada | `room` entra em `pacotesPublicos` e no `api/current.txt` |
| VI — teste primeiro | corrida, ordem, cliente lento, deriva com relógio falso, goroutine sobrando; exemplo com conexões de verdade; cenário de navegador |
| VII — segurança por padrão | Origin conferida sempre; o que é opcional está dito como aberto no `SECURITY-MODEL` |

## Segurança e privacidade

- **Fronteira**: navegador de outro site → rota com cookie. ASVS 5.0 V4.4 (WebSocket) e V3.5;
  Top 10:2025 A01 e A07.
- **Exceções**: sem `Check`, a conexão sobrevive à sessão; sem `Key`, não há teto por pessoa; o
  `Hijack` puro não confere nada. As três estão no `SECURITY-MODEL.md`.
- O motivo que vai no fechamento não carrega o erro do `Check`; ele fica no log.

## Tarefas

- [x] T001 `service.go`, `socket.go` e testes com conexão crua
- [x] T002 `room/` com `-race`
- [x] T003 `examples/tempo-real`; `make test-realtime` na CI; cenário em `uitest/`
- [x] T004 Referência em en e pt, exemplos, `SECURITY-MODEL.md` nas duas línguas
- [x] T005 `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** Outra origem recebe 403, sem sessão 401, mensagem acima do limite fecha com 1009.
- **SC-002** O encerramento fecha as conexões com 1001 e `trilha_sockets_open` volta a zero.
- **SC-003** Dois clientes a 30 passos/s com um terceiro que nunca lê: ninguém atrasa.
- **SC-004** Entradas e saídas concorrentes passam com `-race`, e nenhuma goroutine sobra.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1715 | 0 | 2 |
| Exemplo | `make test-realtime` (`-race`) | 4 | 0 | 0 |
| Navegador | `uitest/` (motor: Chromium) | 49 cenários | 0 | 0 |

No navegador, pelo `trilha dev`: dois jogadores, 30 passos em 1 s. Ficou para a CI: Firefox e
WebKit, `make test-sql` e `make security`.
