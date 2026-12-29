---
title: App e Config
description: O que o arquivo gerado monta e o que você pode ajustar em setup.go.
---

## Config

```go
type Config struct {
	Addr         string       // ":3000"; PORT/ADDR no ambiente
	Env          Env          // Dev | Prod; TRILHA_ENV
	MaxBodyBytes int64        // 1 MiB
	MaxFormMemory int64       // 32 MiB mantidos em memória pelo multipart
	Logger       *slog.Logger // slog.Default()
	Public       fs.FS        // arquivos estáticos; nil desliga
	Mounts       map[string]fs.FS // árvores estáticas por prefixo de URL, antes de Public
	Upstreams    map[string]Upstream // prefixo de URL → uma API que já existe
	CSRFForAPI   bool         // exigir CSRF também em route.go
	CSRF         CSRF         // nomes do cookie, do campo e do cabeçalho do token
	BasePath     string       // prefixo de URL; TRILHA_BASE_PATH
	Security     Security     // cabeçalhos (veja Segurança)
	TrustedProxies []string   // CIDRs; TRILHA_TRUSTED_PROXIES
	RateLimit    RateLimit    // limite global por cliente
	Secret, PreviousSecret []byte // TRILHA_SECRET, TRILHA_SECRET_PREVIOUS (ou os _FILE)
	Timeouts     Timeouts     // limites do http.Server (trilha.NoTimeout desliga um)
	StaticCacheControl string // Cache-Control dos estáticos em prod ("public, max-age=3600")
	ImportMap    map[string]string // imports nus das ilhas: {"three": "/vendor/three.js"}
	Compression  Compression  // gzip das respostas de texto (valor zero = ligado)
	AssetBases   map[string]string // outra origem por prefixo, em produção: {"/models": "https://cdn.example.com/game"}
	StaticTypes  map[string]string // tipos por extensão: {".vrm": "model/gltf-binary"}
	StaticHeaders func(name string, hdr http.Header) // cabeçalhos por arquivo estático
	LogRequest   func(c *Ctx, status int, dur time.Duration) bool // nil loga todas
	OnSecurityEvent func(SecurityEvent)
	OnRequest    RequestHook  // envolve toda requisição que chegou a uma rota (tracing)
	DevReload    string       // trilha.Off desliga o script de recarga em dev; TRILHA_DEV_RELOAD=off
	Observability Observability // sondas de saúde e o endereço de métricas
	CORS         CORS         // origens que podem chamar o app (zero = desligado)
	Locale       string       // o idioma único do processo: "en" (valor zero) ou "pt-BR"
	Locales      []string     // os idiomas do app, o primeiro sendo o padrão
	LocaleOf     func(c *Ctx) string // a preferência que o app guardou (auth: a sessão)
	Catalog      *Catalog     // as mensagens do próprio app, lidas pelo c.T
	Idempotency  IdempotencyStore // chaves das submissões já feitas (nil = no processo)
}
```

`trilha.ConfigFromEnv()` lê as variáveis; `trilha.PublicFS(embutido, "public")` escolhe
entre a cópia embutida (prod) e a pasta no disco (dev).

### Onde configurar

O arquivo gerado faz `cfg := trilha.ConfigFromEnv()`, chama `app.Config(&cfg)` se
`app/setup.go` exportar `func Config(cfg *trilha.Config)`, e então `trilha.New(cfg)` e
`app.Setup(a)`. `Config` também pode ser escrita como `func Config(cfg *trilha.Config) error`,
e aí o arquivo gerado interrompe a subida com a sua mensagem — ler a configuração do próprio
app é a operação que mais falha ao subir, e ela precisa poder falhar onde acontece. Você pode mexer em qualquer campo em qualquer um dos dois; a diferença é
só *quando* o valor é lido:

| Campos | Lidos em | `Config` | `Setup` (via `a.Config()`) |
|---|---|---|---|
| `Security`, `Public`, `MaxBodyBytes`, `MaxFormMemory`, `CSRFForAPI`, `BasePath`, `OnSecurityEvent`, `StaticCacheControl`, `StaticTypes`, `StaticHeaders`, `ImportMap`, `Compression`, `OnRequest` | a cada requisição | ✓ | ✓ |
| `Logger`, `Secret`/`PreviousSecret`, `RateLimit`, `TrustedProxies`, `CORS`, `Upstreams` | derivados em `New` e **reaplicados** ao começar a servir (`ListenAndServe`, `Handler`, `Export`) | ✓ | ✓ |
| `Addr`, `Timeouts` | `ListenAndServe` | ✓ | ✓ |
| `Env` | `New` (chave efêmera em dev) e por requisição | ✓ | parcial |

Use `Config` quando quiser montar a configuração a partir do seu próprio pacote (arquivo,
Vault, flags) em vez do ambiente.


### Vários idiomas

O `Locale` é um idioma para o processo inteiro. O `Locales` é uma lista, e com uma lista o
idioma passa a ser uma propriedade do pedido:

```go
func Setup(a *trilha.App) error {
	cfg := a.Config()
	cfg.Locales = []string{"pt-BR", "ht", "fr"} // o primeiro é o padrão
	cfg.LocaleOf = sessao.Flow.LocaleOf         // o que a pessoa escolheu, vindo da sessão
	return nil
}
```

O `c.Locale()` então negocia uma vez por requisição, e vale a primeira resposta oferecida:

| Ordem | Fonte | De onde vem |
|---|---|---|
| 1 | `cfg.LocaleOf(c)` | a preferência que o app guardou — `auth.User.Locale`, pelo `Auth.LocaleOf` |
| 2 | `?lang=ht` | um link da página; a escolha é gravada no cookie `trilha_lang` |
| 3 | `trilha_lang` | o cookie que o `?lang` deixou, para o clique seguinte continuar no idioma |
| 4 | `Accept-Language` | por q e por idioma base: `pt` casa com `pt-BR`, `fr-CA` casa com `fr` |
| 5 | `cfg.Locales[0]` | o padrão |

Idioma que não está na lista não é resposta; a comparação ignora maiúsculas e cai no idioma
base, e o que volta é sempre a grafia que você configurou. O `c.SetLocale` força o idioma no
resto da requisição. Tudo que lê o idioma — `ui.Date`, `ui.Relative`, `ui.Number`, os rótulos
do kit, o `c.CSV`, o `c.T` — segue o pedido, e o layout escreve `h.Lang(c.Locale())`.

### O catálogo de mensagens

O `Catalog` é onde moram as frases do próprio app: um arquivo JSON plano por idioma,
embutido para que o build continue sendo um executável só. O `embed` só enxerga para baixo,
então a pasta fica ao lado do pacote que a embute — `app/i18n/`, no `app/setup.go` abaixo.

```go
//go:embed i18n
var mensagens embed.FS

func Setup(a *trilha.App) error {
	cat, err := trilha.LoadCatalog(mensagens, "i18n") // i18n/pt-BR.json, i18n/ht.json…
	if err != nil {
		return err
	}
	cat.Fallback = map[string]string{"ht": "fr"} // o crioulo lê o francês antes do padrão
	a.Config().Catalog = cat
	return nil
}
```

```json
{
  "protocolo.recebido": "Protocolo %s recebido",
  "protocolo.pendentes": {"one": "%d protocolo pendente", "other": "%d protocolos pendentes"}
}
```

| Símbolo | O que é |
|---|---|
| `LoadCatalog(fsys fs.FS, dir string) (*Catalog, error)` | lê cada `<locale>.json` da pasta; arquivo que não é objeto JSON para a carga dizendo qual é |
| `Catalog.Fallback map[string]string` | a cadeia: `ht` → `fr` → o padrão → a própria chave |
| `cat.Locales() []string` | os idiomas que o catálogo carrega, em ordem |
| `cat.Missing(locale string, keys []string) []string` | daquelas chaves, as que este idioma não define — o que o `trilha i18n missing` imprime |

O `c.T("protocolo.recebido", numero)` diz a frase no idioma do pedido; `%s`/`%d` passam pelo
`fmt.Sprintf`, e um primeiro argumento numérico escolhe `one` no 1 e `other` no resto. Chave
que nenhum idioma define volta como a própria chave e é logada uma vez — o `trilha check`
reprova antes de alguém ver isso numa tela.

### Nomes do CSRF

O token anda com três nomes, e cada um deles é um padrão, não uma regra:

| Campo | Padrão |
|---|---|
| `CSRF.Cookie` | `trilha_csrf`; `__Host-trilha_csrf` em HTTPS |
| `CSRF.Field` | `_csrf` |
| `CSRF.Header` | `X-CSRF-Token` |

Os três padrões são as constantes `trilha.CSRFCookie`, `trilha.CSRFField` e
`trilha.CSRFHeader`, então um teste ou um `fetch` que precisa mandar o token lê o nome do
framework em vez de redigitar a string.

Em HTTPS (TLS no próprio app, ou `X-Forwarded-Proto: https` de um proxy confiável), o cookie
padrão é `trilha.CSRFHostCookie` (`__Host-trilha_csrf`), enviado com `Secure`, `Path=/` e sem
`Domain`. O prefixo é o que impede um subdomínio irmão de plantar um valor que ele conhece:
o navegador só aceita esse nome vindo deste host, em HTTPS. Um `trilha_csrf` sem prefixo
nunca vira o segredo de uma página servida em HTTPS e, desde a 0.165.0, nem é lido lá: uma
requisição que traz só o cookie sem prefixo responde 403, e um formulário aberto antes do
deploy da 0.164 precisa ser carregado de novo. Um nome
que você definiu fica como está escrito: coloque `__Host-` nele para ter a mesma proteção.

```go
cfg.CSRF = trilha.CSRF{Cookie: "billing_csrf", Field: "_billing_csrf", Header: "X-Billing-CSRF"}
```

Troque quando o app não estiver sozinho na página: montado dentro de um servidor que já
escreve `_csrf`, dois campos escondidos com o mesmo nome chegam ao handler e o navegador
manda o cookie que quiser. Campo vazio fica com o padrão, então trocar um é uma linha. O nome
posto aqui é o que `CSRFInput`, `CSRFToken`, a verificação, a lista do CORS e o cliente de
teste usam — não existe um segundo lugar para manter em dia.

### CORS

`CORS` fica desligado enquanto `Origins` estiver vazio: nenhum cabeçalho novo, e o `OPTIONS`
continua chegando ao roteador.

| Campo | Papel |
|---|---|
| `Origins []string` | origens exatas (`https://app.exemplo.com`), ou a entrada única `"*"` |
| `Methods []string` | padrão `GET, HEAD, POST, PUT, PATCH, DELETE` |
| `Headers []string` | o que o cliente pode mandar; padrão `Content-Type, Authorization, X-CSRF-Token, Trilha-Fragment` |
| `Expose []string` | cabeçalhos de resposta que o script da outra origem pode ler |
| `Credentials bool` | libera cookie e `Authorization`; incompatível com `"*"` |
| `MaxAge time.Duration` | quanto o navegador guarda o preflight; zero omite o cabeçalho |

Política insegura ou malformada entra em pânico no `New` (`"*"` com `Credentials`, `"*"`
misturado com outras origens, origem com caminho, barra no fim ou sem esquema). O porquê
está em [Segurança](/pt/aprender/seguranca).

### Timeouts

`Timeouts.Shutdown` (5 s) é quanto `ListenAndServe` espera as requisições em andamento após
`SIGINT`/`SIGTERM`. Zero significa "padrão"; `trilha.NoTimeout` desliga o limite (uploads grandes em rede
lenta, long polling). `Write` vale para a resposta inteira: em vez de desligá-lo
globalmente, uma rota que transmite deve usar `c.Stream()` (SSE) ou `c.NoWriteDeadline()`.

```go
func Config(cfg *trilha.Config) {
	cfg.Timeouts.Read = trilha.NoTimeout // uploads de 32 MB do celular
}
```

### Estáticos

`StaticCacheControl` troca o `Cache-Control` de produção do arquivo pedido sem a versão atual
(dev sempre manda `no-cache`); a URL que o `c.Asset` entrega já é `immutable`, então mantenha
este curto. Arquivos de texto vão comprimidos em gzip para quem aceita.
`StaticHeaders(nome, cabeçalhos)` roda depois, por arquivo, e pode mudar qualquer cabeçalho:

```go
cfg.StaticCacheControl = "public, max-age=86400" // arquivos sem ?v=; o ?v= certo já é immutable
cfg.StaticHeaders = func(name string, h http.Header) {
	if name == "robots.txt" { h.Set("Cache-Control", "no-store") }
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
}
```

O tipo de mídia sai de uma tabela do framework, igual em toda máquina, que conhece os formatos comuns
da web e os de 3D (`.glb`, `.gltf`, `.ktx2`, `.hdr`, `.exr`). O `StaticTypes` acrescenta ou troca.

Um arquivo já comprimido ao lado do original — `hero.glb.br` ou `hero.glb.gz` junto do `hero.glb` — é
o que sai em produção, para o cliente que aceita e sem `Range`:

```bash
gzip -9 -k public/models/hero.glb
brotli -k public/models/hero.glb
```

Faça isso com o que passa de 4 MiB, que a app não comprime sozinha. O `.gz` feito de um arquivo antigo
é percebido e ignorado, com uma linha no log; o `.br` não diz o que guarda, então faça-o no mesmo
passo que faz o original. A Trilha não traz Brotli: a biblioteca padrão não tem.

### Compressão

Respostas de texto saem em gzip para o cliente que manda `Accept-Encoding: gzip`: a página
do SSR, os fragmentos, JSON, CSS, JavaScript e SVG. Um estático versionado (o CSS e o JS do
kit, tudo o que passa por `c.Asset`) é comprimido uma vez por versão e servido da memória;
`.glb` e `.bin` também; o resto é comprimido no caminho.

Nunca comprimido: `text/event-stream` (o buffer do gzip seguraria os eventos), resposta que
já traz `Content-Encoding`, imagens que não sejam SVG, PDF, arquivos compactados e mídia,
`HEAD`, 1xx/204/206/304, requisição com `Range` e corpo abaixo de `Compression.MinSize`
(1 KiB). A resposta comprimida ganha `Vary: Accept-Encoding` e o `ETag` forte vira fraco,
para o 304 continuar funcionando.

```go
cfg.Compression = trilha.Compression{Disabled: true} // atrás de um proxy que já comprime
```

Por causa dela, o token CSRF da página é mascarado a cada resposta — ver
[Segurança](/pt/referencia/seguranca#csrf-e-compressao).

### Árvores estáticas fora de `public/`

`Public` serve uma árvore só, na raiz, o que exige que as pastas no disco tenham o formato
das URLs. Quando não têm — um gerador de ícones que escreve em outro lugar, uma pasta
compartilhada com outro build — `Mounts` liga prefixo a árvore:

```go
cfg.Mounts = map[string]fs.FS{
	"/icones/": sub(embutidos, "static/publico/icons"),
	"/js/":     sub(embutidos, "static/js"),
}
```

As montagens são tentadas antes de `Public`, do prefixo mais longo para o mais curto; um
prefixo que casa sem ter o arquivo cai na próxima e depois em `Public`, então nenhuma
precisa ser exaustiva. As duas respondem **antes de uma rota com curinga** e depois de uma
rota escrita por inteiro: um app com `/{lang}` na raiz serve `/ui.css` do arquivo, não da
página, e o `Asset` avisa no log quando o endereço que ele devolve é de uma rota literal
(veja [convenções](/pt/referencia/convencoes)). `StaticCacheControl`, `StaticHeaders` e `Asset` tratam um arquivo
montado como qualquer outro, e o `name` que chega ao `StaticHeaders` é o da URL
(`icones/icon-192.png`), que é o que distingue uma montagem da outra.

### O log de requisição

Toda requisição casada por rota é logada. Num app que serve os próprios estáticos, a maior
parte desse volume diz "um arquivo foi servido com 200" — e log que ninguém lê não protege
ninguém. `LogRequest` decide, com a resposta já pronta:

```go
cfg.LogRequest = func(c *trilha.Ctx, status int, _ time.Duration) bool {
	return status >= 400 || c.Pattern() != ""
}
```

Serve também para "não logar health check" e "amostrar 1% do tráfego". Arquivo servido por
`Public` ou por `Mounts` nunca passou por esse log.

O registro traz os dois endereços: `path` é o concreto (`/v/cmtk…/orcamento`), para quem
investiga um caso, e `route` é o gabarito (`/v/{viagemId}/orcamento`), para quem agrega. Um
app com id na URL tem um `path` por registro e um `route` por tela, e reconstruir o segundo a
partir do primeiro por expressão regular fora do app é o problema de cardinalidade que esse
campo existe para evitar. O [`c.Pattern()`](/pt/referencia/ctx) é o mesmo valor dentro do
handler, e é vazio para o que o fallback respondeu — que é o corte usado no exemplo acima
para manter os estáticos fora do log.

### Versão no endereço (`Asset`)

```go
func (a *App) Asset(path string) string
func (c *Ctx) Asset(path string) string // idem, é o que o layout usa
```

`c.Asset("/site.css")` devolve `/site.css?v=8f3a1c92`, onde `v` é o hash FNV-1a do conteúdo
do arquivo em `Config.Mounts` ou `Config.Public` (com o prefixo de `BasePath`, como `c.Base()`). Como o
endereço muda quando o arquivo muda, um deploy nunca deixa alguém com HTML novo e CSS
antigo — o navegador pede uma URL que ele nunca viu.

Um pedido cujo `v` confere recebe `public, max-age=31536000, immutable`, seja qual for o
`StaticCacheControl`; um `v` errado ou ausente cai na regra normal, e em `dev` nada é
imutável. O arquivo é lido uma vez em produção; em `dev` um `Stat` decide se relê, então
editar o CSS e atualizar a página basta.

Caminho que não existe em `Mounts` nem em `Public` volta sem versão, com um aviso no log: um erro de
digitação no layout não derruba a página. `ui.Head` e os exemplos já usam `Asset`.

## App

| Método | Descrição |
|---|---|
| `New(cfg) *App` | cria a aplicação |
| `Register(Route)` | registra uma rota (chamado pelo arquivo gerado) |
| `SetRootLayout(fn)`, `SetNotFound(fn)`, `SetErrorPage(fn)` | ligam os arquivos da raiz; os handlers são um `PageFunc` e um `ErrorPageFunc`, que é o que o arquivo gerado passa |
| `trilha.Provide[T](a, v)` | guarda uma dependência sob o tipo dela (veja "Dependências") |
| `trilha.Use[T](b) T` | lê de volta de um `trilha.Bag` — a interface que um `*Ctx` e um `*App` implementam, e só esses dois, para um handler e um `Setup` lerem a mesma dependência do mesmo jeito |
| `trilha.Lookup[T](b) (T, bool)` | o `Use` de uma dependência opcional: `false` quando nada foi provido, em vez de pânico |
| `Values() map[string]any` | valores globais definidos em `Setup`, por nome e sem tipo |
| `Logger() *slog.Logger` | o logger |
| `Env() Env` | ambiente |
| `Handler() http.Handler` | o mux raiz, para testes e para embutir em outro servidor |
| `ListenAndServe() error` | serve com desligamento gracioso em SIGINT/SIGTERM; depois roda os ganchos de `OnShutdown` |
| `Service(nome, func(ctx) error)`, `StartServices()` | trabalho que vive enquanto o processo vive; um morto derruba a prontidão ([Tempo real](/pt/referencia/tempo-real#appservice)) |
| `OnShutdown(func(*App) error)` | registra o que fechar ao encerrar (pool, fila, flush); `setup.go` pode exportar `Shutdown`, que o arquivo gerado registra |
| `Routes() map[string][]string` | padrões registrados e seus métodos |
| `OfflineRoutes() []string` | os padrões das páginas que declararam `var Offline = true`, em ordem: o que um service worker pode guardar — veja [Offline](/pt/receitas/pwa#offline-a-casca-do-app-e-um-outbox-de-formularios) |
| `Route(pattern) (Route, bool)` | uma rota registrada, em cópia: o `Kind`, os métodos e a cadeia |
| `Probe(*http.Request) bool` | roda a cadeia da rota sem o handler; `true` quando quem chama passaria (ver "Sondar uma rota") |
| `AddExportPath(paths...)` | caminhos extras para `Export`; último segmento com ponto exporta como o arquivo, não como `index.html` |
| `ExportPaths() []string` | o que `Export` vai renderizar |
| `Export(dir) error` | escreve o site estático |
| `BasePath() string` | prefixo de URL |
| `Security() *Security` | cabeçalhos, ajustáveis em `Setup` |
| `Config() *Config` | a configuração inteira, ajustável em `Setup` (veja "Onde configurar") |

`trilha.Run(a)` é o que o `main` gerado chama: exporta se `TRILHA_EXPORT` estiver definido,
senão serve. `trilha.Fatal(err)` registra e encerra, ignorando `http.ErrServerClosed`.

**O `RunShutdown()` roda esses ganchos agora**, do mais novo para o mais antigo, e devolve o que
eles devolveram. O `ListenAndServe` o chama quando o servidor para, que é o caminho normal e o
que ninguém precisa pensar; ele é exportado pelos dois casos em que nada para um servidor. Um
teste que precisa provar que o pool foi fechado ou que a última linha de auditoria foi gravada o
chama no fim — gravação que ninguém consegue disparar é gravação que ninguém consegue conferir, e
é justamente a que aparece quebrada em produção. Um `main` seu, servindo por um `http.Server` ou
dentro de outro binário, o chama depois do próprio `Shutdown`, porque os ganchos são onde a
aplicação pôs o trabalho que tem de acontecer depois da última requisição, e não depois do último
byte.

### Sondar uma rota

`Probe` responde *esta requisição seria permitida?* sem responder a requisição: a cadeia de
middlewares roda — sessão, chave de API, política, limite de taxa — e o handler não. É como
[`mcp.FromRoutes`](/pt/referencia/mcp#a-sua-api-como-ferramentas) lista só as ferramentas que
quem chama pode usar, e o que um menu pode perguntar antes de desenhar um link.

```go
req := httptest.NewRequest("POST", "/api/posts", nil)
req.Header.Set("Authorization", c.Request().Header.Get("Authorization"))
if a.Probe(req) { /* quem chama pode criar posts */ }
```

Dentro da cadeia, `c.Probing()` diz isso. As guardas do próprio framework já respeitam — uma
sonda não gasta token de `Config.RateLimit` nem de `trilha.Limit`, não conta uso de chave de
API, não emite evento de segurança e não escreve log de requisição — e um middleware seu que
conta, cobra ou envia alguma coisa deve fazer a mesma pergunta.

`trilha.WithVia(req, "mcp")` marca uma requisição como chegada por uma ponte, e o ator do
registro de auditoria passa a dizer `Via: "mcp"` em vez de `session` — a tela de auditoria
filtra por isso.

### Dependências

Uma página precisa do store, do pool, do mailer. Guardar isso em variáveis de pacote funciona
até o dia em que existem dois apps no mesmo processo — um hospedeiro que monta dois, ou um
teste que constrói o segundo — e aí os dois leem as mesmas globais, e o segundo teste a rodar
enxerga os dados do primeiro.

```go
func Setup(a *trilha.App) error {
	store := posts.New()
	trilha.Provide(a, store)
	return nil
}
```

```go
func Page(c *trilha.Ctx) (h.Node, error) {
	store := trilha.Use[*posts.Store](c)
	...
}
```

`Provide` guarda o valor sob o tipo dele; `Use[T]` lê de volta, e aceita tanto o `*Ctx` de um
handler quanto o próprio `*App` — que é o que `Setup` e um teste têm na mão. Um tipo que
ninguém proveu estoura na chamada, dizendo qual tipo é, em vez de aparecer depois como um nil
em outro lugar.

Opcional? `Lookup`. Um serviço provido só quando a configuração dele existe é perguntado, não
presumido — o `Provide` continua sendo a única resposta para "está ligado?":

```go
if t, ok := trilha.Lookup[*teste.Servico](c); ok {
	return t.Iniciar(c)
}
return c.Redirect("/contato")
```

O tipo é a chave, então uma costura se declara escrevendo o tipo: `trilha.Provide[Mailer](a,
SMTPMailer{...})` guarda uma interface, e o handler que pede `Use[Mailer](c)` nunca fica
sabendo qual implementação recebeu. Sem o argumento de tipo a chave seria `SMTPMailer`, e o
handler estaria pedindo outra coisa.

`Values()` continua ali para cola por nome, e `c.Get`/`c.Set` são os valores por requisição
que um middleware deixa para trás — outra pergunta, respondida em
[Middleware](/pt/aprender/middleware).

### `main` próprio

Se algum arquivo do pacote `main` do projeto já declara `func main()`, o gerador omite o
dele e escreve só `newApp()`. Você fica com o controle do ciclo de vida:

```go
func main() {
	a := newApp()
	if err := migrar(a); err != nil { // entre o Setup e o servidor
		trilha.Fatal(err)
	}
	trilha.Run(a)
}
```

`public/` é opcional: o `//go:embed` só é gerado quando a pasta tem arquivos.

### Um app dentro de outro binário

Quando a pasta declara um pacote diferente de `main`, o arquivo gerado acompanha e exporta o
construtor:

```go
// internal/crm/trilha_gen.go → package crm, func NewApp() *trilha.App

mux := http.NewServeMux()
mux.HandleFunc("/legado", legado.Handler)
mux.Handle("/", crm.NewApp().Handler())
http.ListenAndServe(":8080", mux)
```

O `Handler()` devolve o `http.Handler` do app inteiro — roteamento, estáticos, middlewares e
páginas de erro — então o hospedeiro monta como monta qualquer handler. O `trilha gen` não
precisa de nada além do pacote que a pasta já declara; veja
[CLI](/pt/referencia/cli#um-app-dentro-de-um-binario-que-ja-existe).

## Testar um app

O arquivo gerado define `newApp()`, e o `package trilha` traz o cliente de teste, então um
teste no pacote `main` do projeto passa pelo app de verdade sem encanamento próprio:

```go
func TestHome(t *testing.T) {
	trilha.TestRequest(t, newApp(), "GET", "/").WantStatus(200).WantContains("<h1>")
}
```

| Símbolo | Papel |
|---|---|
| `TestingT` | `Helper()` e `Fatalf(...)`: o que os auxiliares usam de `*testing.T`, para o pacote nunca importar `testing` |
| `TestRequest(t, a *App, method, target string, opts ...TestOption) *TestResponse` | um pedido no app inteiro |
| `TestRoute(t, r Route, method, target string, opts ...TestOption) *TestResponse` | um `route.go`, com seus middlewares |
| `TestPage(t, r Route, target string, opts ...TestOption) *TestResponse` | uma página, com seus layouts; o `Node` vem preenchido |
| `NewTestClient(t, a *App) *TestClient` | o cliente com pote de cookies |
| `(*TestClient) Request`, `Get(caminho)`, `PostForm(caminho, values)`, `PostJSON(caminho, v)` | os pedidos; o `PostForm` leva o token CSRF do pote e o `PostJSON` serializa o valor e manda como `application/json` |
| `(*TestClient) SubmitForm(res, sel, values, opts...)` | envia o formulário de uma página já recebida, como o navegador: os campos que o HTML carrega, `values` por cima, o `action` e o `method` dele, sem cabeçalho de CSRF |
| `(*TestClient) WebSocket(target, opts...) (url, header)` | serve o app numa porta de verdade e devolve o que o `Dial` de uma biblioteca de WebSocket recebe |
| `TestOption` | `WithApp`, `WithHeader`, `WithCookie`, `WithSigned`, `WithForm`, `WithJSON`, `WithBody`, `WithFormCSRF`, `WithoutCSRF` |
| `TestResponse` | `Node`, `WantStatus`, `WantContains`, `WantHeader`, `JSON(&v)`, `Cookie(nome)`; embute o `*httptest.ResponseRecorder` |

Todo pedido leva o cookie do CSRF e, num método com corpo, o cabeçalho `X-CSRF-Token`
correspondente: cookie e token vêm do mesmo cliente, que é exatamente o que o duplo envio
pede de um navegador. O `WithoutCSRF()` é como um teste prova a recusa.

Esse cabeçalho é também o que um `<form>` comum nunca manda, então o `PostForm` passa numa página
cujo formulário não tem `trilha.CSRFInput(c)` e o navegador recebe 403. O `SubmitForm` lê o
formulário da resposta e manda só o que ele carrega; o `WithFormCSRF()` faz o mesmo para um corpo
que você escreve: o cookie vai, o cabeçalho não.

Nenhuma asserção `Want` devolve `error` — em teste, o valor de um erro é parar com a mensagem
certa, então a falha imprime o alvo, o status e o corpo. O que as asserções prontas não cobrem é
um `if` sobre o recorder embutido. Veja [Testes](/pt/aprender/testes) para a trilha inteira.

### O HTML servido (`PageSnapshot`)

Um retrato é a resposta como o navegador a recebe, sem o que muda a cada requisição: o nonce da
Content-Security-Policy, o token CSRF, o request id, os valores de cookie, os carimbos de data e
as durações do `Server-Timing` viram `{{NONCE}}`, `{{CSRF}}`, `{{RID}}`, `{{COOKIE}}`,
`{{DATE}}` e `{{DUR}}`. Os valores são os que a própria resposta revela, trocados literalmente —
nada é adivinhado pela forma do HTML. Duas execuções dão o mesmo texto, então a página pode ser
segurada num arquivo golden:

```go
var update = flag.Bool("update", false, "regrava os retratos")

func TestPaginaDeLogin(t *testing.T) {
	snap := trilha.CapturePage(t, newApp(), "GET", "/login")
	for _, err := range []error{
		snap.MatchGolden("testdata/snapshots/login.txt", *update),
		snap.HasCSRFToken(), snap.HasCSPNonce(), snap.HasSafeCookies(),
	} {
		if err != nil {
			t.Error(err)
		}
	}
}
```

| Símbolo | Papel |
|---|---|
| `CapturePage(t, a *App, method, target string, opts ...TestOption) PageSnapshot` | um pedido, o seu retrato |
| `(*TestResponse) Snapshot() PageSnapshot` | o retrato de uma resposta — atrás do login, de um `TestClient` que entrou |
| `PageSnapshot` | `Status`, `Header`, `Body`, já normalizados; `String()` é o formato do golden |
| `(PageSnapshot) MatchGolden(path string, update bool) error` | compara com o arquivo, ou o grava com `update`; o erro dá a linha e a coluna |
| `(PageSnapshot) HasCSRFToken() error` | todo formulário que não é GET leva o campo oculto do CSRF |
| `(PageSnapshot) HasCSPNonce() error` | todo `<script>`/`<style>` inline leva o nonce que a política anuncia (`E_CSP_NONCE`) |
| `(PageSnapshot) HasSafeCookies() error` | todo cookie gravado é `HttpOnly` e tem `SameSite` |
| `(PageSnapshot) HasNoSecret(values ...string) error` | nenhum dos valores está no corpo nem num cabeçalho |
| `(PageSnapshot) HasAria(sel, attr string) error` | todo elemento que casa com `sel` tem `attr`; nenhum casar também é erro |
| `(PageSnapshot) FocusedOnError(sel string) error` | depois de um 422, o primeiro `aria-invalid="true"` — onde o kit põe o foco — é `sel` |

Estas devolvem `error` em vez de parar, porque uma página é conferida em várias coisas de uma
vez e toda falha merece ser lida. Cada mensagem diz o que se procurou, o que se achou e o que
mudar. Os seletores são só compostos: `tag`, `#id`, `.classe`, `[attr]` e `[attr=valor]`
juntos, como em `input[name=email]`. O que só o navegador vê — o foco se movendo de fato, um
fragmento trocado, uma ilha montada — é trabalho do módulo `uitest`; veja
[Testes](/pt/aprender/testes).

## Configurações

A configuração que o administrador muda sem redeploy é um padrão que toda aplicação escreve à
mão: uma tabela de settings, um GET que devolve JSON, um PUT, uma tela com um formulário por
seção — e validação em nenhum deles. O `trilha.Settings[T]` é a struct sendo a configuração, e a
tela vindo dela.

```go
type Assistente struct {
	Modelo      string  `json:"modelo"      form:"modelo"      validate:"required,max=60" label:"Modelo" help:"o nome que o provedor conhece"`
	Temperatura float64 `json:"temperatura" form:"temperatura" validate:"min=0,max=2" label:"Temperatura"`
	Ferramentas bool    `json:"ferramentas" form:"ferramentas" label:"Deixar usar as ferramentas"`
}

var Cfg = trilha.NewSettings("assistente", Assistente{Temperatura: 0.7, Ferramentas: true})

func Setup(a *trilha.App) error { return Cfg.Bind(a, store) } // store nil = memória

cfg := Cfg.Get()                    // uma cópia, segura em qualquer goroutine
func POST(c *trilha.Ctx) error { return Cfg.Update(c) }
```

| Símbolo | Papel |
|---|---|
| `NewSettings(chave, padrões)` | declara a seção; os padrões respondem antes de alguém gravar |
| `Bind(app, store)` | lê o que foi gravado, no Setup; store nil guarda em memória e avisa uma vez |
| `Get() T` | a configuração atual, copiada |
| `Set(T) error` | grava uma seção que a própria aplicação montou |
| `Update(c) error` | o POST inteiro: bind, valida, grava, audita, redireciona |
| `Schema()` / `Values()` | o formulário da seção e o que ele mostra |
| `SettingsStore` | `Load(chave)` / `Save(chave, dados)` sobre o que a app já roda |
| `trilha.SchemaOf[T]()` | o formulário de qualquer struct, a partir das tags dela |
| `ui.SettingsForm(c, seção, errs)` | a tela: um campo por campo, do tipo que as tags pediram |

As tags fazem três trabalhos ao mesmo tempo: `json` diz como é guardado, `form` nomeia o input —
o mesmo nome que o `Bind` lê — e `validate` é a regra, a mesma na tela e em qualquer outro lugar
que grave. `label` e `help` são o que a pessoa lê. `oneof` vira select, `bool` vira checkbox,
número carrega a sua faixa.

**Um 422 não grava nada.** É a metade que toda tela de configuração feita à mão erra: valida na
tela e salva de qualquer jeito.

**Seção escrita por uma versão anterior da struct não derruba o app.** Campo que mudou de nome
fica no padrão, e um valor ilegível cai nos padrões com uma linha no log — configuração vazia em
produção é pior que configuração desatualizada.

**A linha de auditoria diz quais campos mudaram e nunca os valores.** Tela de configuração é onde
mora um token, e uma trilha que o copia é um segundo lugar de onde ele vaza.

O `SchemaOf` explode num campo que nenhum formulário segura — mapa, fatia, struct aninhada —
porque a alternativa é uma tela que silenciosamente não edita parte da própria configuração.

O [`trilha add settings`](/pt/referencia/cli#trilha-add) escreve a seção e esta tela.

@demo ui-configuracoes

## Versioned[T]

Um histórico numerado de uma coisa, com uma versão marcada como publicada — o padrão que duas
telas da mesma aplicação sempre acabam escrevendo duas vezes.

```go
var Modelos = trilha.NewVersioned[Modelo]("modelos", trilha.VersionedOpts{})

n, _ := Modelos.Draft(c, id)                // n+1, cópia da corrente
n, _ = Modelos.Save(c, id, m, "ajuste")     // grava no rascunho aberto
_ = Modelos.Publish(c, id, n)               // congela n e passa a ser a corrente

m, v, _ := Modelos.Current(ctx, id)         // a publicada, ou o rascunho antes do primeiro publish
hist, _ := Modelos.History(ctx, id)
n, _ = Modelos.Restore(c, id, 3)            // uma versão nova com o conteúdo da 3
```

**Versão publicada não muda.** `Save` numa delas devolve `ErrVersionFrozen`, com o `Hint` que diz
o que fazer — abrir um rascunho. É a regra que uma aplicação escreve na mão, uma vez por tela, um
pouco diferente em cada. **Restaurar cria**: voltar é uma coisa que aconteceu, e um histórico que
perde uma linha é um histórico com que ninguém responde pergunta.

Cada `Save`, `Publish` e `Restore` escreve uma linha na trilha de auditoria: quem publicou o quê é
a pergunta que chega uma semana depois. O valor é guardado em JSON, então uma versão escrita antes
de um campo existir continua sendo lida — com o campo no valor zero, em vez de um erro.

O store é o `trilha.VersionMemory()` por padrão; um `trilha.VersionStore` — uma tabela atrás de
`Save`, `List` e `Get`, sobre valores `trilha.VersionRecord`, que guardam os bytes e não a
struct, então uma tabela serve toda espécie de coisa da aplicação — é o passo seguinte, e
nenhuma tela muda. Um id ou um número sem versão atrás responde `trilha.ErrNoVersion`, e o
`Hint` do `ErrVersionFrozen` leva o código `trilha.ErrFrozen` (`E_VERSION_FROZEN`), que é o que
uma tela casa quando quer oferecer o botão de abrir rascunho em vez da mensagem. A tela, com uma
demo, é o [`ui.VersionList`](/pt/referencia/ui#versionlist). Nenhuma receita a escreve: não há
`trilha add` para esta, é o primitivo do framework usado direto na página da aplicação.

## Prazos

Toda aplicação com data de vencimento acaba escrevendo a mesma conta: quantos venceram, quantos
vencem nos próximos trinta dias, qual é o próximo, e de que cor fica cada faixa.

```go
resumo := trilha.Deadlines(itens, trilha.DeadlineOpts{
	Horizons: []int{7, 30, 90},
	Now:      time.Now().In(c.Location()),
})

resumo.Overdue      // []Deadline, do mais antigo para o mais novo
resumo.Within[30]   // tudo que vence nos próximos trinta dias
resumo.Next         // o mais próximo que ainda não venceu, ou nil
resumo.ByKind       // map[string]DeadlineKind: por Kind, quantos abertos e quantos vencidos
```

Um `Deadline` é um `Title`, um `Kind`, um `Due`, uma `URL`, um `Owner` e um `Done`.

**Um prazo é uma data, não um instante.** O que vence hoje não está vencido até hoje acabar.
Comparar dois `time.Time` direto é o erro que isto existe para remover: marca como atrasada a manhã
do dia do vencimento, e ninguém percebe até alguém ser cobrado por uma certidão que ainda valia. E
*qual* é o dia depende de onde está quem lê, então o fuso é o `DeadlineOpts.In` e não o da máquina
— vazio é o fuso que o `Now` já carrega, que é o que `time.Now().In(c.Location())` dá.

**Item `Done` fica fora de todas as faixas**, inclusive do `Total` e do `ByKind`: um prazo
resolvido não é um prazo, é história.

As faixas são **cumulativas** — `Within[30]` inclui o que está em `Within[7]`, porque é isso que
"vence em trinta dias" quer dizer. O que passa da última faixa é o `Later`. A tela que quiser o
anel entre duas faixas subtrai.

A tela, com uma demo, é o [`ui.DeadlineCards`](/pt/referencia/ui#deadlinecards). Nenhuma receita
a escreve: é o primitivo do framework, usado direto na página da aplicação.

### Dias úteis

```go
cal := trilha.BusinessDays(feriados...)         // um *BusinessCalendar; as datas são da aplicação
prazo := cal.Add(time.Now(), 5)                 // cinco dias úteis a partir de hoje
cal.IsBusinessDay(d)                            // fim de semana e essas datas não são

resumo := trilha.Deadlines(itens, trilha.DeadlineOpts{Business: cal})
```

Com um calendário, as faixas contam em dias úteis: trinta dias úteis vão bem mais longe no mês do
que trinta dias corridos. **Os feriados são seus**, e não existe `HolidaysBR` no framework: essa
tabela muda por país e por ano, e um calendário que o framework chutasse seria uma conta errada de
que ninguém desconfia.

As telas são o [`ui.DeadlineCards`, o `ui.DeadlineList` e o `ui.DeadlineBadge`](/pt/referencia/ui).
