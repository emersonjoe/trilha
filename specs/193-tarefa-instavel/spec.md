# Spec 193 — `TestTarefaRodaForaDaRequisicao` esperava pelo sinal errado

- **Issue**: #329 — a issue é a fonte do escopo. Carona: Dependabot #328 (`actions/setup-go`
  7.0.0 → 7.1.0) e o capítulo `learn/agentic-cloud` no trilha-cloud 0.24.0.
- **Branch**: `193-tarefa-instavel`
- **Versão**: 0.168.2 (correção de teste, pin de Action e documentação; sem mudança de runtime)

## Por quê

O job `windows` da CI caiu uma vez em `TestTarefaRodaForaDaRequisicao` com "a página continuou
perguntando depois de a tarefa terminar". Teste instável não é desligado: a causa tem de ser
achada.

## Causa (provada)

O teste esperava o **documento** ficar `pronto` e então pedia o fragmento, que diz
`Trilha-Poll: stop` só quando a **tarefa** já não está viva no motor. As duas coisas não
acontecem juntas: em `examples/blog/internal/tarefas/tarefas.go`, `processar` marca o documento
como `pronto`, depois chama `m.avisa` (grava as entregas de webhook) e só então volta; o motor
grava `done` em `task.(*Tasks).finish`, depois do retorno do handler. Entre o documento pronto e
a tarefa encerrada há uma janela, e o teste, que pesquisa a cada 3 ms, pode cair nela. No
Windows o relógio e o agendador têm granularidade maior, e foi onde caiu (0,03 s).

Como foi provado:

- Sem mexer em nada, não reproduziu aqui: `go test -race -count=200` (200/200) e o binário de
  teste com `-race`, `GOMAXPROCS=1`, 12 processos `yes` ocupando a CPU e `-test.count=500`
  (500/500), em darwin/arm64, Go 1.25.1.
- Alargando a janela de propósito (um `time.Sleep(50ms)` depois de `Marcar(…, "pronto")`, só na
  cópia local, não commitado): o teste antigo **reprovou** com a mesma mensagem da CI
  (`tarefas_test.go:89`). Com o teste corrigido e a mesma janela alargada, 20/20 passaram. A
  linha experimental foi removida.

Descartado: corrida de dados (o `-race` não acusou nada em 700 execuções); o fragmento ou o
`ui.TaskProgress` errado (ele lê o estado do motor, que é a fonte certa — com a tarefa
encerrada responde `stop`).

## O que muda

- O teste espera o fim da tarefa **no motor** (`Tasks.Get` até `!State.Live()`), confere que
  terminou `done` e que o documento ficou `pronto`, e só então afirma `Trilha-Poll: stop`. A
  afirmação do teste é a mesma; o que mudou é o sinal de sincronização. Sem `sleep`, sem
  afrouxar prazo.
- `actions/setup-go` 7.0.0 → 7.1.0 (SHA `d8cbb8045d7f43706b9177cceb36c1f91a6644d5`, conferido
  como a tag `v7.1.0` no GitHub) nos workflows `ci`, `bench`, `pages` — o mesmo diff do #328 — e
  também no `ci.yml` que o `trilha new` escreve, para o projeto novo nascer com o mesmo pin.
- `learn/agentic-cloud` e `aprender/agentico-cloud`: trilha-cloud 0.24.0 — runner v0.8.0
  fixado, rede do sandbox negada por padrão, política no manifesto do repositório do projeto,
  o que o diálogo e os detalhes da execução mostram, `proxy.golang.org, sum.golang.org` como
  ponto de partida para Go e a migração (403 do proxy).

## Fora de escopo

Mudar o exemplo para marcar o documento depois do motor (o handler não vê o fim do motor, e o
documento pronto antes do aviso é o comportamento que o exemplo ensina).

## Constitution Check

| Princípio | Como respeita |
|---|---|
| VI — teste primeiro | a regressão foi o experimento que reprova com o teste antigo; teste instável corrigido na causa |
| Idioma | capítulo en e pt-BR no mesmo commit |
| VII — segurança | pin por SHA mantido; nada de runtime muda |

## Segurança e privacidade

- Ativos e fronteiras: CI (Action de terceiro fixada por SHA). Nenhuma fronteira de runtime.
- Riscos OWASP Top 10:2025: A03 (cadeia de suprimento) — a Action continua fixada por commit.
- Segredos, dados pessoais, logs: nenhum.

## Tarefas

- [x] T001 Reproduzir; alargar a janela e ver o teste antigo reprovar
- [x] T002 Corrigir o sinal de espera; 20/20 com a janela alargada
- [x] T003 Pin do `setup-go` (repositório e scaffold)
- [x] T004 Capítulo do Cloud 0.24.0 (en, pt-BR)
- [x] T005 `CHANGELOG.md`, `version`, `ROADMAP.md`
- [x] T006 Suíte inteira e release 0.168.2

## Aceitação

- **SC-001** O teste só afirma "parou de perguntar" depois que o motor diz que a tarefa acabou.
- **SC-002** CI da `main` verde no commit da release, incluindo o job `windows`.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `make test` (verde) e `go test -count=1 -json ./...` (com subtestes) | 1668 | 0 | 2 |
| Segurança | `make security` (no `release.sh`) | ver release | | |

Sem teste: a correção não tem como reprovar de forma determinística na CI sem pôr um gancho de
atraso no exemplo; a prova da causa é o experimento descrito acima, que fica registrado aqui e na
issue. A troca do `setup-go` só é provada pela CI do commit da release.
