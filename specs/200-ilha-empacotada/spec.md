# Spec 200 — Ilha com pacote do npm: o empacotador do projeto, a saída commitada

- **Issue**: #338 — a fonte do escopo.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.174.0

## Por quê

O `tsc` leva um arquivo a um arquivo; three.js, um editor ou uma biblioteca de gráficos precisam de
empacotador, e cada projeto inventava onde pôr o node, o que commitar e como a CI percebe pacote velho.

## Jornada e risco

Interação rica: a cena fica morta, ou a página nova roda metade do código velho depois de um deploy.
Para quem opera, um binário com o pacote de ontem embutido sem ninguém notar.

## Decisões

- **Convenção no lugar de configuração**: `scripts.build` em `islands/package.json`. A Trilha roda o
  script, não o empacotador; por isso nenhum manifesto de esbuild ou Vite é lido.
- **`public/islands/` é da ferramenta, inteira.** A troca é por renomeação, depois que o script
  terminou bem; a primeira vez recusa uma pasta com arquivos que ela não gravou.
- **O `check` não roda JavaScript**: `islands/bundle.lock` guarda o hash das fontes e o sha256 de cada
  arquivo. Ele prova que o pacote é o daquelas fontes, não o que o empacotador fez; a documentação
  diz como a CI prova o resto.
- **O import map já cobria os pedaços**, inclusive `import()` com literal. Faltavam a forma
  minificada `import"./x.js"` e a crase que o Vite 8 usa no `import()`, achada ao rodar a receita.
- **`Config.ImportMap`** para o pacote fixado com `trilha vendor`, sem empacotador.

## Fora de escopo

`modulepreload` do módulo e dos pedaços: é a #345. Empacotador embutido no kit.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | o node é do projeto; o binário e o `go build` não precisam dele |
| III — determinismo | a saída é commitada e conferida por hash |
| VI — teste primeiro | regressão do import map e do processo `watch` que sobrava depois do `trilha dev` |

## Segurança e privacidade

- **Fronteira**: `trilha build`, `dev` e `islands build` passam a executar um script do projeto, com o
  ambiente de quem roda. O `check` não executa. Top 10:2025 A03 (cadeia de suprimento) e A08; ASVS 5.0
  V15.2: versões fixas e lockfile no exemplo.
- **Exceção**: a Trilha não instala pacotes nem confere o `node_modules`.
- O navegador não ganha nada: `script-src 'self'` basta, conferido no cenário.

## Tarefas

- [x] T001 `islandsbundle.go`, grupo de processos, mensagens nas duas línguas e testes
- [x] T002 `Config.ImportMap`, imports minificados e com crase
- [x] T003 `examples/ilha-empacotada`, `make test-bundle` na CI, cenário em `uitest/`
- [x] T004 Receita e referências em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** O binário roda fora da pasta do projeto e serve a ilha com three.js, sem node.
- **SC-002** Todo pedaço sai com `?v=`; o que está atrás de `import()` só é baixado quando pedem.
- **SC-003** Fonte mudada, arquivo editado, arquivo estranho e orçamento estourado reprovam o `check`.
- **SC-004** Sair do `trilha dev` não deixa o `watch` rodando.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1722 | 0 | 2 |
| Exemplo | `make test-bundle` | 1 | 0 | 0 |
| Navegador | `uitest/` (motor: Chromium) | 50 cenários | 0 | 0 |

A receita do Vite foi construída com as versões 7.3 e 8.4 e, com a 8.4, aberta no Chromium. Ficou para
a CI: Firefox e WebKit, `make test-sql` e `make security`.
