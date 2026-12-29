---
title: Arquivos grandes demais para o binário
description: Deixe modelos, texturas e som fora do binário, sirva de um disco ou de uma CDN, e continue com endereços versionados.
---

O `trilha build` embute `public/`, e um arquivo é o deploy inteiro. Com centenas de megabytes de modelos
e som, esse arquivo leva minutos para construir e enviar, e uma textura nova obriga a publicar o servidor
de novo.

## Escolha onde eles moram

| Onde | Quando |
|---|---|
| No binário | até uns 50 MB; não há o que fazer |
| Num disco ao lado do binário | um ou poucos servidores seus; o arquivo pesado muda sem novo build |
| Numa CDN | muitos visitantes, ou longe do servidor |

## Tire a pasta

```bash
touch public/models/.external
trilha build
```

O binário não tem mais a pasta. Tem o `assets.manifest.json`, com a versão de cada arquivo, então o
`c.Asset("/models/hero.glb")` e o `island.asset` respondem como antes. Commite o manifesto se a máquina
que constrói não tem os arquivos. Se você esquecer de dizer onde eles estão, a app avisa no log ao
iniciar.

## Num disco

```go
// HeavyMount serves the folder from a disk of the server.
func HeavyMount(cfg *trilha.Config) {
	cfg.Mounts = map[string]fs.FS{"/models": os.DirFS("/srv/game/models")}
}
```

## Numa CDN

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

Mande os arquivos antes de publicar a app: as páginas novas pedem os arquivos novos. A política da página
deixa entrar imagem, mídia, fonte e fetch dessa origem. Script, estilo e WebAssembly continuam vindo da
app, diga o prefixo o que disser.

Duas coisas se configuram na CDN, e não aqui:

- **A query string faz parte da chave do cache.** A versão está no `?v=`; o CloudFront a ignora se não
  for avisado, e continuaria entregando o arquivo velho.
- **CORS.** O WebGL só lê uma textura, e o `fetch` um modelo, de outra origem que permita o site:

```json
[{ "AllowedOrigins": ["https://game.example.com"], "AllowedMethods": ["GET", "HEAD"], "AllowedHeaders": ["*"] }]
```

Numa [página isolada](/pt/receitas/app-em-tela-cheia), um `<img>` da CDN precisa também de
`crossorigin="anonymous"`.

## Em desenvolvimento

O `trilha dev` serve a pasta de `public/`, sem CDN e sem manifesto.
