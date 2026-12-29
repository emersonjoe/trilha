# Spec 205 — O mesmo Go no servidor e no navegador

- **Issue**: #342 — a fonte do escopo. A decisão "kit ou receita" foi delegada pelo dono em 2026-12-29.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.179.0

## Por quê

Regra que responde na hora no navegador e vale no servidor precisa existir duas vezes, e as duas cópias
se afastam.

## Jornada e risco

Interação rica: a tela mostra um estado e o servidor grava outro.

## Decisões

- **Entra no kit, com o Go padrão (`GOOS=js GOARCH=wasm`).** A ponte e o `wasm_exec.js` da versão certa
  são o que cada projeto erraria, e nada disso é dependência. `wasip1` não alcança o JavaScript;
  TinyGo é outra ferramenta e outra biblioteca padrão. Ficam de fora.
- **O orçamento é parte da entrega**: o mínimo é 580 KB comprimidos, e a receita abre com quando não usar.
- **A saída não é commitada**: muda com a versão do Go e tem 2 MB. O preço é o `go build` puro precisar
  do `trilha wasm build`.
- **O teste de paridade é a própria suíte do pacote, rodada duas vezes**, em vez de um teste gerado de uma
  tabela: o Go já sabe rodar `go test` em WebAssembly pelo node, e o autor escreve os casos em Go.
- **O endereço do `.wasm` leva a versão dentro do `sim.js`**, então vale em página e em worker.
- **`encoding/json` só entra quando um tipo pede**, porque dobra o tamanho.
- **Correção de premissa**: não basta ser o mesmo código para dar o mesmo resultado. O Go funde
  multiplicação e soma em arm64, e parte do `math` é assembly. A receita diz como evitar.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| I — convenção antes de configuração | a pasta `wasm/<nome>/` |
| II — só biblioteca padrão | `syscall/js` e o `wasm_exec.js` do próprio Go; o node é só do teste |
| VI — teste primeiro | cada tipo atravessa de verdade no node; cenário bit a bit no navegador |

## Segurança e privacidade

- **Fronteira**: o código do pacote passa a ser público, e a resposta que vale continua sendo a do
  servidor. A página pede WebAssembly com `c.AllowWasm()`, e só ela. ASVS 5.0 V2.3 e V3.4; Top 10:2025 A02
  e A06.
- O `.d.ts` não é servido em produção.

## Tarefas

- [x] T001 Leitura das assinaturas em `internal/islands`, ponte e módulo em `cmd/trilha/wasm.go`
- [x] T002 `trilha build`, `dev`, `check` e `wasm test`
- [x] T003 `examples/ilha-go`, `make test-wasm` na CI, cenário em `uitest/`
- [x] T004 Receita e referência em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** Rota e ilha chamam o mesmo pacote e chegam aos mesmos bits.
- **SC-002** O binário do `trilha build` contém o `.wasm`.
- **SC-003** Um valor diferente em um dos lados reprova o `trilha wasm test`.

## Evidências

Chromium, `examples/ilha-go`: 1954 KB, 579 KB comprimidos. Por chamada: 8 µs com um número, 13 µs com 16
bytes de estado, 25 µs com 1,6 KB, 200 µs com 160 KB, ida e volta.

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1753 | 0 | 2 |
| Exemplo | `make test-wasm` (nativo e WebAssembly) | 3 + 2 | 0 | 0 |
| Navegador | `uitest/` (motor: Chromium) | 52 cenários | 0 | 0 |
