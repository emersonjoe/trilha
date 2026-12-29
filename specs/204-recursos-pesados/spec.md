# Spec 204 — Recursos pesados fora do binário

- **Issue**: #346 — a fonte do escopo.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.178.0

## Por quê

Embutir `public/` é a virtude do kit para um site. Com 200 a 500 MB de modelos e som, o binário demora a
construir e a subir, e cada textura nova obriga a publicar o servidor.

## Jornada e risco

Interação rica: a cena abre sem o modelo, ou com o modelo da versão anterior. Para quem opera, publicar a
app antes dos arquivos.

## Decisões

- **O arquivo `.external` na pasta**, em vez de `--no-embed` ou `trilha.json`: a marca é commitada, vale
  para `build`, `assets push` e `audit`, e ninguém precisa repetir a lista na CI.
- **`-overlay` do Go tira os arquivos do `embed`** sem mover nada. Ele só remove no Go 1.22, então o
  manifesto é um arquivo de verdade em `public/`, que a produção não serve.
- **`AssetBases` é um mapa por prefixo**; `"/"` faz o papel do `AssetBase` global da issue.
- **O nome no destino é o caminho, e não o hash**: um `.gltf` aponta para o `.bin` por caminho relativo. O
  preço é a CDN ter de pôr a query na chave do cache, e a receita diz isso.
- **Código não sai da app.** Script de outra origem pediria outra política, e um worker nem carrega.
- **O que saiu do projeto não é apagado do destino.**
- **O orçamento é aviso do `audit`**, não portão: reprovar quem já passa de 50 MB quebraria a CI alheia.
- O `crossorigin` nos `<img>` fica com quem escreve o `<img>`; o `c.Preload` já o põe onde precisa.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| I — convenção antes de configuração | um arquivo vazio na pasta |
| II — só biblioteca padrão | S3 pelo pacote `blob`, que já assina com SigV4 |
| III — determinismo | os mesmos arquivos escrevem os mesmos bytes no manifesto |
| VI — teste primeiro | binário lido de verdade no e2e; bucket de teste com caminho escapado |

## Segurança e privacidade

- **Fronteira**: a página passa a ler dados de outra origem. ASVS 5.0 V3.4 e V3.5; Top 10:2025 A02 e A08.
  A origem entra em quatro diretivas e em nenhuma de código.
- Credenciais só do ambiente, nunca escritas. Endereço com usuário, query ou outro esquema é recusado ao
  iniciar.

## Tarefas

- [x] T001 `external.go`, `internal/assets`, CSP derivada
- [x] T002 `trilha assets push` e `--check`; `overlay.go`; aviso no `audit`
- [x] T003 Referência, receita e `SECURITY-MODEL` em en e pt; `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** Com `AssetBases`, o `c.Asset` devolve a origem externa e a CSP a inclui só para dados.
- **SC-002** O binário não contém os arquivos da pasta marcada e contém o manifesto.
- **SC-003** O `push` manda só o que mudou; o `--check` reprova arquivo ausente ou de outra versão.

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1751 | 0 | 2 |
