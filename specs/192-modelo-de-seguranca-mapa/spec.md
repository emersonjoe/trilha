# Spec 192 — `SECURITY-MODEL.md` mapeado ao OWASP e a página pós-React2Shell

**Feature Branch**: `192-modelo-de-seguranca-mapa` | **Created**: 2026-12-17 | **Status**: Entregue (0.168.1)

- **Roadmap**: B7. **Versão**: 0.168.1 (documentação e dois testes de regressão; sem mudança de runtime)

## Jornada e risco

Jornada: quem audita ou avalia migrar de Next.js procura o que o framework cobre. Pior impacto:
afirmação de controle que não existe, que vira falsa segurança. Por isso cada linha cita um
arquivo ou teste que vimos, e a coluna "não coberto" é obrigatória.

## O que muda

1. `SECURITY-MODEL.md` e `docs/pt-BR/SECURITY-MODEL.md`: tabela OWASP Top 10:2025 (lista final
   conferida em top10.owasp.org/2025: A01 a A10) e tabela curta do Top 10 for Agentic
   Applications 2026 (ASI01 a ASI10, nomes conferidos em fontes secundárias; o
   documento original do OWASP GenAI não foi aberto), restrita a `ai`, `ai/mcp` e `trilha mcp`.
2. Página `cookbook/after-react2shell` e `receitas/depois-do-react2shell`, ligada no índice, no
   `from-next`/`do-next` (via CLI reference) e em `docs.go`. Fontes: comunicado do React
   (CVE-2025-55182, 3/12/2025) e postmortem da Vercel (CVE-2025-29927). Sem tabela de números.
3. Testes que fixam as afirmações novas: `TestNoRequestHeaderSkipsTheMiddleware` (cabeçalho
   `x-middleware-subrequest` e outros não pulam o guarda) e
   `TestNoPayloadDrivenDeserializationPackages` (nenhum `gob`/`plugin`/`unsafe` fora de testes).
   Ambos passaram na primeira rodada porque descrevem o comportamento existente; o primeiro
   exigiu corrigir a própria asserção (o pedido de fragmento redireciona por `204` +
   `Trilha-Location`), o que está dito na página.

## Fora de escopo

Mudar qualquer controle; mapear ASVS item a item.

## Constitution Check

Princípio VI: teste no nível mais baixo que prova; público em inglês com tradução pt-BR no
mesmo commit; VII: nenhuma afirmação sem prova.

## Tarefas

- [x] T001 Conferir a lista do OWASP e as duas CVEs nas fontes oficiais
- [x] T002 Testes de regressão (A01, A08)
- [x] T003 Tabelas en e pt-BR
- [x] T004 Página en e pt-BR, índice, `docs.go`
- [x] T005 `make test`, `make security`, release 0.168.1

## Evidências

Números no relatório da release.

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `make test` (`go test -json`, com subtestes) | 1668 | 0 | 2 |
| Segurança | `make security` (no `release.sh`) | verde | 0 | — |
