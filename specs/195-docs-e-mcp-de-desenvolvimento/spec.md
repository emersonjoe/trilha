# Spec 195 — Documentação da versão no binário e MCP de desenvolvimento (B4)

**Feature Branch**: `195-docs-e-mcp-de-desenvolvimento` | **Created**: 2026-12-18 | **Status**: Bloqueada — espera decisão do dono (Q1, Q2)

- **Issue**: #333 — a issue é a fonte do escopo; as perguntas abertas estão lá também.
- **Roadmap**: B4 (`specs/roadmap-mercado-2026-12.md`): "Documentação da versão embutida no
  binário e MCP de desenvolvimento (rotas, erros, logs), como Next 16.2 e Laravel Boost; reforça
  o Tokens 70".
- **Versão**: nenhuma enquanto Q1 e Q2 estiverem abertas. Nada foi implementado.

## Por quê

Um agente que trabalha num projeto Trilha precisa de três coisas que hoje vêm de lugares
diferentes: a documentação **da versão que está no `go.mod`** (o site mostra só a última), os
**erros** que o projeto está dando agora e os **logs** do `trilha dev`. O Next 16.2 e o Laravel
Boost entregam isso dentro do pacote; aqui o agente lê o site (versão errada, rede) ou cola o
terminal na conversa (tokens, e o que ele não viu se perde).

## O que já existe (conferido no código em 2026-12-18)

| Peça do B4 | Onde já está | O que falta |
|---|---|---|
| Rotas | `trilha mcp` → `routes`, `describe_project` (`cmd/trilha/mcp.go`) | nada |
| Erros do catálogo (código → causa, conserto) | `internal/checkerr`, dentro do binário; servido como `get_error` só no MCP **do site** (`site/internal/docsmcp`) | `get_error` no `trilha mcp` |
| Erros do projeto agora | `trilha check --json` → tool `check` | erros de **runtime** do `trilha dev` (pânico, 500, recarga que não compilou) |
| Logs | o `trilha dev` escreve o stdout/stderr do filho e os relatos de CSP em `Server.Out` (`internal/dev/server.go`, `report.go`); nada guarda | um canal do `trilha dev` para o `trilha mcp` |
| Documentação | o site embute `site/internal/docs/content/{en,pt}` (≈1,1 MB cada) e serve `search_docs`/`get_page` em `POST /mcp` do site | dentro do binário da CLI, na versão dela |

## Perguntas abertas (decisão do dono)

**Q1 — Documentação dentro do binário da CLI.** A referência `mcp` diz hoje, de propósito, que o
servidor de documentação do site "keeps the documentation out of the CLI binary"
(`site/internal/docs/content/en/reference/mcp.md`, seção *Documentation server*). B4 pede o
contrário. Além da decisão em si:

- o conteúdo está em `site/internal/...`, que `cmd/trilha` não pode importar (regra de
  `internal/` do Go): embutir exige mover o Markdown (ou uma cópia gerada e conferida por teste)
  para um pacote sob `internal/` da raiz;
- tamanho: ≈2,2 MB de Markdown nas duas línguas (menos comprimido; o binário de hoje deve ser
  medido antes de decidir);
- escopo: só a referência (`reference/`, `referencia/`) e o catálogo de erros, ou também Learn e
  Cookbook (estes já têm `get_recipe`/`get_context` no site)?

Opções: (a) embutir só referência + erros, en e pt, numa cópia gerada com teste que reprova a
divergência; (b) embutir tudo; (c) manter fora do binário e o `trilha mcp` só aponta para a URL
versionada do site (exige o site publicar por versão, o que ele não faz).

**Q2 — Logs e erros de runtime do `trilha dev` para o agente.** Precisa de um canal entre dois
processos e decide o que um modelo lê:

- canal: um anel em memória no `trilha dev` exposto em `/_trilha/logs` (só em dev, só
  `127.0.0.1`, como `/_trilha/events`) que o `trilha mcp` lê; ou um arquivo em `.trilha/dev.log`
  com tamanho fixo; ou o `trilha mcp` passar a ser o próprio `trilha dev` (um processo só);
- o que entra: só linhas do próprio framework (recarga, compilação, pânico com pilha, CSP) ou
  também o stdout do app do usuário, que pode trazer segredo ou dado pessoal que o app mesmo
  logou (princípio VII: log nunca registra corpo nem cookie — mas o log do usuário não é nosso);
- redação: aplicar a máscara de segredos do `trilha ctx` (`TestCtxNeverLeaksSecrets`) às linhas
  antes de entregar ao modelo, e com que garantia.

## Menor fatia útil, se Q1 e Q2 forem respondidas como recomendado

Recomendação: Q1 (a) e Q2 com anel em `/_trilha/logs` só com linhas do framework, redigidas.
Fatia, em três tools novas no `trilha mcp`, todas só-leitura:

1. `get_error` — o catálogo `internal/checkerr` (já no binário; não depende de Q1).
2. `get_docs` / `search_docs` — referência da versão do binário, `locale` `en|pt`.
3. `dev_log` — as últimas N linhas do `trilha dev` deste projeto, redigidas; responde "o dev
   server não está rodando" quando não está.

Testes previstos: unidade (busca, recorte, redação com segredos sintéticos, anel com limite),
integração (`trilha mcp` por stdio respondendo cada tool; `trilha dev` de um projeto gerado
expondo o anel), e2e da CLI. Não há convenção nova em `app/`, então não há rota nova em
`examples/blog`.

## Fora de escopo

Servir a documentação de versões que não são a do binário; MCP de desenvolvimento por HTTP
(continua stdio); escrever no projeto além do `generate --write` que já existe.

## Constitution Check (preliminar)

| Princípio | Ponto de atenção |
|---|---|
| II — só biblioteca padrão | `embed`; nada externo |
| V — um binário | binário maior (Q1) |
| VII — segurança | Q2 decide o que um modelo lê dos logs; redação obrigatória |
| Idioma | documentação embutida nas duas línguas |

## Por que parou aqui

A instrução da sessão foi escrever a spec com a pergunta aberta e parar antes de implementar
quando o escopo pedisse decisão do dono. Q1 inverte uma decisão documentada e Q2 decide o que
um modelo lê dos logs de um app de terceiros; as duas são do dono.
