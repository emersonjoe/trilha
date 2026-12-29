# Spec 206 — O que o primeiro jogo pediu da sala

- **Issue**: #340 — retorno do primeiro app a avaliar o `room`, antes do lançamento.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.180.0

## Por quê

Três casos em que o app teria de contornar a sala: quem reconecta encontra a própria vaga ocupada, quem
manda diferenças não sabe que uma se perdeu, e quem quer saber dos passos perdoados perde as métricas.

## Jornada e risco

Tempo real: a pessoa volta e não consegue entrar, ou joga sobre um estado errado sem ninguém notar.

## Decisões

- **`Options.OnePerWho`, e não `Room.Kick(who)`**: expulsar e entrar em duas chamadas é a corrida que o
  pedido quer evitar. A troca acontece sob a trava da sala, antes de contar as vagas.
- **`Member.Dropped()` é um contador**, e o app decide como refazer o estado.
- **`Room.LoopWith`** recebe um `Loop` inteiro; o `Room.Loop` não muda.
- **A ordem do `Inbox` entre membros não é reproduzível**, e a referência passa a dizer o que gravar.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | nada novo |
| VI — teste primeiro | sala cheia, sala de uma pessoa só, conta do que se perdeu, métricas mantidas |

## Segurança e privacidade

- **Fronteira**: com `OnePerWho`, quem escolhe o próprio nome derruba os outros. O padrão é desligado, e a
  documentação manda tirar o nome da sessão. ASVS 5.0 V8.2; Top 10:2025 A01.

## Tarefas

- [x] T001 `OnePerWho`, `ErrReplaced`, `Dropped`, `LoopWith` e testes
- [x] T002 Referência em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1756 | 0 | 2 |
| Corrida | `go test -race -count=3 ./room` | todos | 0 | 0 |
| Navegador | `uitest/` (motor: Chromium) | 52 cenários | 0 | 0 |
