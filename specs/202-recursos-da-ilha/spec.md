# Spec 202 — O que a ilha carrega além do código

- **Issues**: #343, #344, #345 — a fonte do escopo. Uma spec só porque as três se encontram no mesmo
  endereço: o que o manifesto dá, o pré-carregamento pede e o servidor comprime tem de ser um só.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.176.0

## Por quê

O import map versiona módulos; modelo, textura e som iam sem versão, com tipo que dependia da máquina e
só depois de o módulo rodar.

## Jornada e risco

Interação rica: depois de um deploy, a ilha nova roda com o modelo velho; numa rede lenta, a primeira
tela espera em cascata.

## Decisões

- **O manifesto mora no elemento da ilha**, não no `<head>`: chega junto quando a ilha vem num
  fragmento, e duas ilhas na página não veem a lista uma da outra.
- **`asset` e `assetURL` são dois nomes** porque os tipos diferem: o primeiro só aceita os arquivos que
  existem, e o segundo recebe o que a biblioteca montou. A pasta versionada (`/modelos@hash/`) ficou de
  fora: o `assetURL` resolve o `.gltf` sem outra forma de URL.
- **O `modulepreload` fica só no HTML**, depois do import map. No cabeçalho `Link` ele começaria antes, e
  o navegador descarta o import map que chega depois do primeiro módulo.
- **`audio` não é aceito no `Preload`**, ao contrário do que a issue pede: nenhum navegador faz.
- **O 103 leva só `Link` e CSP.** O Go manda no 1xx o mapa de cabeçalhos inteiro, com cookies.
- **Brotli só ao lado do arquivo.** A biblioteca padrão não tem, e o `trilha build` não gera `.gz`: o
  `-overlay` do Go só soma arquivos ao `embed` nas versões novas, e gravar na `public/` do projeto
  sujaria o repositório. O `.gz` é conferido pelo CRC e pelo tamanho que ele mesmo guarda.
- **`.glb` e `.bin` só se comprimem como estático**: a compressão acontece uma vez por versão.
- **Sem aviso de pré-carregamento não usado**: o navegador já o escreve no console.

## Fora de escopo

O peso de `public/` no binário e o endereço de CDN: #346.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | nenhum codificador novo |
| III — determinismo | os arquivos tipados saem em ordem; pasta que não está na máquina vira o formato do caminho |
| VI — teste primeiro | HTTP/2 de verdade no 103; `.gltf` com `.bin` e textura no navegador |

## Segurança e privacidade

- **Fronteira**: a página passa a dizer nomes de arquivos de `public/`. Só os padrões pedidos entram,
  arquivos ocultos nunca, e a documentação diz que a lista é pública. ASVS 5.0 V13.4; Top 10:2025 A02.
- O valor do cabeçalho `Link` não aceita quebra de linha nem fecha o `<…>`.

## Tarefas

- [x] T001 `assetset.go`, `island.asset` e os tipos no `islands.d.ts`
- [x] T002 Tabela de tipos, compressão e o arquivo comprimido ao lado
- [x] T003 `preload.go`, `EarlyHints`, `IslandLazy`
- [x] T004 `.gltf` com `.bin` e textura no `examples/ilha-empacotada`; dois cenários de navegador
- [x] T005 Referências e receita em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** O endereço do manifesto responde com cache imutável e muda só quando o arquivo muda.
- **SC-002** `.glb`, `.gltf` e `.ktx2` têm o tipo certo sem `/etc/mime.types`; só os dois primeiros saem
  comprimidos; `Range` devolve 206 do original.
- **SC-003** O 103 chega antes do 200 em HTTP/2 e não existe em HTTP/1.1.
- **SC-004** No navegador, nada é baixado duas vezes.

## Evidências

No `examples/ilha-empacotada`, Chromium a 1,6 Mbit/s e 150 ms (mediana de 5): modelo na tela em 1710 ms
com o pré-carregamento e 2008 ms sem; o módulo é pedido aos 176 ms em vez de aos 420 ms.

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1738 | 0 | 2 |
| Navegador | `uitest/` (motor: Chromium) | 51 cenários | 0 | 0 |
