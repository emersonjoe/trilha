# Spec 190 — Limpeza do bloco A

**Feature Branch**: `190-limpeza-bloco-a` | **Created**: 2026-12-17 | **Status**: Entregue (0.167.1)

- **Versão**: 0.167.1 (spec curta, sem mudança de comportamento)

## O que muda

1. `ROADMAP.md`: o item 153 (bloco A) marcado como entregue nas 0.163.0 a 0.167.0, como os
   anteriores; o título "Onde o Trilha está" nomeia a 0.167.1.
2. `bench/agent/apps/*/public/ui.css` **não são regravados**. O `bench/agent/apps` e o
   `baseline` são as fixtures de partida da régua de tokens (`benchFixtures` em `fixture.go`,
   `TestScenarioApps`), cujos prompts e baselines estão congelados de propósito. Regravar o
   `ui.css` com o kit atual moveria o ponto de partida que a régua mede; a cópia só acompanha
   o kit numa nova medição do mantenedor, não numa release.
3. Páginas `agentic-runner` e `agentic-cloud` do site: **fora desta spec**. A PR #320 (aberta)
   edita as mesmas quatro páginas para runner 0.7.0 e cloud 0.21.0; escrever o 0.7.1/0.7.2
   (runner) e o 0.22.0/0.22.1 (cloud) agora conflitaria com ela. Fica para depois da fusão da #320.

## Jornada e risco

Jornada: quem lê o roadmap vê o que já saiu. Pior impacto: planejar contra um estado velho.

## Tarefas

- [x] T001 `ROADMAP.md`, `CHANGELOG.md`, `version`
- [x] T002 `make test`, `make security`; `release.sh 0.167.1`

## Evidências

Preenchidas no CHANGELOG/relatório da release; os números da suíte estão no relatório final.
