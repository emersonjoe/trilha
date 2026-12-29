---
title: Go no navegador
description: Rode o mesmo pacote Go no servidor e numa ilha, compilado para WebAssembly, e prove que os dois calculam a mesma coisa.
---

Um jogo com servidor autoritativo responde ao clique na hora e deixa o servidor decidir. Isso pede as
mesmas regras em dois lugares, e duas implementações se afastam. Um preço que muda enquanto a pessoa
digita, ou uma validação longa, é o mesmo problema. O `examples/ilha-go` é isso funcionando.

## Vale a pena?

| | WebAssembly a partir de Go | A regra em JavaScript, e de novo em Go |
|---|---|---|
| Download | 580 KB comprimidos no mínimo; 1,2 MB quando um struct atravessa | quase nada |
| Cada chamada | uns 10 µs, e uma cópia dos dados | nada |
| Duas versões da regra | não | sim, mantidas iguais à mão |

Compensa numa simulação, num parser ou num cálculo com muitos casos. Para um campo de formulário ou um
formatador, pergunte ao servidor, ou escreva as dez linhas duas vezes. Se o navegador só mostra o que o
servidor decidiu, você não precisa de nenhum dos dois.

## O pacote

```bash
mkdir -p wasm/sim
```

```go
func Impulso(distancia float64) float64 {
	return 1 / (1 + float64(9*distancia*distancia))
}
```

É Go comum. A rota o importa:

```go
		if estado, err = sim.Passo(estado, len(estado)/4); err != nil {
```

O `trilha dev` e o `trilha build` o compilam para `public/wasm/sim.wasm`, com o `sim.js`, que o carrega,
e o `sim.d.ts`, que dá os tipos. [O que atravessa, e como](/pt/referencia/cli#trilha-wasm) está na
referência.

## A ilha

A página chama `c.AllowWasm()`, e o módulo importa o pacote:

```js
import carregar from "./wasm/sim.js";

export default async function (el, props, island) {
  const sim = await carregar();
  estado = sim.passo(estado, 1); // já na tela
  const r = await island.post(props.passo, { estado: antes, passos: 1 });
  estado = Float32Array.from(r.estado); // o que o servidor diz é o que vale
}
```

Num [worker](/pt/receitas/app-em-tela-cheia), dê `Wasm: true` no `Config.Workers` e passe
`c.Asset("/wasm/sim.js")` nas props para o worker fazer o `import()`: lá não existe import map.

Faça uma chamada por passo com o estado inteiro num `[]float32`, e não uma por corpo: atravessar custa
mais que a conta.

## Prove que os dois lados concordam

Escreva o valor esperado no teste, até o último bit, e rode dos dois lados:

```bash
trilha wasm test
```

Ele roda os testes de `wasm/` como sempre e de novo compilados para WebAssembly, no node. O do exemplo dá
mil passos e compara um hash de todos.

Inteiros sempre concordam. Números com vírgula concordam se você desviar de duas armadilhas:

- **O Go pode juntar `x*y + z` numa instrução só** em arm64, ppc64 e s390x, que arredonda uma vez e não
  duas. O WebAssembly não junta. Uma conversão explícita, `float64(x*y) + z`, proíbe.
- **`math.Exp`, `math.Log` e outras são escritas em assembly em alguns processadores**, e podem diferir no
  último bit. A `math.Sqrt` é exata em todos. Para as outras, calcule uma tabela uma vez no servidor e
  mande, ou arredonde o resultado.

Rode o `trilha wasm test` no processador que o servidor tem. Um teste que passa em amd64 não diz nada
sobre arm64.
