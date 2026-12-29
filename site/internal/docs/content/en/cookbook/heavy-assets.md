---
title: Files too big for the binary
description: Keep models, textures and sound out of the binary, serve them from a disk or a CDN, and still get versioned addresses.
---

`trilha build` embeds `public/`, and one file is the whole deploy. With hundreds of megabytes of
models and sound, that file takes minutes to build and to send, and one new texture means publishing
the server again.

## Choose where they live

| Where | When |
|---|---|
| In the binary | up to some 50 MB; nothing to do |
| On a disk beside the binary | one or a few servers of your own; heavy files change without a new build |
| On a CDN | many visitors, or far from the server |

## Take the folder out

```bash
touch public/models/.external
trilha build
```

The binary no longer has the folder. It has `assets.manifest.json`, with the version of each file, so
`c.Asset("/models/hero.glb")` and `island.asset` answer the same as before. Commit the manifest if the
machine that builds does not have the files. If you forget to say where they are, the app says so in
the log when it starts.

## On a disk

```go
// HeavyMount serves the folder from a disk of the server.
func HeavyMount(cfg *trilha.Config) {
	cfg.Mounts = map[string]fs.FS{"/models": os.DirFS("/srv/game/models")}
}
```

## On a CDN

```go
// HeavyCDN hands out the addresses of a CDN, in production only.
func HeavyCDN(cfg *trilha.Config) {
	cfg.AssetBases = map[string]string{"/models": "https://cdn.example.com/game"}
}
```

```bash
trilha assets push s3://my-bucket/game?region=sa-east-1
trilha assets push s3://my-bucket/game?region=sa-east-1 --check
```

Push before publishing the app: the new pages ask for the new files. The page's policy lets images,
media, fonts and fetches in from that origin. Scripts, styles and WebAssembly go on coming from the
app, whatever the prefix says.

Two things are set on the CDN and not here:

- **The query string is part of the cache key.** The version is in `?v=`; CloudFront ignores it unless
  told otherwise, and would go on delivering the old file.
- **CORS.** WebGL only reads a texture, and `fetch` a model, from another origin that allows the site:

```json
[{ "AllowedOrigins": ["https://game.example.com"], "AllowedMethods": ["GET", "HEAD"], "AllowedHeaders": ["*"] }]
```

On an [isolated page](/cookbook/full-screen-app), an `<img>` of the CDN also needs
`crossorigin="anonymous"`.

## In development

`trilha dev` serves the folder from `public/`, with no CDN and no manifest.
