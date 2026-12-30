# Spec 209 — O runtime da ilha acompanha a versão

- **Origem**: retorno do primeiro app a usar `c.IslandAssets`, na 0.181.1, sem issue.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.181.2

## Por quê

O `public/ui.island.js` é copiado para o app. Quem sobe a versão da Trilha e não roda o `trilha ui` fica com
o runtime antigo: o `trilha check` aprova, e a ilha quebra no navegador. E um arquivo sem o cabeçalho só
saía com `--force`, que troca o kit inteiro.

## Jornada e risco

Interação rica: a tela para de funcionar depois de uma atualização que passou em todos os portões.

## Decisões

- **Compara com a versão do `go.mod`**, e não com a da CLI, que pode ser outra. Sem os arquivos dela na
  máquina, avisa que não comparou.
- **Cópia intacta de outra versão reprova.** Cópia editada, ou sem cabeçalho, avisa, e reprova só quando a
  página usa `c.IslandAssets` e o arquivo não o conhece: ninguém sabe de quem é a mudança.
- **`trilha ui <arquivo>`** toca só naquele. Não há tabela de cópias antigas: envelheceria a cada versão.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | nada novo |
| VI — teste primeiro | um caso por origem do arquivo; reproduzido num projeto criado na 0.169.1 |

## Segurança e privacidade

- Nenhuma fronteira nova. A receita passa a citar `c.AllowBlobImages` para `.glb` com textura dentro, por
  página e não na política inteira. ASVS 5.0 V3.4 e V15.2; Top 10:2025 A02.

## Tarefas

- [x] T001 Comparação no `audit`, `trilha ui <arquivo>`, mensagens
- [x] T002 Referência e receita em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1762 | 0 | 2 |

Num projeto criado com a CLI 0.169.1: biblioteca nova com runtime antigo reprova; biblioteca e runtime
antigos com a CLI nova passam; com `vendor/`, igual.
