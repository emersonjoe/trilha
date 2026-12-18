# Spec 196 — `TestRunWithToolsInParallel` media paralelismo pelo relógio

- **Issue**: nenhuma aberta — a falha é da CI da `main` no commit da v0.168.2 (0e15695), job
  `test (1.25)`, execução 50377501664; a constituição manda tratá-la como a primeira tarefa.
- **Branch**: `196-agente-paralelo-instavel`
- **Versão**: 0.169.1 (só teste; sem mudança de runtime)

## Por quê

A CI da `main` ficou vermelha na v0.168.2: `ai/agent_test.go:38: tools should run in parallel`
(0,06 s), num commit que não tocou `ai/`. O teste afirmava paralelismo medindo o tempo total de
`Run` — duas idas ao modelo falso por HTTP mais as ferramentas de 20 ms — contra um teto de 55 ms.
Num runner carregado o tempo passa do teto com as ferramentas em paralelo.

## Causa (provada)

Reproduzido aqui com o teste antigo: binário com `-race`, `GOMAXPROCS=1`, 16 processos `yes` e
`-test.count=300` → **10 de 300 reprovaram** com a mensagem da CI. O código de `ai/agent.go` roda
as chamadas em goroutines (`sync.WaitGroup`); o que falha é a medida, não o paralelismo.

## O que muda

O teste prova o paralelismo pela sobreposição: cada chamada espera, até 2 s, que as três tenham
começado, e o teste exige que as três tenham estado em voo juntas. Provas:

- serializando as chamadas de propósito (um `wg.Wait()` dentro do laço, só local, não commitado):
  reprova com "at most 1 of 3 calls were in flight together";
- com o código real, nas mesmas condições de carga que reprovavam 10/300: 300/300.

A falha do job `ui (chromium)` no mesmo commit foi do `actions/checkout`: o runner não alcançou
`github.com:443` ("Could not connect to server"); nada a corrigir aqui, e o mesmo job passou no
commit seguinte (cb40004).

## Constitution Check

| Princípio | Como respeita |
|---|---|
| VI — teste instável | causa corrigida, não pulado; regressão vista vermelha antes |

## Tarefas

- [x] T001 Reproduzir sob carga (10/300)
- [x] T002 Medir sobreposição; ver vermelho com as chamadas serializadas
- [x] T003 `CHANGELOG.md`, `version`, `ROADMAP.md`; suíte; release 0.169.1

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `make test` (verde) e `go test -count=1 -json ./...` (com subtestes) | 1676 | 0 | 2 |
