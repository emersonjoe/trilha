# Spec 203 — A página diz o que o documento dela tem

- **Issues**: #347, #348 — a fonte do escopo.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.177.0

## Por quê

O único recado da página ao layout raiz era o título. Uma tela inteira obrigava todas as outras páginas
a mudar de pasta. E o `islands.d.ts`, que é do editor, saía para qualquer visitante.

## Jornada e risco

Navegar e listar: a página abre sem a folha de estilo dela, ou a seguinte fica com a folha da anterior.
Segurança percebida: as props das ilhas de trás do login ficam legíveis de fora.

## Decisões

- **O framework escreve no documento pronto**, sem ponto declarado no layout: funciona com `h`, templ e
  `html/template`, e nenhum projeto precisa mudar o layout para usar.
- **Sem o `Root` por pasta** que a issue põe como alternativa. O `c.Bare()` resolve o caso relatado sem
  convenção nova no scanner; uma segunda moldura completa continua sendo `Bare` mais um componente.
- **A navegação no cliente carrega essas páginas inteiras.** A issue não cita o caso: a troca de região
  mantém o documento, então a folha não entraria, e na saída não sairia. É o mecanismo da #341. `Meta` e
  `Canonical` comuns não contam, senão uma descrição por página desligaria a navegação do site.
- **A página de erro volta para a moldura do site**, e esquece o que a página pediu.
- **O `islands.d.ts` fica onde está**, porque os módulos o importam por esse caminho; a produção é que
  não o serve, e o `trilha build` não o embute.
- **A união vem das constantes Go**, não do `trilha.Enum`, que é valor de execução. O `.ts` de vídeo
  (HLS) não é acusado: começa com o byte de sincronia do MPEG.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| I — convenção antes de configuração | nenhum arquivo novo; o layout raiz não muda |
| VI — teste primeiro | ordem, deduplicação, vazamento entre páginas, fragmento, erro, e o exemplo |

## Segurança e privacidade

- **Fronteira**: valor da página → HTML do documento. Tudo passa pelo escape do `h`; classe e atributo
  do `<body>` são escapados antes de entrar. ASVS 5.0 V1.2 e V13.4; Top 10:2025 A02 e A05.
- **O `Bare` não tira proteção**: middleware roda como antes, e a referência diz que proteção não mora em
  layout.

## Tarefas

- [x] T001 `head.go` e testes; `examples/blog/app/tela` sem a moldura
- [x] T002 `generate page --bare`
- [x] T003 `.d.ts` fora da produção e do binário; aviso no `audit`; união de constantes
- [x] T004 Referências e receita em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** A folha da página sai versionada no `<head>` dela e em nenhum outro.
- **SC-002** Página `Bare` não contém `ui-header`; a vizinha contém.
- **SC-003** O binário de produção responde 404 em `/islands.d.ts`.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1744 | 0 | 2 |
| Navegador | `uitest/` (motor: Chromium) | 51 cenários | 0 | 0 |
