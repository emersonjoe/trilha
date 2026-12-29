# Spec 207 — As fontes da ilha fora de `islands/`

- **Issue**: #338 — retorno do primeiro app a usar o empacotador, antes do lançamento.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.181.0

## Por quê

Com o projeto node fora de `islands/`, uma mudança no código não deixa o pacote velho: o `trilha check`
aprova, e o `trilha build`, que pula o empacotador quando o lock confere, publica o anterior calado. E sem
dependência nenhuma o build pede um `node_modules` que o `npm install` não cria.

## Jornada e risco

Publicação: o binário sai com o cliente de ontem e o servidor de hoje.

## Decisões

- **`trilha.sources`** no `islands/package.json`: arquivos e pastas, a partir de `islands/`, entram no hash.
- **Um script com `..` e sem `sources` é um erro**, no build e no check. Avisar não bastaria: o caso é o do
  silêncio. `"sources": []` é a saída de quem sabe que não importa.
- **Uma fonte que contém `public/islands/` é recusada**, porque o pacote estaria sempre velho.
- **`node_modules` só é exigido quando há dependência declarada.**

## Constitution Check

| Princípio | Como respeita |
|---|---|
| I — convenção antes de configuração | tudo em `islands/` continua sem configurar nada |
| VI — teste primeiro | os dois casos relatados viraram teste, reprovado sem a mudança |

## Segurança e privacidade

- Nenhuma fronteira nova: os caminhos vêm do repositório, são só lidos, e o lock guarda um hash. ASVS 5.0
  V15.2; Top 10:2025 A03.

## Tarefas

- [x] T001 `sources`, recusa do script que sai sem declarar, `node_modules`
- [x] T002 Receita e referência em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1758 | 0 | 2 |
| Exemplo | `make test-bundle` | 1 | 0 | 0 |
| Navegador | `uitest/` (motor: Chromium) | 52 cenários | 0 | 0 |

**Pré-carga no WebKit.** O cenário da ilha empacotada reprovou no WebKit com dois pedidos do `.gltf` no
servidor. Medido à parte no WebKitGTK 2.52: `as=fetch` não casa com `fetch` nem com `XMLHttpRequest`, com
ou sem `crossorigin`, por elemento ou por cabeçalho; com cache em disco, há um pedido só se a pré-carga já
terminou. O `modulepreload` casa. Ficou como limite documentado, e o cenário o aceita só nesse arquivo e
nesse motor.
