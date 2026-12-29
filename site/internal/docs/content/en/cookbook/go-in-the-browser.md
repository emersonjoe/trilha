---
title: Go in the browser
description: Run the same Go package on the server and in an island, compiled to WebAssembly, and prove that both compute the same.
---

A game with an authoritative server answers the click at once and lets the server decide. That takes the
same rules in two places, and two implementations drift apart. A price that changes as the person types,
or a long validation, is the same problem. `examples/ilha-go` is the whole thing running.

## Is it worth it?

| | WebAssembly from Go | The rule in JavaScript, and again in Go |
|---|---|---|
| Download | 580 KB compressed at least; 1.2 MB when a struct crosses | almost nothing |
| Each call | about 10 µs, and a copy of the data | nothing |
| Two versions of the rule | no | yes, kept equal by hand |

It pays for a simulation, a parser or a calculation with many cases. For a form field or a formatter,
ask the server, or write the ten lines twice. If the browser only shows what the server decided, you
need neither.

## The package

```bash
mkdir -p wasm/sim
```

```go
func Impulso(distancia float64) float64 {
	return 1 / (1 + float64(9*distancia*distancia))
}
```

It is ordinary Go. The route imports it:

```go
		if estado, err = sim.Passo(estado, len(estado)/4); err != nil {
```

`trilha dev` and `trilha build` compile it to `public/wasm/sim.wasm`, with `sim.js`, which loads it,
and `sim.d.ts`, which types it. [What crosses, and how](/reference/cli#trilha-wasm) is in the reference.

## The island

The page calls `c.AllowWasm()`, and the module imports the package:

```js
import load from "./wasm/sim.js";

export default async function (el, props, island) {
  const sim = await load();
  state = sim.passo(state, 1); // on the screen now
  const { estado } = await island.post(props.passo, { estado: before, passos: 1 });
  state = Float32Array.from(estado); // what the server says counts
}
```

In a [worker](/cookbook/full-screen-app), give `Wasm: true` in `Config.Workers`, and pass
`c.Asset("/wasm/sim.js")` in the props for the worker to `import()`: there is no import map there.

Make one call per step with the whole state in a `[]float32`, and not one call per body: the crossing
costs more than the sum.

## Prove that both sides agree

Write the expected value in the test, to the bit, and run it on both sides:

```bash
trilha wasm test
```

It runs the tests of `wasm/` as usual and again compiled to WebAssembly, under node. The one of the
example takes a thousand steps and compares a hash of all of them.

Integers always agree. Floats agree if you keep out of two traps:

- **Go may join `x*y + z` in one instruction** on arm64, ppc64 and s390x, which rounds once and not
  twice. WebAssembly does not. An explicit conversion, `float64(x*y) + z`, forbids it.
- **`math.Exp`, `math.Log` and others are written in assembly on some processors**, and may differ in the
  last bit. `math.Sqrt` is exact everywhere. For the others, compute a table once on the server and send
  it, or round the result.

Run `trilha wasm test` on the processor the server has. A test that passes on amd64 says nothing about
arm64.
