---
title: Um pacote do npm dentro de uma ilha
description: Empacote o three.js, ou qualquer pacote do npm, numa ilha com esbuild ou Vite, commite a saída e continue fazendo o binário sem node.
---

Uma cena 3D, um editor, uma biblioteca de gráficos: o código que você quer é um pacote do npm, e o
navegador não lê o npm. O `examples/ilha-empacotada` é isso funcionando, com o three.js.

## Tente antes sem empacotador

O [`trilha vendor`](/pt/referencia/cli#trilha-vendor) baixa um pacote como um arquivo, e o
`Config.ImportMap` deixa a ilha escrever `import … from "three"`. Isso basta para o pacote que já é
um módulo só. Empacote quando a ilha usa uma parte pequena de um pacote grande, quando o pacote tem
muitos arquivos, ou quando a ilha é em TypeScript e o importa.

## O projeto em islands/

A pasta `islands/` vira um projeto node com um script `build`. É só esse script que a Trilha procura:

```bash
cd islands
npm init -y
npm install three
npm install --save-dev esbuild typescript @types/three
```

```js
// islands/build.mjs
import { context } from "esbuild";

const ctx = await context({
  entryPoints: ["src/cena.ts"],
  outdir: process.env.TRILHA_OUT,
  bundle: true,
  format: "esm",
  splitting: true, // um import() vira um pedaço à parte
  minify: true,
  target: "es2022",
  legalComments: "eof",
  logLevel: "info",
});
if (process.argv.includes("--watch")) {
  await ctx.watch();
} else {
  await ctx.rebuild();
  await ctx.dispose();
}
```

No `package.json`, `"build": "tsc --noEmit && node build.mjs"` e
`"watch": "node build.mjs --watch"`: o esbuild tira os tipos sem conferir.

Com o Vite, o script é `vite build` e o arquivo é este:

```js
// islands/vite.config.js
import { defineConfig } from "vite";

export default defineConfig({
  base: "./",
  publicDir: false,
  build: {
    outDir: process.env.TRILHA_OUT,
    emptyOutDir: false,
    rollupOptions: {
      input: "src/cena.ts",
      preserveEntrySignatures: "strict",
      output: { entryFileNames: "[name].js", chunkFileNames: "[name]-[hash].js" },
    },
  },
});
```

O `base: "./"` mantém relativos os imports entre os pedaços, que é o que o import map da página
versiona.

## Monte e construa

O endereço da ilha é o do que saiu, em `public/islands/`:

```go
	return h.Main(h.H1(h.Text("Um cubo do three.js")),
		c.Island("/islands/cena.js", CenaProps{Cor: "#4f46e5"},
```

```bash
trilha dev             # constrói e depois segue o script watch
trilha islands build   # o que você commita
```

Os pedaços não pedem nada de você: o import map da página chega neles pelo módulo de entrada e dá a
cada um a versão do conteúdo, inclusive ao que está atrás de um `import("./luz")`, baixado só quando
aquela linha roda.

Commite o `public/islands/` e o `islands/bundle.lock`, e deixe o `node_modules` de fora. O
`go build`, o `trilha check` e a imagem Docker não precisam de node. [O que cada comando faz com o
pacote](/pt/referencia/cli#com-um-empacotador) está na referência.

## Carregue modelos e texturas

O `c.IslandAssets("/modelos/*")` entre os filhos dá à ilha o endereço versionado de cada arquivo da
pasta:

```go
			c.IslandAssets("/modelos/*"),
```

```js
import { LoadingManager } from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";

const gerente = new LoadingManager();
gerente.setURLModifier(island.assetURL); // o .bin e as texturas que o .gltf cita
new GLTFLoader(gerente).load(island.asset("/modelos/piramide.gltf"), (gltf) => cena.add(gltf.scene));
```

O [`c.Preload`](/pt/referencia/ctx#o-que-desce-primeiro) começa a baixar o `.gltf` junto com a página;
leia lá o que o Safari faz com um arquivo grande.

Um `.glb` com as texturas dentro é diferente: o carregador lê cada uma de um endereço `blob:`, que a
política padrão recusa. Chame `c.AllowBlobImages()` na página, ou deixe as texturas em arquivos
próprios, como acima, o que também deixa o navegador guardá-las.

## O que vigiar

- **O código fora de `islands/`.** Com o projeto node em outro lugar, o script pode ser
  `npm --prefix ../client run build`. Cite o que ele lê, a partir de `islands/`, em
  `"trilha": { "sources": ["../client/src", "../client/package-lock.json"] }`, ou uma mudança lá não
  deixaria o pacote velho. Um script que sai de `islands/` sem isso é recusado.
- **O tamanho.** Só o three.js dá uns 125 KB comprimidos. Ponha `"trilha": { "maxGzipKB": 200 }` no
  `islands/package.json`, e o `trilha check` reprova a ilha que passar disso.
- **Pode não haver WebGL.** Pegue o erro do `new WebGLRenderer`, diga isso na página e esconda o
  canvas.
- **O fim.** Pare o laço de animação e chame `dispose()` quando o `island.signal` for abortado, ou a
  cena continua desenhando depois que o elemento sumiu.
- **Um worker** não tem import map. Dê a ele uma entrada própria, empacotada inteira, e passe o
  endereço nas props com `c.Asset`; veja [uma página de aplicativo em tela
  cheia](/pt/receitas/app-em-tela-cheia).
- **Os pacotes rodam código na máquina que os instala.** Commite o lockfile e instale com
  `npm ci --ignore-scripts` quando os pacotes permitirem.
