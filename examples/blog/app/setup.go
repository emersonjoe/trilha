package app

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/ai/mcp"
	"github.com/emersonjoe/trilha/cache"
	"github.com/emersonjoe/trilha/examples/blog/internal/icones"
	"github.com/emersonjoe/trilha/examples/blog/internal/posts"
	"github.com/emersonjoe/trilha/examples/blog/internal/tarefas"
	"github.com/emersonjoe/trilha/webhook"
)

// Config runs before trilha.New: the place to change fields New derives
// from (Logger, Secret, RateLimit, TrustedProxies) or to read your own config.
// Devolver erro é opcional; é o que permite falhar onde a configuração é
// lida, que é a operação que mais falha na subida.
func Config(cfg *trilha.Config) error {
	// The layout links assets through c.Asset, which puts the content hash in
	// the URL, and that URL is already cached for a year. This line is for
	// what arrives without the right ?v= — a favicon, a guessed version — and
	// so it stays short: immutable here would freeze the wrong file.
	cfg.StaticCacheControl = "public, max-age=86400"
	// O app inteiro é escrito para quem lê em português, e é isso que decide o
	// separador de uma planilha, o formato de uma data e a palavra para
	// verdadeiro. Sem esta linha, o Excel daqui abre o CSV como uma coluna só.
	cfg.Locale = "pt-BR"
	// E o posto de atendimento em /idiomas fala com quem não lê português: com
	// mais de um idioma na lista, o c.Locale passa a ser do pedido — o que a
	// sessão guardou, o `?lang`, o cookie que ele deixou, o Accept-Language —
	// e o cfg.Locale acima só sobra como o padrão de quem não pediu nada.
	cfg.Locales = []string{"pt-BR", "ht", "fr"}
	// As mensagens do app moram em i18n/<locale>.json, embutidas no binário. O
	// crioulo traduziu a primeira tela; o que falta nele é lido em francês
	// antes de cair no português.
	cat, err := trilha.LoadCatalog(mensagens, "i18n")
	if err != nil {
		return err
	}
	cat.Fallback = map[string]string{"ht": "fr"}
	cfg.Catalog = cat
	cfg.TimeZone = "America/Sao_Paulo"
	// As sondas /_trilha/health/live e /ready já existem sem configuração. O
	// endereço de métricas é opt-in: aqui ele só aparece quando o ambiente
	// traz TRILHA_METRICS, e quem raspa precisa de TRILHA_OBS_TOKEN.
	cfg.Observability.CacheFor = 2 * time.Second
	// Os ícones não moram em public/: quem os gera escreve em internal/icones.
	// A montagem liga o prefixo de URL à árvore de disco, sem mexer em nenhuma
	// das duas.
	cfg.Mounts = map[string]fs.FS{"/icones/": icones.FS()}
	// O log de requisição fica com o que alguém vai ler: arquivo estático
	// servido com 200 é a maior parte do volume e não diz nada. Quem não tem
	// gabarito de rota veio do fallback — estático, 404, barra sobrando —, e é
	// exatamente esse o corte.
	cfg.LogRequest = func(c *trilha.Ctx, status int, _ time.Duration) bool {
		return status >= 400 || c.Pattern() != ""
	}
	// O worker de /tela é um documento à parte: não herda a política da página
	// que o iniciou, então o que ele pode é dito aqui (#341).
	cfg.Workers = map[string]trilha.WorkerPolicy{"/tela-sim.js": {Isolated: true, Wasm: true}}
	// A /api é chamada pelo painel que mora em outro endereço. A lista é
	// exata: subdomínio curinga é onde o CORS costuma vazar. Sem credencial,
	// porque o painel manda token no cabeçalho, não cookie.
	cfg.CORS = trilha.CORS{
		Origins: []string{"https://painel.exemplo.com"},
		Methods: []string{"GET", "POST", "DELETE"},
		MaxAge:  10 * time.Minute,
	}
	// Aqui é onde a configuração do próprio app é lida — e onde ela falha.
	if v := os.Getenv("BLOG_CACHE_SEGUNDOS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("BLOG_CACHE_SEGUNDOS: %w", err)
		}
		cfg.Observability.CacheFor = time.Duration(n) * time.Second
	}
	return nil
}

// openAPI is the document `trilha openapi -o app/mcp/openapi.json` writes.
// It is what gives the MCP tools below their descriptions and argument
// schemas; `trilha check` fails when it falls behind the routes.
//
//go:embed mcp/openapi.json
var openAPI []byte

// mensagens é o catálogo do app: um arquivo por idioma, embutido no binário
// para que o build continue sendo um executável só.
//
//go:embed i18n
var mensagens embed.FS

// Setup runs once before the server starts.
func Setup(a *trilha.App) error {
	// O app fala português; as mensagens de validação também.
	trilha.UseValidationPTBR()
	// O cache é do app, não do framework: quem o cria decide o teto, o nome
	// que aparece em /metrics e quem enxerga a variável. Aqui ele vive no
	// pacote que produz as listas, ao lado das escritas que o derrubam.
	// As dependências do app são valores do app, não estado de pacote: assim
	// uma suíte que sobe um servidor por teste dá a cada um o seu store, e
	// nenhum teste vê o cache do outro.
	store := posts.New()
	store.Cache = cache.New(cache.Options{Name: "posts", MaxEntries: 500, Metrics: a.Metrics()})
	store.Seed()
	trilha.Provide(a, store)
	a.Values()["site"] = "Trilha Blog"
	// Prontidão: o app só serve depois que o "banco" (aqui, a memória de
	// posts) responde. A verificação tem prazo e o resultado fica em cache,
	// então a sonda não vira carga.
	a.Check("posts", func(ctx context.Context) error {
		if store.Count() == 0 {
			return errors.New("nenhum post carregado")
		}
		return nil
	})
	// Métrica de domínio: aparece na raspagem junto com as do framework.
	store.Published = a.Metrics().Counter("blog_posts_total", "Posts publicados desde o início do processo.")
	// O que este app avisa para fora. A lista é fechada: um erro de digitação
	// num Emit vira erro na hora, e não um evento que ninguém assina — que,
	// visto de fora, é idêntico a um parceiro que não está ouvindo.
	hooks := webhook.New(webhook.Options{
		Events: []string{"documento.processado", "documento.falhou"},
		Env:    a.Env(),
	})
	trilha.Provide(a, hooks)
	if err := hooks.Setup(a); err != nil {
		return err
	}
	// O processamento longo é um valor do app, como o store: cada servidor de
	// teste tem o seu, e nenhum teste vê a tarefa do outro. O Setup varre o
	// que um processo anterior deixou pendurado e pendura o Shutdown no app,
	// para um deploy no meio de um processamento esperar em vez de cortar.
	//
	// Os dois módulos se encontram aqui: quando a tarefa termina, ela avisa
	// para fora. É a forma que o par tem numa aplicação de verdade — o
	// trabalho longo acontece, e alguém do lado de fora precisa saber.
	motor := tarefas.Novo(hooks)
	trilha.Provide(a, motor)
	if err := motor.Setup(a); err != nil {
		return err
	}
	// A /api também é um conjunto de ferramentas MCP, em /mcp: as mesmas
	// rotas, o mesmo limite, o mesmo JSON. Um agente que só fala o protocolo
	// lista e cria posts sem que ninguém escreva uma segunda API para ele.
	trilha.Provide(a, mcp.FromRoutes(a, mcp.FromRoutesOpts{Name: "blog", Version: "1.0", OpenAPI: openAPI}))
	// Limite global brando; /api tem o seu próprio em app/api/middleware.go.
	a.Security().CSPExtra = map[string][]string{"img-src": {"https:"}}
	return nil
}
