# Spec 187 — O cookie de CSRF sem prefixo deixa de ser lido em HTTPS

**Feature Branch**: `187-csrf-drop-bare` | **Created**: 2026-12-16 | **Status**: Entregue (0.165.0)

- **Issue**: #324 — a fonte do escopo.
- **Branch**: `187-csrf-drop-bare`
- **Versão**: 0.165.0

## Por quê

A 0.164.0 (spec 185) passou o cookie para `__Host-trilha_csrf` em HTTPS, mas manteve uma
transição: sem o cookie com prefixo, `checkCSRF` ainda conferia o `trilha_csrf` antigo, para
que formulários abertos antes do deploy não respondessem 403. Enquanto isso existe, quem não
carregou nenhuma página desde o deploy continua exposto a um `trilha_csrf` plantado por
subdomínio. A janela prometida acaba na 0.165.0.

## Jornada e risco

Jornada: enviar um formulário com sessão em HTTPS. Pior impacto de manter a transição: CSRF por
valor plantado (login CSRF, ação em nome da vítima). Pior impacto de remover: um formulário
aberto antes do deploy da 0.164 responde 403 uma vez, e a pessoa recarrega a página.

## O que muda

Em HTTPS, uma requisição que traz só `trilha_csrf` responde 403 (`missing CSRF cookie`). Em HTTP
simples e com nome de cookie definido pelo app nada muda.

## Fora de escopo

Cookie de sessão e outros cookies; o nome continua configurável em `Config.CSRF.Cookie`.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | só remove código |
| VI — teste primeiro | `TestCSRFBareCookieRefusedOverHTTPS` falhou (200) antes da remoção |
| VII — segurança por padrão | fecha a janela de valor plantado (ASVS 5.0 V3 cookies, V7 sessão) |

## Segurança e privacidade

- Fronteira: cookie vindo de subdomínio irmão ou de HTTP em domínio pai.
- Riscos OWASP Top 10:2025: A01 (controle de acesso) e A07 (autenticação) pelo CSRF.
- Sem segredo, dado pessoal ou log novos; o evento `csrf` 403 já existe.

## Tarefas

- [x] T001 Teste que falha: só `trilha_csrf` em HTTPS responde 403 (inverte o da transição)
- [x] T002 Remover o bloco "Transition for 0.164 only" de `checkCSRF`
- [x] T003 Documentação en e pt-BR (`reference/app`, `referencia/app`)
- [x] T004 `CHANGELOG.md` (Removed), `version`, `ROADMAP.md`
- [x] T005 `make test` e `scripts/release.sh 0.165.0 --issues "324"`

## Aceitação

- **SC-001** Em HTTPS, `POST` com só `trilha_csrf` e o token certo responde 403.
- **SC-002** Em HTTP simples, o mesmo `POST` passa.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI | `make test` | 1654 | 0 | 2 |

Sem cenário de navegador: a mudança é uma remoção coberta em unidade.
