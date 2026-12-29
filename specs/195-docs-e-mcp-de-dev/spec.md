# Spec 195 — Documentação da versão no binário e MCP de desenvolvimento

- **Issue**: item B4 de `specs/roadmap-mercado-2026-12.md`. Sem issue própria aberta.
- **Branch**: `193-tarefa-instavel-wlbqvm` (o branch desta sessão)
- **Versão**: 0.170.0 (minor: comando novo, ferramentas MCP novas, pacote novo `site/manual`)
- **Forma completa**: mexe em três pacotes (`site/manual`, `internal/dev`, `cmd/trilha`); plano em
  `plan.md`, tarefas em `tasks.md`.

## Por quê

Um agente de código que escreve um app Trilha hoje lê a documentação do **site**, que descreve
a última release, não a que o projeto usa; e não vê o terminal do `trilha dev`, onde aparecem o
erro de build, o pânico, o aviso de CSP. O Next.js 16 (MCP de devtools) e o Laravel Boost
resolveram as duas coisas: documentação da versão instalada e um MCP do servidor de
desenvolvimento com rotas, erros e logs. Sem isso, o agente adivinha ou pede para a pessoa
copiar o terminal.

## Jornadas e risco

- **J1** — quem escreve o app (ou o agente dele) consulta a documentação da versão instalada,
  sem rede: `trilha docs mcp`, `search_docs`/`get_page` no `trilha mcp`. Pior impacto: página
  errada ou de outra versão; mitigado porque as páginas são as do próprio commit da CLI e o
  E2E compara a ferramenta e o comando byte a byte.
- **J2** — o agente pergunta ao `trilha dev` que rotas existem, quem atende um caminho, o que
  quebrou e o que foi impresso. Pior impacto: **vazar segredo ou expor o endpoint à rede**
  (o `trilha dev` pode escutar em `:3000` num contêiner). Mitigação na seção de segurança.

## O que muda

- `trilha docs [tópico|palavras] [--lang en|pt]`: índice; uma página em Markdown por slug ou
  caminho; busca quando nenhuma página tem o nome; slug ambíguo lista os caminhos e sai 1;
  nada encontrado sai 1. Mensagens en/pt.
- `trilha mcp` ganha `search_docs` e `get_page` (mesmos nomes do servidor do site).
- `trilha dev` serve MCP em `POST /_trilha/mcp` e imprime o endereço: `list_routes` (os dados do
  inspetor de rotas, com `path` opcional), `get_errors` (falha atual de build e os últimos 50
  erros: build, runtime — `panic:`/`level=ERROR` —, navegador — `⚠`), `get_logs` (últimas
  linhas, até 500), `search_docs`, `get_page`. As duas eras do MCP (spec 194).
- `site/manual` (pacote público novo, sob `site/` porque as páginas estão em
  `site/internal/docs`): `Pages`, `Find`, `Search`, `Tools`, `Locale`, `Page.Markdown`.
- Custo: binário da CLI de 17,3 MB para 19,5 MB (linux/amd64, medido nesta sessão).

## Fora de escopo

- Convenção nova em `app/`: não há; nada muda no scanner, no gerador ou no runtime do app,
  então não se aplica teste de scanner nem rota no `examples/blog`.
- Erros do navegador além dos que o `trilha dev` já recebe (`/_trilha/csp`, `/_trilha/report`).
- Ferramentas de escrita no MCP de dev (reiniciar, rodar teste): o `trilha mcp --write` já
  cobre escrita, com allowlist.
- Unificar a busca do `site/internal/docsmcp` com a do `site/manual` (a do site segue igual).

## Segurança e privacidade (SSDF / ASVS 5.0 N2)

Fronteiras de confiança:

1. **Agente local → `trilha dev` (`/_trilha/mcp`, HTTP)**. Só atende se: o par é loopback
   (`RemoteAddr`); o `Host` é `localhost` ou IP de loopback (contra DNS rebinding); o `Origin`,
   quando vem, é de loopback (contra POST de página de outro site, inclusive `null`). Fora
   disso, `403`. Vale também com `--addr :3000` e em contêiner: abrir o app para a rede não
   abre o endpoint. Consequência aceita: um agente fora do contêiner não alcança o endpoint.
2. **Saída do terminal → resposta MCP**. O `get_logs`/`get_errors` respondem o que já foi
   impresso, com valores de chaves com cara de segredo (`*secret*`, `*token*`, `*password*`,
   `api_key`, `private_key`, `credential`) e credenciais após `Bearer`/`Basic` trocados por
   `[redacted]`. É rede de proteção, não garantia: um app que imprime segredo com nome inocente
   continua imprimindo. O terminal não é alterado. Linha limitada a 2 KiB, anel de 500
   linhas, 50 erros, build até 16 KiB.
3. **Nada de ambiente nem de segredo**: as ferramentas não leem `os.Environ`, o
   `TRILHA_SECRET` efêmero do dev, nem arquivos além do que o scanner já lê (`app/`).
4. **Produção**: o endpoint mora no supervisor (`internal/dev`), como o inspetor; o binário do
   `trilha build` não o contém.
5. **`trilha docs` e as ferramentas de documentação**: só leitura do `embed`; o tópico é
   comparado com caminhos e slugs conhecidos, nunca vira caminho de arquivo.

Controles ASVS aplicáveis: V1/V2 (validação de entrada: esquemas das ferramentas, `limit`
limitado, tópico só comparado), V4 (controle de acesso: loopback, Host, Origin), V7/V16 (log:
redação antes de sair, limites de tamanho), V13 (configuração: nada em produção).
OWASP Top 10:2025: A01 (acesso), A02 (configuração: endpoint ausente em produção), A09/A10
(logs e falhas tratadas). Agentic Top 10: a ferramenta não age, só lê.

## Aceitação

- **SC-001** `trilha docs mcp` imprime a página; `get_page` no `trilha mcp` devolve os mesmos
  bytes (E2E).
- **SC-002** Um `trilha dev` de verdade responde `list_routes`, `get_errors` (vazio com o app
  rodando), `get_logs` e `get_page` por MCP 2026-07-28 (E2E, fora do Windows).
- **SC-003** Par não loopback, `Host` estranho, `Origin` de outro site e `Origin: null` → 403.
- **SC-004** Segredos de teste no log não aparecem em `get_logs`; aparecem no terminal.
- **SC-005** `make test` verde fora das falhas de ambiente conhecidas (ver Evidências).

## Evidências

Em `tasks.md`: `make test` com 1679 passaram, 7 falharam (ambiente, iguais no `origin/main`), 2 pularam.
