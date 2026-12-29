# Spec 197 — O formulário da página no teste, `hidden` e a cor da barra

- **Issues**: #335, #336, #337 — a fonte do escopo.
- **Branch**: `claude/beautiful-franklin-m3hooz`
- **Versão**: 0.171.0 (a 0.170.0 está reservada para a #333, PR 334)

## Por quê

Três defeitos que o Prosa achou em uso e contornou no próprio projeto: um formulário sem `_csrf`
passa no `TestClient` e responde 403 no navegador; `hidden` não esconde elemento com classe do kit;
a barra de cima sai rosada sobre fundo de croma baixo.

## Jornada e risco

Preencher e salvar um formulário (o botão chegou ao ar respondendo 403 a todo clique) e interação
rica (o conteúdo de reserva aparece junto com a ilha).

## O que muda

- `(*TestClient).SubmitForm(res, sel, values, opts...)` e `WithFormCSRF()`.
- `ui.css`: toda mistura com `transparent` em `srgb`; uma regra `[hidden]` para todas as classes.

### Revisão crítica das propostas das issues

- **#335**: a issue propunha `oklch(from var(--background) l c h / .85)`. Cor relativa exige
  Chrome 119, Safari 16.4 e Firefox 128, e só trocaria a barra. Misturar em `srgb` dá a mesma cor com
  outro alfa, sem matiz para perder, nos navegadores que já liam `color-mix`. O defeito estava em
  23 regras (hovers, bordas, tabelas), não em uma: todas mudaram.
- **#336**: a regra proposta escondia também `hidden="until-found"`, que o navegador mostra ao achar
  o texto na página; ele fica de fora.
- **#337**: das duas alternativas entram as duas, porque a opção sozinha obrigaria cada teste a extrair o
  token do HTML — o contorno que o Prosa já tinha. O `PageSnapshot.HasCSRFToken` já apontava o
  formulário sem campo desde a spec 164; ele confere a marcação, o `SubmitForm` prova o envio.

## Fora de escopo

Validação do navegador (`required`, `pattern`), arquivos no `SubmitForm` (use `WithBody`) e campos que um script cria: é o módulo `uitest`.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — só biblioteca padrão | lê o formulário com o `parseElements` do `snapshot.go` |
| IV — superfície vigiada | `api/current.txt` ganha dois símbolos |
| VI — teste primeiro | os dois cenários de navegador reprovaram com o CSS antigo |
| VII — segurança por padrão | nada muda em produção; o teste passa a ver a recusa do CSRF |

## Segurança e privacidade

- Fronteira afetada: nenhuma em produção. ASVS 5.0 V3.5 (CSRF) ganha prova pelo caminho do navegador.

## Tarefas

- [x] T001 `submitform_test.go`, `ui/spec197_test.go`, dois cenários em `uitest/`
- [x] T002 `submitform.go`, `ui.css`, cópias do kit nos exemplos e no site
- [x] T003 Uso em `examples/blog`; documentação en e pt
- [x] T004 `CHANGELOG.md`, `version`, `ROADMAP.md`, suíte

## Aceitação

- **SC-001** Um formulário sem `_csrf` responde 200 no `PostForm` e 403 no `SubmitForm`.
- **SC-002** `ui-stack` e `ui-btn` com `hidden` têm `display: none` no navegador.
- **SC-003** Sobre `#faf5ef` a barra tem vermelho > verde > azul (antes: `252,245,246`; agora: `251,246,241`).

## Evidências

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI + site | `go test -json ./...` (com subtestes) | 1686 | 0 | 2 |
| Navegador | `uitest/` (motor: Chromium) | 46 cenários | 0 | 0 |

Ficou para a CI: Firefox e WebKit (não instalados neste ambiente), `make test-sql` e
`make security`.
