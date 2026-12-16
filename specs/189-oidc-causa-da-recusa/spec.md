# Spec 189 — A causa da recusa do Callback chega ao app

**Feature Branch**: `189-oidc-causa-da-recusa` | **Created**: 2026-12-16 | **Status**: Entregue (0.167.0)

- **Issue**: #323 — a fonte do escopo (opção 1 da issue).
- **Branch**: `189-oidc-causa-da-recusa`
- **Versão**: 0.167.0

## Por quê

`auth.fail` registra a causa no log e devolve um `HTTPError` sem nada dentro: o app não
distingue configuração (`redirect_uri_mismatch`), sessão expirada e `access_denied`, e o Farol
precisou de um `RoundTripper` no endpoint de token para ler um campo de texto.

## Jornada e risco

Jornada: entrar pelo provedor e, quando falha, a pessoa (ou o dono do app) saber o que fazer.
Pior impacto: um 401 opaco num app que nunca loga ninguém. Risco da correção: vazar detalhe do
provedor para a tela — por isso a `Message` continua genérica e a causa não entra em `Error()`.

## O que muda

```go
type HTTPError struct { Code int; Message string; Err error }
func (e *HTTPError) Unwrap() error
```

`auth.fail` devolve `&HTTPError{401, "could not authenticate", Err: err}`. Nenhum outro
comportamento muda: o corpo da resposta, o log e o evento de segurança são os mesmos.

## Fora de escopo

Gancho `OnLoginFailure` e erros tipados por causa (opções 2 e 3 da issue): a opção 1 já deixa o
app ler a causa; um tipo por causa é superfície de API a manter sem pedido concreto.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | só `errors` |
| VI — teste primeiro | `TestCallbackRefusalCauseReachesTheApp` falhou (causa `nil`) antes da mudança |
| VII — segurança por padrão | a tela segue genérica; teste afirma que o corpo não traz a causa |

## Segurança e privacidade

- Fronteira: provedor externo → app. A causa vem do provedor (texto não confiável): só vai para
  quem o app escolher, nunca para a tela por padrão (ASVS 5.0 V16 tratamento de erros, V10 OAuth/OIDC).
- OWASP Top 10:2025: A10 (condições excepcionais) e A09 (registro e alerta).
- Sem segredo novo: o erro do endpoint de token traz o campo `error`, não o `client_secret`.

## Tarefas

- [x] T001 Teste que falha: a causa chega ao app e a tela fica genérica (3 causas)
- [x] T002 `HTTPError.Err`/`Unwrap` e `auth.fail`
- [x] T003 Regressão no raiz: `Err` fora de `Error()` e da resposta
- [x] T004 Documentação en e pt-BR (`erros`, `auth`), `CHANGELOG.md`, `version`, `ROADMAP.md`
- [x] T005 `make test`, `make security`; `scripts/release.sh 0.167.0 --issues "323"`

## Aceitação

- **SC-001** `errors.Unwrap` do erro de `Callback` devolve a causa (provedor, state, troca do código).
- **SC-002** A resposta ao navegador é 401 "could not authenticate", sem a causa.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI | `make test` | 1659 | 0 | 2 |
| Segurança | `make security` (no `release.sh`) | verde | 0 | — |

Os dois pulados são `TestS3AoVivo` e `TestOIDCAoVivo` (serviço externo). `api/current.txt`
regravado (`make api`): `HTTPError.Err` e `Unwrap`, aditivos.

Sem teste: contra um provedor real (`TestOIDCAoVivo` pula sem serviço); a recusa de assinatura do
ID token e de PKCE usam o mesmo `fail`, coberto pelas três causas do teste e pelo
`TestCallbackRefusals` existente.
