# Spec 201 — `ai/mcp` confere a Origin em toda revisão

- **Issue**: #332 — a fonte do escopo. A decisão pendente foi delegada pelo dono em 2026-12-29.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.175.0

## Por quê

A especificação manda o servidor validar a `Origin`; as revisões com `initialize` respondiam a
qualquer uma e emitiam sessão.

## Jornada e risco

Segurança percebida: um site qualquer usa o navegador do visitante para chamar as ferramentas da app.

## Decisões

- **Ligar em todas as revisões, por padrão**, com `Server.AllowedOrigins` para a exceção.
- **A origem que o `Config.CORS` nomeia passa sozinha.** Um cliente de navegador entre origens só
  funciona hoje porque o CORS o deixa ler a resposta; quem nomeou a origem não sente a mudança. O
  CORS `"*"` não conta: é o caso que a issue aponta como risco.
- **Correção de premissa**: comparar `Origin` com `Host` não barra DNS rebinding, porque no ataque os
  dois são o nome do atacante. Quem barra é o `Config.AllowedHosts`. As referências diziam o contrário.

## Segurança e privacidade

- **Fronteira**: navegador de outro site → `/mcp`. ASVS 5.0 V3.5; Top 10:2025 A01.
- **Exceções**: `"*"` desliga; sem `AllowedHosts`, o DNS rebinding continua possível. Ambas ditas no
  `SECURITY-MODEL` nas duas línguas.

## Tarefas

- [x] T001 Teste nas três eras, com lista, CORS nomeado, CORS `"*"` e `null`; depois o código
- [x] T002 Referência e `SECURITY-MODEL` em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`

## Aceitação

- **SC-001** `Origin` alheia recebe 403 em toda revisão e nenhum `Mcp-Session-Id`.
- **SC-002** Sem `Origin`, as respostas antigas continuam byte a byte iguais
  (`TestLegacyAnswersAreUnchanged`).

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1733 | 0 | 2 |
