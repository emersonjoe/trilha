---
title: Uma página de aplicativo em tela cheia
description: Um canvas na janela inteira, com worker de módulo e WebAssembly, relaxando a política de segurança só naquela página.
---

Um jogo, um mapa, uma prancheta: uma página do site é um aplicativo, e o resto continua sendo um
site. O `examples/blog/app/tela` é isto inteiro rodando.

## A página pede o que usa

```go
func ArenaPage(c *trilha.Ctx) (h.Node, error) {
	c.CrossOriginIsolate() // only with SharedArrayBuffer
	c.AllowWasm()          // only with WebAssembly
	return c.Island("/game.js", ArenaProps{Worker: c.Asset("/sim.js"), Wasm: c.Asset("/sim.wasm")},
		h.Class("game"),
		h.Div(h.Class("game-fallback"),
			h.H1(h.Text("The arena")),
			h.P(h.Data("why", ""), h.Text("This page draws on a canvas and needs JavaScript."))),
		h.Canvas(h.Hidden()),
	), nil
}
```

Os endereços do worker e do `.wasm` vão nas props porque só o `c.Asset` sabe a versão deles. Um
caminho escrito dentro do `.js` fica uma hora em cache sem versão, e o import map não alcança um
worker: depois de um deploy, a página nova falaria com a simulação velha.

## O worker tem uma política própria

```go
// ArenaConfig goes in app/setup.go, as Config.
func ArenaConfig(cfg *trilha.Config) {
	cfg.Workers = map[string]trilha.WorkerPolicy{"/sim.js": {Isolated: true, Wasm: true}}
}
```

Sem o `Isolated`, uma página isolada falha com um evento `error` sem mensagem nenhuma: é a primeira
coisa a conferir quando um worker não inicia.

## Na janela inteira

O layout raiz envolve toda página, com moldura e tudo. Cubra-o:

```css
.game { position: fixed; inset: 0; z-index: 50; background: var(--background); }
.game canvas { display: block; width: 100%; height: 100%; }
```

Quando a moldura não deve nem estar no HTML, deixe no `app/layout.go` só o documento `<html>` e leve
o cabeçalho e o rodapé para o layout de um grupo — `app/site-/layout.go`, com as páginas emolduradas
embaixo de `app/site-/` —, e a página do jogo fica de fora.

## A reserva é uma tela, não um aviso

Os filhos da ilha são o que aparece antes de o módulo assumir, e o que fica quando ele não consegue.
Esconda-os só com o primeiro quadro pronto, e traga-os de volta com o motivo:

```js
const g = canvas.getContext("webgl2");
if (!g) return falhou("Seu navegador não tem aceleração gráfica.");
sim.onerror = () => falhou("A simulação não iniciou neste navegador.");
```

## O que o dev mostra

O `trilha dev` escreve no terminal o que o navegador recusou. Para esta página as linhas são:

| O terminal diz | O que fazer |
|---|---|
| `CSP refused script-src: wasm-eval` na página | `c.AllowWasm()` em `Page` |
| `CSP refused script-src: wasm-eval` no worker | `Wasm: true` em `Config.Workers` |
| `CSP refused worker-src: blob` | `c.AllowBlobWorkers()` |
| `CSP refused img-src: blob` ou `connect-src: blob` | `c.AllowBlobImages()` |
| `COEP refused https://…` | sirva o arquivo de `public/`, ou faça a outra origem mandar `Cross-Origin-Resource-Policy: cross-origin` |

## O isolamento tem preço

Numa página isolada, uma imagem, uma fonte ou um script de outra origem só carrega se aquela origem
concordou. Um script de métricas ou um avatar numa CDN para de funcionar ali. Isole a página que
precisa de `SharedArrayBuffer`, não o site.
