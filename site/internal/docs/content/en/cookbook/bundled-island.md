---
title: An npm package inside an island
description: Bundle three.js, or any npm package, into an island with esbuild or Vite, commit the output and keep building the binary without node.
---

A 3D scene, an editor, a chart library: the code you want is an npm package, and the browser does
not read npm. `examples/ilha-empacotada` is the whole thing running, with three.js.

## Try without a bundler first

[`trilha vendor`](/reference/cli#trilha-vendor) brings a package down as one file, and
`Config.ImportMap` lets the island write `import … from "three"`. That is enough for a package that
is already one module. Bundle when the island uses a small part of a large package, when the package
has many files, or when the island is in TypeScript and imports it.

## The project in islands/

`islands/` becomes a node project with a `build` script. That script is all Trilha looks for:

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
  entryPoints: ["src/scene.ts"],
  outdir: process.env.TRILHA_OUT,
  bundle: true,
  format: "esm",
  splitting: true, // an import() becomes a chunk of its own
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

In `package.json`, `"build": "tsc --noEmit && node build.mjs"` and
`"watch": "node build.mjs --watch"`: esbuild removes the types without checking them.

With Vite, the script is `vite build` and the file is this one:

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
      input: "src/scene.ts",
      preserveEntrySignatures: "strict",
      output: { entryFileNames: "[name].js", chunkFileNames: "[name]-[hash].js" },
    },
  },
});
```

`base: "./"` keeps the imports between chunks relative, which is what the page's import map
versions.

## Mount it and build

The island is addressed by what came out, in `public/islands/`:

```go
	return h.Main(h.H1(h.Text("Um cubo do three.js")),
		c.Island("/islands/cena.js", CenaProps{Cor: "#4f46e5"},
```

```bash
trilha dev             # builds, then follows the watch script
trilha islands build   # what you commit
```

The chunks need nothing from you: the page's import map reaches them through the entry module and
gives each one the version of its content, including the one behind an `import("./light")`, which is
downloaded only when that line runs.

Commit `public/islands/` and `islands/bundle.lock`, and leave `node_modules` out. `go build`,
`trilha check` and the Docker image then need no node. [What each command does with the
bundle](/reference/cli#with-a-bundler) is in the reference.

## Load models and textures

`c.IslandAssets("/modelos/*")` among the children gives the island the versioned address of every
file in the folder:

```go
			c.IslandAssets("/modelos/*"),
```

```js
import { LoadingManager } from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";

const manager = new LoadingManager();
manager.setURLModifier(island.assetURL); // the .bin and the textures the .gltf points at
new GLTFLoader(manager).load(island.asset("/modelos/piramide.gltf"), (gltf) => scene.add(gltf.scene));
```

[`c.Preload`](/reference/ctx#what-comes-down-first) starts the download of the `.gltf` with the page; read there what
Safari does with a large file.

A `.glb` with its textures inside is different: the loader reads each one from a `blob:` address, which
the default policy refuses. Call `c.AllowBlobImages()` in the page, or keep the textures in files of their
own, as above, which also lets the browser cache them.

## What to watch

- **Code outside `islands/`.** With the node project somewhere else, the script may be
  `npm --prefix ../client run build`. Name what it reads, from `islands/`, in
  `"trilha": { "sources": ["../client/src", "../client/package-lock.json"] }`, or a change there would
  not make the bundle old. A script that leaves `islands/` without it is refused.
- **The size.** three.js alone is about 125 KB compressed. Put `"trilha": { "maxGzipKB": 200 }` in
  `islands/package.json`, and `trilha check` fails when an island passes it.
- **WebGL may be missing.** Catch the error of `new WebGLRenderer`, say it in the page and hide the
  canvas.
- **The end.** Stop the animation loop and call `dispose()` when `island.signal` aborts, or the scene
  keeps drawing after the element is gone.
- **A worker** has no import map. Give it an entry point of its own, bundled whole, and pass its
  address in the props with `c.Asset`; see [a full-screen application
  page](/cookbook/full-screen-app).
- **The packages run code on the machine that installs them.** Commit the lockfile and install with
  `npm ci --ignore-scripts` when the packages allow it.
