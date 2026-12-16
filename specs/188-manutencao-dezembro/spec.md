# Spec 188 — Manutenção de dezembro de 2026

**Feature Branch**: `188-manutencao-dezembro` | **Created**: 2026-12-16 | **Status**: Entregue (0.166.0)

- **Issue**: #327 (a regra de link do `ui.css`); o resto vem de `specs/roadmap-mercado-2026-12.md` (item A3).
- **Branch**: `188-manutencao-dezembro`
- **Versão**: 0.166.0

## Por quê

A revisão de dezembro achou: o Dependabot só olhava a raiz (os avisos do `otel/` passaram
despercebidos), o CI testava só Go 1.22 e 1.25 enquanto só 1.26 e 1.27 recebem correção, a
receita de Docker mandava compilar com `golang:1.22` e os módulos opcionais estavam atrasados.
Em separado, o Prosa mediu que a regra base de links do kit descarta a cor que o app declara.

## Jornada e risco

Jornadas: (1) quem escreve o app colore um link com classe própria e vê a cor; (2) quem publica
o app compila numa imagem com correções de segurança. Pior impacto: link ilegível (texto na cor
do fundo do chip ativo); binário de produção compilado com biblioteca padrão vulnerável.

## O que muda

- `ui.css`: `:where(.ui-body a:not(.ui-btn)) { color: inherit; }` — especificidade zero.
- `.github/dependabot.yml`: `gomod` para `/otel` (semanal), `/sqltest`, `/uitest`, `/bench`.
- CI: matriz do módulo raiz com 1.22, 1.25, 1.26 e 1.27; jobs auxiliares em 1.26.
- Cookbook `docker.md` (en e pt-BR): build em `golang:1.26`, e a frase de que `go` é piso.
- `sqltest/` em `modernc.org/sqlite` 1.64.0; `uitest/` em playwright-go 0.6401.0.

## Fora de escopo

Subir a diretiva `go 1.22` do `go.mod` raiz e do scaffold (decisão do dono, item B3 do
roadmap). Cópias de `ui.css` em `bench/agent/apps/*/public` (instantâneos de benchmark).

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | nenhuma dependência nova no runtime nem na CLI; só módulos de teste e CI |
| III — piso Go 1.22 | intocado; a matriz de CI mantém o job 1.22 |
| VI — teste primeiro | `TestUIAppLinkColourBeatsTheKitBase` falhou no Chromium antes do `:where()`; caso em `uitest/JORNADAS.md` |
| VII — segurança por padrão | Dependabot cobre todos os módulos; build do Docker em Go suportado |

## Segurança e privacidade

- Fronteiras: cadeia de suprimento (módulos de teste e CI); imagem de build do consumidor.
- ASVS 5.0 nível 2: V15 (componentes de terceiros e configuração segura de build).
- OWASP Top 10:2025: A03 (cadeia de suprimento).
- Sem segredo, dado pessoal ou log novos.

## Tarefas

- [x] T001 Teste de navegador que falha (cor do app descartada) + caso no catálogo
- [x] T002 `:where()` no `ui.css`
- [x] T003 Dependabot, CI, receita de Docker (en, pt-BR)
- [x] T004 Dependências de `sqltest/` e `uitest/` (`otel/` já foi a 1.48 na 0.163.0)
- [x] T005 `CHANGELOG.md`, `version`, roadmap de mercado e Fase 12 no `ROADMAP.md`
- [x] T006 `make test`, `make test-sql`, `make test-ui` (3 motores), `make security`; release

## Aceitação

- **SC-001** A cor que o app dá a `.chip.is-active` é a cor computada do link, sem repetir `.ui-body`.
- **SC-002** `make test-sql` passa com o sqlite novo; `make test-ui` passa nos 3 motores.
- **SC-003** O Dependabot lista os cinco módulos Go e as Actions.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI | `make test` | 1654 | 0 | 2 |
| Stores SQL (sqlite 1.64.0) | `make test-sql` | 3 | 0 | 0 |
| Navegador | `UITEST_BROWSERS=chromium,webkit make test-ui` | 49 cenários, nos dois motores | 0 | 0 |
| Navegador, Firefox | `UITEST_BROWSERS=all make test-ui` | — | todos | — |
| Segurança | `make security` | verde (incl. `otel/`) | 0 | — |

Os dois pulados do `make test` são `TestS3AoVivo` e `TestOIDCAoVivo` (serviço externo).

Sem teste e por quê: o Firefox não sobe nesta máquina (`Could not find profile folder`, no
build 1555 do Playwright e também na versão anterior do playwright-go) — o CI roda os três
motores. O PostgreSQL do `make test-sql` não foi conferido separadamente aqui. A matriz do CI
com Go 1.27 só se prova no CI. A cópia do kit em `examples/blog` foi regravada (`trilha ui
--force`, só o `ui.css`) e os goldens do blog atualizaram o hash do CSS.
