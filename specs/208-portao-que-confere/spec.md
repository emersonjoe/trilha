# Spec 208 — O portão que aprova tem de ter conferido

- **Origem**: retorno do primeiro app na 0.181.0, sem issue.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.181.1

## Por quê

O `trilha check` aprovava sem conferir em dois portões. O `gen` olhava o `trilha_gen.go` e não o
`public/islands.d.ts`. O `vuln`, pedido com `TRILHA_CHECK_VULN=1`, lia só o texto do `govulncheck`: sem a
ferramenta, sem rede ou com ela quebrada, a resposta era verde.

## Jornada e risco

Publicação: a CI diz que o projeto foi varrido, e não foi.

## Decisões

- **O código de saída decide**: 0 é limpo, 3 é achado, e o resto é uma varredura que não aconteceu. Medido
  com o `govulncheck` 1.1.4 e 1.11.0: 1 sem rede, 2 quando quebra.
- **Pedido explícito e ferramenta ausente é falha.** Sem o pedido, o portão continua pulado, e qualquer
  valor além de vazio, `0` e `false` conta como pedido.
- **Sai o `-show verbose`**: ele lista também o que o código não alcança, e o portão reprovava por isso.
- **O `trilha audit` tinha o erro oposto**: sem rede, dizia ter achado vulnerabilidades.
- **Quem grava as rotas grava os tipos das ilhas**: `build`, `dev`, `export`, `add` e `generate`.
- **O `trilha new` fixa o `govulncheck` 1.11.0**: o 1.1.4 quebra com o Go 1.27, que a CI gerada instala.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| VI — teste primeiro | os dois testes reprovam sem a mudança |

## Segurança e privacidade

- Fecha um controle que falhava aberto. ASVS 5.0 V15.2; Top 10:2025 A03 e A10; SSDF PW.4 e RV.1.
- Um projeto com `TRILHA_CHECK_VULN=1` e sem a ferramenta passa a reprovar: é o efeito desejado.

## Tarefas

- [x] T001 Portões `gen` e `vuln`, `audit`, `trilha new`, catálogo de erros
- [x] T002 Referência em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1760 | 0 | 2 |

O portão `vuln` foi rodado também com o `govulncheck` real em um projeto novo: ausente, sem rede (1.11.0) e
quebrado (1.1.4 no Go 1.27) reprovam. O caso limpo e o do achado, com a ferramenta real, só fora do portão,
com uma base local: daqui não se alcança `vuln.go.dev`.
