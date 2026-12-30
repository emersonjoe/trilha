package main

import (
	"os"
	"strings"
)

// lang is the CLI language: "en" (default) or "pt".
var lang = detectLang(os.Getenv)

// detectLang picks the CLI language from TRILHA_LANG, then LC_ALL,
// LC_MESSAGES and LANG. A value starting with "pt" (any case) selects
// Portuguese; anything else, including no value, selects English.
func detectLang(getenv func(string) string) string {
	for _, k := range []string{"TRILHA_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.TrimSpace(getenv(k))
		if v == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(v), "pt") {
			return "pt"
		}
		return "en"
	}
	return "en"
}

// t returns the message for key in the CLI language. Unknown keys return
// the key itself so a typo is visible instead of silent.
func t(key string) string {
	m, ok := msgs[key]
	if !ok {
		return key
	}
	if lang == "pt" && m[1] != "" {
		return m[1]
	}
	return m[0]
}

// msgs holds every user-facing CLI message: {English, Portuguese}.
var msgs = map[string][2]string{
	"usage": {`trilha — Next.js-style web framework for Go with file-based routing

Usage:
  trilha new <dir> [--module path] [--lang en|pt] [--agents]   create a new project
  trilha gen [--check]                              generate trilha_gen.go from app/ (--check: fail if stale)
  trilha generate page|route|test <url> | component <Name>   write a skeleton in the right place
    [--methods GET,POST] [--bind Type] [--form Type] [--layout file] [--bare] [--lang en|pt]
  trilha dev [--addr 127.0.0.1:3000]                dev server with live reload
  trilha build [-o bin/<name>]                      generate + compile a single binary
  trilha check [--json] [--fix]                     the single gate: gen, gofmt, vet, test, audit, openapi
  trilha ctx [--json] [--routes|--types|--all]      the map of the project: routes, API, types, setup
  trilha routes                                     list the discovered routes
  trilha export [-o out] [--base /prefix]           export the static pages as HTML
  trilha openapi [-o file] [--check]                write the OpenAPI document of the API routes
  trilha audit [--no-vuln]                          check the project's security and configuration
  trilha secret                                     print a signing key for TRILHA_SECRET
  trilha add [recipe...] [--lang pt] [--dry-run]    write framework recipes into the project
  trilha i18n extract [--write] | missing <locale>  the keys c.T uses, and what a locale still lacks
  trilha ui [--force] [--css-only|--js-only]        write/update the ui kit in public/
  trilha ui describe [Name] [--json]                the ui catalogue: what exists and how it is called
  trilha ui components [--json]                     list the component catalogue for tools and agents
  trilha ui icons [--json]                          list every supported icon name
  trilha inspect api ui.Component                   inspect one stable UI symbol
  trilha agents [--force] [--lang en|pt]            write AGENTS.md, CLAUDE.md, the quality skill and the hook
  trilha hooks [--force]                            write .githooks/pre-commit and point git at it
  trilha precommit [--all]                          staged files within 5,000 tokens and 500 lines of source
  trilha mcp [--write]                              MCP server over stdio for an agent without a shell
  trilha docs [topic|words] [--lang en|pt]          the documentation of this version, embedded in the binary
  trilha mcp --from-routes [--include /api/v1/*]    the tools mcp.FromRoutes would expose for this API
  trilha migrate next <next-dir> [--out app]        skeleton of app/ and MIGRATION.md from a Next.js project
  trilha client <openapi.json|URL> [--check]       generate the Go client of an API that already exists
  trilha vendor [<pkg@version>] [--check] [--from URL]  pin a JavaScript module in public/vendor
  trilha assets push <dir|s3://bucket/prefix> [--check]  send the .external folders of public/ to where a CDN reads
  trilha wasm build|test  compile wasm/<name>/ for the browser, or run its tests on both sides
  trilha islands build [--check]                    compile islands/ into public/: tsc, or the build script of islands/package.json
  trilha version
  trilha <name> …                                   runs trilha-<name> from the PATH: trilha-spec (the protocol), trilha-runner

Language: TRILHA_LANG=en|pt (falls back to LC_ALL, LC_MESSAGES, LANG).
`, `trilha — framework web para Go com roteamento por arquivos

Uso:
  trilha new <dir> [--module caminho] [--lang en|pt] [--agents]  cria um projeto novo
  trilha gen [--check]                                gera trilha_gen.go a partir de app/ (--check: falha se desatualizado)
  trilha generate page|route|test <url> | component <Nome>  grava um esqueleto no lugar certo
    [--methods GET,POST] [--bind Tipo] [--form Tipo] [--layout arquivo] [--bare] [--lang en|pt]
  trilha dev [--addr 127.0.0.1:3000]                  dev server com recarga automática
  trilha build [-o bin/<nome>]                        gera + compila um binário único
  trilha check [--json] [--fix]                       o portão único: gen, gofmt, vet, test, audit, openapi
  trilha ctx [--json] [--routes|--types|--all]        o mapa do projeto: rotas, API, tipos, setup
  trilha routes                                       lista as rotas descobertas
  trilha export [-o out] [--base /prefixo]            exporta as páginas estáticas em HTML
  trilha openapi [-o arquivo] [--check]               escreve o documento OpenAPI das rotas de API
  trilha audit [--no-vuln]                            verifica segurança e configuração do projeto
  trilha secret                                       imprime uma chave para o TRILHA_SECRET
  trilha add [receita...] [--lang pt] [--dry-run]     escreve receitas do framework no projeto
  trilha i18n extract [--write] | missing <locale>    as chaves que o c.T usa, e o que falta num idioma
  trilha ui [--force] [--css-only|--js-only]          grava/atualiza o kit ui em public/
  trilha ui describe [Nome] [--json]                  o catálogo do ui: o que existe e como se chama
  trilha ui components [--json]                       lista o catálogo de componentes para ferramentas e agentes
  trilha ui icons [--json]                            lista todos os nomes de ícones suportados
  trilha inspect api ui.Componente                    inspeciona um símbolo estável de UI
  trilha agents [--force] [--lang en|pt]              grava AGENTS.md, CLAUDE.md, a skill de qualidade e o hook
  trilha hooks [--force]                              grava .githooks/pre-commit e aponta o git para ele
  trilha precommit [--all]                            arquivos staged dentro de 5.000 tokens e 500 linhas de código
  trilha mcp [--write]                                servidor MCP por stdio, para agente sem shell
  trilha docs [tópico|palavras] [--lang en|pt]        a documentação desta versão, embutida no binário
  trilha mcp --from-routes [--include /api/v1/*]      as ferramentas que mcp.FromRoutes exporia para esta API
  trilha migrate next <dir-do-next> [--out app]       esqueleto do app/ e MIGRATION.md a partir de um projeto Next.js
  trilha client <openapi.json|URL> [--check]          gera o cliente Go de uma API que já existe
  trilha vendor [<pkg@versão>] [--check] [--from URL]  fixa um módulo JavaScript em public/vendor
  trilha assets push <pasta|s3://bucket/prefixo> [--check]  manda as pastas .external de public/ para onde uma CDN lê
  trilha wasm build|test  compila wasm/<nome>/ para o navegador, ou roda os testes dele dos dois lados
  trilha islands build [--check]                    compila islands/ para public/: tsc, ou o script build do islands/package.json
  trilha version
  trilha <nome> …                                   roda trilha-<nome> do PATH: trilha-spec (o protocolo), trilha-runner

Idioma: TRILHA_LANG=en|pt (senão LC_ALL, LC_MESSAGES, LANG).
`},
	"flag ctx json":     {"print the map as JSON", "imprime o mapa em JSON"},
	"flag ctx routes":   {"only the routes", "só as rotas"},
	"flag ctx types":    {"only the types", "só os tipos"},
	"flag ctx all":      {"everything, with nothing elided", "tudo, sem nada elidido"},
	"ctx one view":      {"choose one of --routes, --types or --all", "escolha um entre --routes, --types e --all"},
	"flag ctx pack":     {"slice of the map: app, or an installed recipe's name", "fatia do mapa: app, ou o nome de uma receita instalada"},
	"flag ctx budget":   {"token budget for the pack (est.)", "orçamento de tokens para o pack (est.)"},
	"flag ctx strict":   {"fail when the budget cuts anything", "falha quando o orçamento cortar algo"},
	"ctx pack view":     {"--pack chooses its own slice; drop --routes/--types/--all", "--pack escolhe a própria fatia; largue --routes/--types/--all"},
	"ctx budget cut":    {"budget cut: %s — raise --budget or drop --strict", "orçamento estourado: %s — suba --budget ou largue --strict"},
	"fix vuln":          {"upgrade the module to at least the fixed version the advisory names", "suba o módulo para ao menos a versão corrigida que o advisory cita"},
	"fix surface":       {"run make api and commit api/current.txt with the change", "rode make api e commite api/current.txt junto da mudança"},
	"flag check json":   {"print the report as JSON", "imprime o relatório em JSON"},
	"flag check fix":    {"fix what can be fixed: trilha_gen.go and the formatting", "conserta o que dá: trilha_gen.go e a formatação"},
	"check ok":          {"ok", "ok"},
	"check failed":      {"check failed", "check falhou"},
	"gen missing":       {"trilha_gen.go is missing", "trilha_gen.go não existe"},
	"fix islands build": {"run trilha islands build and commit public/ with the sources", "rode trilha islands build e commite public/ junto das fontes"},
	"fix bundle budget": {"load part of it with import(), or raise trilha.maxGzipKB in islands/package.json", "carregue parte com import(), ou suba o trilha.maxGzipKB em islands/package.json"},
	"fix vuln install":  {"run go install golang.org/x/vuln/cmd/govulncheck@latest, with $(go env GOPATH)/bin in the PATH; or unset TRILHA_CHECK_VULN", "rode go install golang.org/x/vuln/cmd/govulncheck@latest, com o $(go env GOPATH)/bin no PATH; ou tire a TRILHA_CHECK_VULN"},
	"fix vuln scan":     {"it needs vuln.go.dev and a govulncheck as new as your Go: go install golang.org/x/vuln/cmd/govulncheck@latest", "ele precisa de vuln.go.dev e de um govulncheck tão novo quanto o seu Go: go install golang.org/x/vuln/cmd/govulncheck@latest"},
	"fix gen":           {"run trilha gen (or trilha check --fix)", "rode trilha gen (ou trilha check --fix)"},
	"gofmt unformatted": {"not gofmt'd", "fora do gofmt"},
	"fix gofmt":         {"run gofmt -w (or trilha check --fix)", "rode gofmt -w (ou trilha check --fix)"},
	"fix vet":           {"fix what go vet reports at this line", "conserte o que o go vet aponta nesta linha"},
	"fix test":          {"run go test ./... and read this test's output", "rode go test ./... e leia a saída deste teste"},
	"fix openapi":       {"run trilha openapi", "rode trilha openapi"},

	// i18n
	"i18n usage":           {"usage: trilha i18n extract [--write] | trilha i18n missing <locale>", "uso: trilha i18n extract [--write] | trilha i18n missing <locale>"},
	"i18n extracted":       {"✓ %d keys used, %d added to %s\n", "✓ %d chaves usadas, %d acrescentadas em %s\n"},
	"i18n missing":         {"%d key(s) missing from %s", "%d chave(s) faltando em %s"},
	"i18n complete":        {"✓ %s has every one of the %d keys the code uses\n", "✓ %s tem todas as %d chaves que o código usa\n"},
	"i18n keys missing":    {"%d key(s) used in the code and not defined here: %s", "%d chave(s) usadas no código e não definidas aqui: %s"},
	"warning prefix":       {"warning: ", "aviso: "},
	"fix i18n":             {"run trilha i18n extract --write and write the messages", "rode trilha i18n extract --write e escreva as mensagens"},
	"fix i18n locale":      {"run trilha i18n missing %s for the whole list; until it is translated the fallback answers", "rode trilha i18n missing %s para a lista inteira; até traduzir, o fallback responde"},
	"unknown command":      {"unknown command: %s\n\n%s", "comando desconhecido: %s\n\n%s"},
	"error:":               {"error:", "erro:"},
	"no app dir":           {"app/ directory not found: run at the project root (or use `trilha new`)", "pasta app/ não encontrada: rode na raiz do projeto (ou use `trilha new`)"},
	"no go.mod":            {"go.mod not found above %s", "go.mod não encontrado acima de %s"},
	"no module line":       {"%s: `module` line not found", "%s: linha `module` não encontrada"},
	"gen done":             {"✓ %s (%d routes)\n", "✓ %s (%d rotas)\n"},
	"islands done":         {"✓ %s (%d islands)\n", "✓ %s (%d ilhas)\n"},
	"wasm usage":           {"usage: trilha wasm build | trilha wasm test", "uso: trilha wasm build | trilha wasm test"},
	"wasm none":            {"no Go package in wasm/<name>/", "nenhum pacote Go em wasm/<nome>/"},
	"wasm no funcs":        {"%s exports no function a page can call\n%s", "%s não exporta nenhuma função que uma página possa chamar\n%s"},
	"wasm build failed":    {"wasm/%s does not compile for the browser:\n%s", "wasm/%s não compila para o navegador:\n%s"},
	"wasm no glue":         {"wasm_exec.js is not in %s: a toolchain downloaded by Go 1.22 or 1.23 comes without it; install that version, or use 1.24 or newer", "o wasm_exec.js não está em %s: a toolchain que o Go 1.22 ou 1.23 baixa vem sem ele; instale essa versão, ou use a 1.24 ou mais nova"},
	"wasm no node":         {"node not found: the tests run compiled to WebAssembly under it", "node não encontrado: é nele que os testes compilados para WebAssembly rodam"},
	"wasm test failed":     {"the two sides do not agree, or a test fails in both", "os dois lados não concordam, ou um teste falha nos dois"},
	"wasm done":            {"✓ %s (%d KB, %d KB compressed)\n", "✓ %s (%d KB, %d KB comprimidos)\n"},
	"wasm over budget":     {"%s: %d KB compressed, over the %d KB of its //trilha:wasm line", "%s: %d KB comprimidos, acima dos %d KB da linha //trilha:wasm"},
	"fix wasm budget":      {"take out what pulls packages in (fmt, encoding/json, a struct in a signature), or raise maxGzipKB", "tire o que puxa pacotes (fmt, encoding/json, um struct numa assinatura), ou suba o maxGzipKB"},
	"assets usage":         {"usage: trilha assets push <dir|s3://bucket/prefix[?region=…&endpoint=…]> [--check]", "uso: trilha assets push <pasta|s3://bucket/prefixo[?region=…&endpoint=…]> [--check]"},
	"flag assets check":    {"compare the destination with the files here and send nothing", "compara o destino com os arquivos daqui e não manda nada"},
	"assets root external": {"public/.external would leave the whole site out of the binary: mark a folder inside public/", "public/.external deixaria o site inteiro fora do binário: marque uma pasta dentro de public/"},
	"assets bad dest":      {"%q is not a folder nor s3://bucket/prefix", "%q não é uma pasta nem s3://bucket/prefixo"},
	"assets no keys":       {"s3:// needs AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY in the environment", "s3:// precisa de AWS_ACCESS_KEY_ID e AWS_SECRET_ACCESS_KEY no ambiente"},
	"assets none":          {"no folder of public/ has an .external file: there is nothing to send", "nenhuma pasta de public/ tem um arquivo .external: não há o que mandar"},
	"assets missing":       {"%s is not there", "%s não está lá"},
	"assets old":           {"%s is there in another version", "%s está lá em outra versão"},
	"assets check failed":  {"the destination lacks %d file(s): run trilha assets push before publishing the app", "faltam %d arquivo(s) no destino: rode trilha assets push antes de publicar a app"},
	"assets check ok":      {"✓ %d files are there, current\n", "✓ %d arquivos estão lá, atuais\n"},
	"assets pushed":        {"✓ %d sent, %d already there\n", "✓ %d enviados, %d já estavam lá\n"},
	"assets budget":        {"public/ puts %d MB in the binary", "public/ põe %d MB no binário"},
	"assets budget hint":   {"leave a folder out with an empty .external file and serve it from a CDN or a mount; the biggest:", "deixe uma pasta de fora com um arquivo .external vazio e sirva de uma CDN ou de um mount; os maiores:"},
	"assets plain":         {"files over 4 MB go out uncompressed", "arquivos acima de 4 MB saem sem compressão"},
	"assets plain hint":    {"leave a compressed copy beside each one: gzip -9 -k FILE, or brotli -k FILE", "deixe uma cópia comprimida ao lado de cada um: gzip -9 -k ARQUIVO, ou brotli -k ARQUIVO"},
	"flag vendor check":    {"re-hash what is in public/vendor against vendor.lock", "confere o hash do que está em public/vendor com o vendor.lock"},
	"flag vendor from":     {"base URL to download from (default https://esm.sh)", "URL base de onde baixar (padrão https://esm.sh)"},
	"vendor done":          {"✓ %s@%s → %s (%d bytes)\n", "✓ %s@%s → %s (%d bytes)\n"},
	"vendor hint":          {"import it from the island: import x from \"/vendor/<name>.js\"", "importe da ilha: import x from \"/vendor/<nome>.js\""},
	"vendor ok":            {"✓ %d vendored modules match vendor.lock\n", "✓ %d módulos fixados batem com o vendor.lock\n"},
	"vendor scheme":        {"vendor downloads over http or https, not %q", "vendor baixa por http ou https, não %q"},
	"vendor http":          {"HTTP %d from %s", "HTTP %d de %s"},
	"vendor too big":       {"the module is over %d bytes", "o módulo passa de %d bytes"},
	"vendor missing":       {"%s is in vendor.lock (%s) but not on disk", "%s está no vendor.lock (%s) mas não em disco"},
	"vendor changed":       {"%s changed since it was pinned (%s@%s)", "%s mudou desde que foi fixado (%s@%s)"},
	"vendor unpinned":      {"%s is not in vendor.lock", "%s não está no vendor.lock"},
	"vendor lock line":     {"%s:%d: expected: name version sha256 file url", "%s:%d: esperado: nome versão sha256 arquivo url"},
	"MODULE":               {"MODULE", "MÓDULO"},
	"VERSION":              {"VERSION", "VERSÃO"},
	"FILE":                 {"FILE", "ARQUIVO"},
	"unknown flag":         {"unknown flag %q; usage: %s", "bandeira desconhecida %q; uso: %s"},
	"bad package name":     {"%q is not a valid package name", "%q não é um nome de pacote válido"},
	"embedded no binary": {
		"this app is package %[1]s, not package main: there is no binary to run here.\nThe host binary runs it: mux.Handle(\"/\", %[1]s.NewApp().Handler())",
		"este app é o pacote %[1]s, não package main: não há binário para rodar aqui.\nQuem roda é o binário hospedeiro: mux.Handle(\"/\", %[1]s.NewApp().Handler())",
	},
	"gen diff":      {"differences (+ generated now, - file on disk):\n", "diferenças (+ gerado agora, - arquivo em disco):\n"},
	"routes header": {"%-22s %-32s %s\n", "%-22s %-32s %s\n"},
	"METHODS":       {"METHODS", "MÉTODOS"},
	"PATTERN":       {"PATTERN", "PADRÃO"},
	"SOURCE":        {"SOURCE", "ORIGEM"},

	// new
	"flag module":     {"Go module path (default: folder name)", "caminho do módulo Go (padrão: nome da pasta)"},
	"flag lang":       {"language of the generated texts: en or pt (default: the CLI language)", "idioma dos textos gerados: en ou pt (padrão: o idioma da CLI)"},
	"flag trilha-dir": {"use a local copy of trilha (adds a replace to go.mod)", "usar uma cópia local do trilha (adiciona replace no go.mod)"},
	"flag no-tidy":    {"do not run go mod tidy", "não rodar go mod tidy"},
	"new usage":       {"usage: trilha new <dir> [--module path] [--lang en|pt]", "uso: trilha new <dir> [--module caminho] [--lang en|pt]"},
	"bad lang":        {"--lang must be en or pt", "--lang deve ser en ou pt"},
	"flag template":   {"shape of the project: blog or app", "formato do projeto: blog ou app"},
	"bad template":    {"--template must be blog or app", "--template deve ser blog ou app"},
	"tidy failed":     {"warning: go mod tidy failed (no network?); run it manually:", "aviso: go mod tidy falhou (sem rede?); rode manualmente:"},
	"project created": {"\n✓ project created in %s\n\n  cd %s\n  trilha dev\n", "\n✓ projeto criado em %s\n\n  cd %s\n  trilha dev\n"},

	// generate
	"flag gen-force":      {"overwrite the file if it already exists", "sobrescrever o arquivo se já existir"},
	"flag gen-dir":        {"folder of the component (default internal/components)", "pasta do componente (padrão internal/components)"},
	"flag gen-methods":    {"one handler per method: GET,POST,PUT,PATCH,DELETE,OPTIONS", "um handler por método: GET,POST,PUT,PATCH,DELETE,OPTIONS"},
	"flag gen-bind":       {"type the body binds to; written in the route's package when the project has none", "tipo em que o corpo é lido; nasce no pacote da rota quando o projeto não tem"},
	"flag gen-form":       {"type the form binds to, with the round trip of errors and the redirect", "tipo em que o formulário é lido, com a ida e volta dos erros e o redirect"},
	"flag gen-bare":       {"page: a whole screen, without the layouts", "página: uma tela inteira, sem os layouts"},
	"dev artifacts":       {"public/ serves development files", "public/ serve arquivos de desenvolvimento"},
	"dev artifacts hint":  {"sources and source maps go out to whoever asks, and into the binary: turn them off in the production build, or accept it knowing they are public", "fontes e source maps saem para quem pedir, e vão no binário: desligue-os no build de produção, ou aceite sabendo que são públicos"},
	"flag gen-layout":     {"layout.go to write when the folder above the page has none", "layout.go a gravar quando a pasta acima da página não tem um"},
	"flag with":           {"recipes to apply at creation, comma-separated (`trilha add` lists them); --with \"\" for none", "receitas a aplicar na criação, separadas por vírgula (o `trilha add` lista); --with \"\" para nenhuma"},
	"with needs":          {"template %q needs recipe %q; adding it automatically\n", "o template %q precisa da receita %q; acrescentando automaticamente\n"},
	"bad recipe":          {"unknown recipe %q; valid recipes: %s", "receita desconhecida %q; receitas válidas: %s"},
	"flag add list":       {"list the recipes and write nothing", "lista as receitas e não escreve nada"},
	"flag add json":       {"with --list, answer JSON", "com --list, responde JSON"},
	"flag add dry":        {"show what would be written and write nothing", "mostra o que seria escrito e não escreve nada"},
	"add see list":        {"run `trilha add` to see what there is", "rode `trilha add` para ver o que existe"},
	"add skipped":         {"already there, kept", "já existe, mantido"},
	"add wired":           {"one line added", "uma linha acrescentada"},
	"add dry":             {"--dry-run: nothing was written", "--dry-run: nada foi escrito"},
	"add doc":             {"Doc:", "Doc:"},
	"billing memory":      {"billing: the provider's secret lives in connections kept in memory", "billing: o segredo do provedor mora em conexões guardadas em memória"},
	"billing memory hint": {"a restart loses the billing-webhook connection and every event is refused from then on; give trilha.NewConnections a Store (a table) in internal/conexoes", "um restart perde a conexão billing-webhook e todo evento passa a ser recusado; dê um Store (uma tabela) ao trilha.NewConnections em internal/conexoes"},
	"billing ok":          {"billing: the provider's secret lives in a persistent connection", "billing: o segredo do provedor mora numa conexão persistente"},
	"add cost":            {"Reading it: `trilha ctx --pack %s` costs ~%d tokens (est.).", "Para ler: `trilha ctx --pack %s` custa ~%d tokens (est.)."},
	"add list cost":       {"~%d tok (est.)", "~%d tok (est.)"},
	"flag crud at":        {"where the screens go, under app/ (default app/<plural of the type>)", "onde as telas vão, dentro de app/ (padrão app/<plural do tipo>)"},
	"flag crud store":     {"the store to write besides the in-memory one: sqlite or postgres, against the `store` recipe", "o store a escrever além do de memória: sqlite ou postgres, contra a receita `store`"},
	"flag crud tenant":    {"scope every read and write to c.Actor().Tenant and require a chosen tenant", "limita toda leitura e escrita a c.Actor().Tenant e exige uma organização escolhida"},
	"flag crud policy":    {"guard the generated folder with this permission module at the administer level", "protege a pasta gerada com este módulo de permissão no nível administrar"},
	"flag crud schema":    {"render the forms compactly with trilha.Schema and ui.SchemaForm", "desenha os formulários de forma compacta com trilha.Schema e ui.SchemaForm"},
	"crud add store":      {"run `trilha add store` first: it owns the dialect, the migrations and the query kit this would be written against", "rode `trilha add store` antes: é dela o dialeto, as migrações e o kit de consulta contra os quais isto seria escrito"},
	"crud exists":         {"a CRUD is what you generate after editing one, so there is no --force: move or delete the file and run again", "um CRUD é o que se gera depois de já ter editado, então não há --force: mova ou apague o arquivo e rode de novo"},
	"generate usage":      {"usage: trilha generate page|route|test <url> | component <Name> | crud <Type> [--at dir] [--store sqlite|postgres] [--tenant] [--policy module] [--schema] [--methods GET,POST] [--bind Type] [--form Type] [--layout file] [--bare] [--force] [--dir path] [--lang en|pt]", "uso: trilha generate page|route|test <url> | component <Nome> | crud <Tipo> [--at dir] [--store sqlite|postgres] [--tenant] [--policy módulo] [--schema] [--methods GET,POST] [--bind Tipo] [--form Tipo] [--layout arquivo] [--bare] [--force] [--dir caminho] [--lang en|pt]"},
	"gen use force":       {"use --force to overwrite it", "use --force para sobrescrever"},
	"gen conflict":        {"a folder answers either a page or a route, never both", "uma pasta responde ou uma página ou uma rota, nunca as duas"},
	"generated route":     {"\n✓ %s answers now; trilha_gen.go is up to date\n", "\n✓ %s já responde; trilha_gen.go está atualizado\n"},

	// dev / build / export
	"flag addr": {"address of the dev server (:3000 opens it to the network)", "endereço do dev server (:3000 abre para a rede)"},
	"dev exposed": {"⚠ the dev server listens on %s, beyond this machine: anyone on this network can open\n  its error pages with source, the route inspector and /_trilha/report.\n  Keep it local with -addr %s.\n",
		"⚠ o dev server escuta em %s, além desta máquina: qualquer um nesta rede abre as\n  páginas de erro com código-fonte, o inspetor de rotas e o /_trilha/report.\n  Para ficar só aqui, use -addr %s.\n"},
	"dev container": {"  Container detected: every interface, so the published port reaches it.\n",
		"  Container detectado: todas as interfaces, para a porta publicada chegar nele.\n"},
	"flag build -o": {"output file (default bin/<folder-name>)", "arquivo de saída (padrão bin/<nome-da-pasta>)"},
	"build failed":  {"go build failed: %w", "go build falhou: %w"},
	"flag out":      {"output folder", "pasta de saída"},
	"flag base":     {"URL prefix of the site (e.g. /trilha on GitHub Pages)", "prefixo de URL do site (ex.: /trilha no GitHub Pages)"},
	"export failed": {"export failed: %w", "exportação falhou: %w"},

	// ui
	"flag force":    {"overwrite locally modified ui.css/ui.js", "sobrescrever ui.css/ui.js modificados localmente"},
	"flag css-only": {"only ui.css (and ui.theme.css if missing)", "só ui.css (e ui.theme.css se faltar)"},
	"flag js-only":  {"only ui.js", "só ui.js"},
	"ui modified":   {"files marked \"modified locally\" were edited, or have no header and may be of an older version; to replace one: trilha ui --force <file>", "os arquivos \"modificado localmente\" foram editados, ou estão sem o cabeçalho e podem ser de uma versão antiga; para trocar um: trilha ui --force <arquivo>"},
	"ui created":    {"created", "criado"},
	"ui updated":    {"updated", "atualizado"},
	"ui kept":       {"kept", "mantido"},
	"ui kept theme": {"kept (your theme)", "mantido (seu tema)"},
	"ui local":      {"modified locally", "modificado localmente"},
	"ui kept own":   {"kept (yours)", "mantido (seu)"},

	// client
	"client needs a doc":          {"give the OpenAPI document: trilha client openapi.json", "informe o documento OpenAPI: trilha client openapi.json"},
	"flag client out":             {"folder of the generated client", "pasta do cliente gerado"},
	"flag client package":         {"package clause of the generated file (default: the folder name)", "cláusula package do arquivo gerado (padrão: o nome da pasta)"},
	"flag client check":           {"fail if the file on disk is out of date", "falha se o arquivo no disco estiver desatualizado"},
	"client fresh":                {"%s is up to date", "%s está em dia"},
	"client stale":                {"%s is out of date; run trilha client again", "%s está desatualizado; rode trilha client de novo"},
	"client done":                 {"%s written, package %s.", "%s gravado, pacote %s."},
	"flag client verbose":         {"list every operation with no response schema", "lista cada operação sem schema de resposta"},
	"flag client fail on untyped": {"exit with an error when an operation has no response schema", "sai com erro quando alguma operação não tem schema de resposta"},
	"client untyped": {
		"  %d/%d operations have no response schema — returned as json.RawMessage.\n  In FastAPI, declare response_model=... so the client can type the answer.",
		"  %d/%d operações sem schema de resposta — devolvidas como json.RawMessage.\n  Na FastAPI, declare response_model=... para o cliente tipar a resposta.",
	},
	"client untyped fail": {
		"%d operations with no response schema (--fail-on-untyped)",
		"%d operações sem schema de resposta (--fail-on-untyped)",
	},
	"client bad scheme":   {"%s:// is not a scheme this reads; give a file or an http(s) URL", "%s:// não é um esquema que dá para ler; informe um arquivo ou uma URL http(s)"},
	"client fetch failed": {"%s answered %d", "%s respondeu %d"},

	// migrate
	"migrate what":         {"say what to migrate: trilha migrate next <next-dir>", "diga o que migrar: trilha migrate next <dir-do-next>"},
	"migrate needs a dir":  {"give the Next.js project directory: trilha migrate next ../web", "informe a pasta do projeto Next.js: trilha migrate next ../web"},
	"flag migrate out":     {"where to write the skeleton", "onde gravar o esqueleto"},
	"flag migrate report":  {"where to write the report", "onde gravar o relatório"},
	"flag migrate dry-run": {"print the report and write nothing", "imprime o relatório e não grava nada"},
	"flag migrate actions": {"print only the Server Actions the screens import, and write nothing", "imprime só as Server Actions que as telas importam, e não grava nada"},
	"flag migrate force":   {"overwrite files that are already there", "sobrescrever arquivos que já existem"},
	"migrate dry":          {"%d files would be written to %s/, plus %s.", "%d arquivos seriam gravados em %s/, mais o %s."},
	"migrate where":        {"skeleton: %s (%d screens)\nreport:   %s", "esqueleto: %s (%d telas)\nrelatório: %s"},
	"migrate done":         {"%d written, %d kept, %d lines in the report with no equivalent here.", "%d gravados, %d mantidos, %d linhas do relatório sem equivalente aqui."},

	// ui describe
	"flag patterns json": {"print the patterns (or the pattern) as JSON", "imprime os padrões (ou o padrão) em JSON"},
	"pattern unknown":    {"no pattern named %q (there are: %s)", "nenhum padrão chamado %q (existem: %s)"},
	"pattern more":       {"trilha ui patterns <name> prints one in full: the components, the data it needs, the accessibility notes and a page.go that compiles.", "trilha ui patterns <nome> imprime um inteiro: os componentes, os dados de que precisa, as notas de acessibilidade e um page.go que compila."},
	"pattern components": {"Components", "Componentes"},
	"pattern data":       {"Data", "Dados"},
	"pattern a11y":       {"Accessibility", "Acessibilidade"},
	"patterns:":          {"patterns:", "padrões:"},
	"flag describe json": {"print the catalogue (or the component) as JSON", "imprime o catálogo (ou o componente) em JSON"},
	"no such component":  {"no ui component named %q", "não há componente ui chamado %q"},
	"did you mean":       {"did you mean: %s", "você quis dizer: %s"},
	"describe hint":      {"%d components. `trilha ui describe <Name>` describes one of them.", "%d componentes. `trilha ui describe <Nome>` descreve um deles."},
	"fields:":            {"fields:", "campos:"},
	"example:":           {"example:", "exemplo:"},
	"see:":               {"see:", "veja:"},

	// agents
	"flag agents":       {"also write AGENTS.md and CLAUDE.md for coding agents", "também gravar AGENTS.md e CLAUDE.md para agentes de código"},
	"flag force agents": {"overwrite a locally modified AGENTS.md or quality skill", "sobrescrever um AGENTS.md ou uma skill de qualidade modificados localmente"},
	"agents modified":   {"AGENTS.md, the quality skill or the pre-commit hook was modified locally; use --force to overwrite", "o AGENTS.md, a skill de qualidade ou o hook de pre-commit foi modificado localmente; use --force para sobrescrever"},

	// openapi
	"flag openapi out":     {`output file ("-" writes to stdout)`, `arquivo de saída ("-" escreve na saída padrão)`},
	"flag openapi title":   {"document title (default: the module name)", "título do documento (padrão: o nome do módulo)"},
	"flag openapi version": {"API version (default: 0.0.0)", "versão da API (padrão: 0.0.0)"},
	"flag openapi server":  {"base URL of the server", "URL base do servidor"},
	"flag openapi check":   {"fail if the file on disk is out of date", "falha se o arquivo no disco estiver desatualizado"},
	"openapi done":         {"✓ %s (%d operations)\n", "✓ %s (%d operações)\n"},
	"openapi fresh":        {"the OpenAPI document is up to date", "o documento OpenAPI está atualizado"},
	"openapi stale":        {"the OpenAPI document is out of date", "o documento OpenAPI está desatualizado"},
	"openapi stale hint":   {"run `trilha openapi`", "rode `trilha openapi`"},

	// audit
	"flag no-vuln":                {"do not run govulncheck (no network)", "não rodar govulncheck (sem rede)"},
	"critical items":              {"%d critical item(s)", "%d item(ns) crítico(s)"},
	"no critical":                 {"\nNo critical items. Review the warnings before publishing.", "\nNenhum item crítico. Revise os avisos antes de publicar."},
	"secret unset":                {"TRILHA_SECRET not set in this environment", "TRILHA_SECRET não definido neste ambiente"},
	"secret unset hint":           {"signed cookies (sessions) do not work in production; generate one with: openssl rand -base64 32", "cookies assinados (sessão) não funcionam em produção; gere com: openssl rand -base64 32"},
	"secret unused":               {"TRILHA_SECRET not set (nothing in this app signs cookies)", "TRILHA_SECRET não definido (nada neste app assina cookie)"},
	"secret unused hint":          {"nothing here calls SetSigned, Signed or trilha/auth; set it when sessions arrive: openssl rand -base64 32", "nada aqui chama SetSigned, Signed ou trilha/auth; defina quando a sessão chegar: openssl rand -base64 32"},
	"secret short":                {"TRILHA_SECRET too short", "TRILHA_SECRET curto demais"},
	"secret short hint":           {"use at least 32 bytes", "use ao menos 32 bytes"},
	"secret ok":                   {"TRILHA_SECRET set", "TRILHA_SECRET definido"},
	"hosts unset":                 {"AllowedHosts not set", "AllowedHosts não definido"},
	"hosts unset hint":            {"list the hosts the app answers for (Config.AllowedHosts or TRILHA_ALLOWED_HOSTS); without it a forged Host header poisons caches and reset links", "liste os hosts que o app atende (Config.AllowedHosts ou TRILHA_ALLOWED_HOSTS); sem isso um cabeçalho Host forjado envenena caches e links de redefinição"},
	"hosts ok":                    {"AllowedHosts set", "AllowedHosts definido"},
	"hosts ok hint":               {"point the container/proxy probe at /_trilha/health/live or /ready (exempt from the list) instead of a route of the app, or send a Host from the list", "aponte a sonda do contêiner/proxy para /_trilha/health/live ou /ready (isentos da lista) em vez de uma rota do app, ou mande um Host da lista"},
	"proxies unset":               {"TRILHA_TRUSTED_PROXIES not set", "TRILHA_TRUSTED_PROXIES não definido"},
	"proxies unset hint":          {"behind a proxy (nginx, load balancer) set the CIDRs so HSTS, client IP and rate limit are right", "atrás de um proxy (nginx, load balancer) defina os CIDRs para HSTS, IP do cliente e rate limit corretos"},
	"proxies ok":                  {"TRILHA_TRUSTED_PROXIES set", "TRILHA_TRUSTED_PROXIES definido"},
	"app invalid":                 {"app/ has invalid conventions", "app/ com convenções inválidas"},
	"csrf open writes":            {"%d write route(s) in route.go without CSRF", "%d rota(s) de escrita em route.go sem CSRF"},
	"csrf open writes hint":       {"a route.go is an API, and an API does not check the token: a form on another site can post to %s. Say the branch is pages with `var Kind = trilha.KindPage` in a kind.go above them, or set Config.CSRFForAPI if the API really is the client", "um route.go é API, e API não confere o token: um formulário de outro site consegue postar em %s. Diga que o ramo é de páginas com `var Kind = trilha.KindPage` num kind.go acima delas, ou ligue Config.CSRFForAPI se a API for mesmo o cliente"},
	"upstream plaintext":          {"upstream target over plain http", "alvo de upstream em http puro"},
	"upstream plaintext hint":     {"the session credential is injected into this request: over http it crosses the network readable by whoever is on the way (%s). Use https, or a target on this machine", "a credencial da sessão é injetada nessa requisição: em http ela atravessa a rede legível para quem estiver no caminho (%s). Use https, ou um alvo nesta máquina"},
	"upstream no credential":      {"upstream without Headers in an app with a login", "upstream sem Headers num app com login"},
	"upstream no credential hint": {"the proxy does not forward the browser's Authorization: without Upstream.Headers reading the session, the API is called anonymously — which is either a forgotten credential or worth a comment saying it is on purpose", "o proxy não repassa o Authorization do navegador: sem Upstream.Headers lendo a sessão, a API é chamada como anônima — o que é uma credencial esquecida ou merece um comentário dizendo que é de propósito"},
	"login no limit":              {"Login without a rate limit", "Login sem limite de taxa"},
	"login no limit hint":         {"a login nobody limits is a password guessing machine with this app's uptime: set Config.RateLimit or TRILHA_RATE_LIMIT", "um login que ninguém limita é uma máquina de adivinhar senha com o uptime deste app: defina Config.RateLimit ou TRILHA_RATE_LIMIT"},
	"tenant gap":                  {"%s is filtered by tenant in %d of %d queries, and not in this one", "%s é filtrada por tenant em %d de %d consultas, e não nesta"},
	"tenant gaps":                 {"queries that may be missing the tenant filter", "consultas que talvez estejam sem o filtro de tenant"},
	"tenant gaps hint":            {"this is a text heuristic and not a verdict: it counts which tables the other queries filter. A query that is right on purpose — a global report, an admin listing — is worth a comment saying so", "isto é uma heurística de texto e não um veredito: ela conta quais tabelas as outras consultas filtram. Consulta que está certa de propósito — relatório global, listagem de admin — merece um comentário dizendo isso"},
	"secret no previous":          {"trilha.Secret in the project and TRILHA_PREVIOUS_SECRET unset", "trilha.Secret no projeto e TRILHA_PREVIOUS_SECRET sem valor"},
	"secret no previous hint":     {"rotating TRILHA_SECRET makes every sealed value unreadable: set the old key as TRILHA_PREVIOUS_SECRET before rotating, keep it until everything has been re-sealed, and only then drop it", "trocar o TRILHA_SECRET torna ilegível tudo o que foi cifrado: ponha a chave antiga em TRILHA_PREVIOUS_SECRET antes de rodar, mantenha até tudo ser re-cifrado, e só então tire"},
	"csp nonce":                   {"E_CSP_NONCE — inline script or style without the nonce", "E_CSP_NONCE — script ou style inline sem o nonce"},
	"csp nonce hint":              {"the Content-Security-Policy refuses it in the browser while every HTML test passes: write it with h.Script(trilha.NonceAttr(c), …) or move it to a file under public/", "a Content-Security-Policy o recusa no navegador enquanto todo teste de HTML passa: escreva com h.Script(trilha.NonceAttr(c), …) ou mova para um arquivo em public/"},
	"iframe by hand":              {"<iframe> written by hand", "<iframe> escrito à mão"},
	"iframe by hand hint":         {"what refuses to be framed is the answer inside it, not this page: serve that file with c.Inline (which says it may be framed by this origin) and draw it with ui.Preview, or the frame stays blank with nothing in the console", "quem recusa ser enquadrado é a resposta lá dentro, não esta página: sirva aquele arquivo com c.Inline (que diz que ele pode ser enquadrado por esta origem) e desenhe com ui.Preview, ou o quadro fica em branco sem nada no console"},
	"live no auth":                {"ui.Live in an app with no session", "ui.Live num app sem sessão"},
	"live no auth hint":           {"the stream stays open and anyone can hold it: guard the route that answers it with auth.Require, or say in the route why it is public", "o stream fica aberto e qualquer um o segura: proteja a rota que responde com auth.Require, ou escreva na rota por que ela é pública"},
	"gen stale":                   {"trilha_gen.go out of date", "trilha_gen.go desatualizado"},
	"gen stale hint":              {"run: trilha gen", "rode: trilha gen"},
	"gen fresh":                   {"trilha_gen.go up to date", "trilha_gen.go atualizado"},
	"islands stale":               {"%s out of date", "%s desatualizado"},
	"islands usage":               {"usage: trilha islands build [--check]", "uso: trilha islands build [--check]"},
	"flag islands check":          {"compile into a temporary folder and fail if public/ differs", "compila numa pasta temporária e falha se public/ for diferente"},
	"islands build stale":         {"%d islands build files out of date; run trilha islands build", "%d arquivos do islands build desatualizados; rode trilha islands build"},
	"islands build fresh":         {"public/ matches what islands/ compiles to", "public/ bate com o que islands/ compila"},
	"islands build done":          {"✓ %d files written to public/\n", "✓ %d arquivos gravados em public/\n"},
	"islands no tsconfig":         {"%s not found: the TypeScript sources of the islands live in islands/, with their tsconfig", "%s não encontrado: as fontes TypeScript das ilhas ficam em islands/, com o tsconfig delas"},
	"islands no tsc":              {"tsc not found: npm install --save-dev typescript, or point TRILHA_TSC at the compiler", "tsc não encontrado: npm install --save-dev typescript, ou aponte TRILHA_TSC para o compilador"},
	"islands build missing":       {"%s: islands build would write it and it is missing", "%s: o islands build gravaria e ele não existe"},
	"islands build differs":       {"%s: differs from what islands/ compiles to", "%s: difere do que islands/ compila"},
	"islands build orphan":        {"%s: generated by islands build, but its source is gone", "%s: gerado pelo islands build, mas a fonte sumiu"},
	"bundle no manager":           {"%s not found: islands/package.json has a build script and needs it", "%s não encontrado: o islands/package.json tem um script build e precisa dele"},
	"bundle no modules":           {"islands/node_modules is missing: run %s install inside islands/", "falta islands/node_modules: rode %s install dentro de islands/"},
	"bundle failed":               {"the build script of islands/package.json failed: %v\n%s", "o script build do islands/package.json falhou: %v\n%s"},
	"bundle empty":                {"the build script wrote no module: it has to write to the folder in %s\n%s", "o script build não gravou módulo nenhum: ele tem de gravar na pasta da variável %s\n%s"},
	"bundle not ours":             {"%s has files and there is no %s: the build replaces that folder whole, so move them away first", "%s tem arquivos e não existe %s: o build troca essa pasta inteira, então tire-os de lá antes"},
	"bundle done":                 {"✓ %d files in %s\n", "✓ %d arquivos em %s\n"},
	"bundle never built":          {"%s is missing: the islands were never built", "falta %s: as ilhas nunca foram construídas"},
	"bundle sources changed":      {"islands/ changed since the bundle was built, or something trilha.sources names did", "islands/ mudou desde que o pacote foi construído, ou algo que o trilha.sources cita"},
	"bundle leaves islands":       {"the build script of islands/package.json leaves islands/, and nothing would notice a change out there: name what it reads in \"trilha\": {\"sources\": [\"../client/src\"]}", "o script build do islands/package.json sai de islands/, e nada notaria uma mudança lá fora: cite o que ele lê em \"trilha\": {\"sources\": [\"../client/src\"]}"},
	"bundle source missing":       {"trilha.sources of islands/package.json: %s does not exist (paths start at islands/)", "trilha.sources do islands/package.json: %s não existe (os caminhos partem de islands/)"},
	"bundle source holds output":  {"trilha.sources of islands/package.json: %s holds the %s the build writes, so it would always be old: name the folders of the source", "trilha.sources do islands/package.json: %s contém o %s que o build grava, e estaria sempre velho: cite as pastas do código"},
	"bundle stranger":             {"%s: not written by the last islands build", "%s: não foi gravado pelo último islands build"},
	"bundle edited":               {"%s: changed after islands build wrote it", "%s: mudou depois que o islands build gravou"},
	"bundle over budget":          {"%s: %d KB compressed, over the %d KB of islands/package.json", "%s: %d KB comprimidos, acima dos %d KB do islands/package.json"},
	"bundle watch ended":          {"the watch script of islands/package.json ended (%v): saving an island changes nothing until trilha dev starts again", "o script watch do islands/package.json terminou (%v): salvar uma ilha não muda nada até o trilha dev começar de novo"},
	"vendor usage":                {"usage: trilha vendor <pkg@version> [--from URL]", "uso: trilha vendor <pacote@versão> [--from URL]"},
	"vendor failed":               {"vendor.lock does not match public/vendor", "vendor.lock não bate com public/vendor"},
	"vendor empty":                {"nothing vendored yet", "nada fixado ainda"},
	"vendor unpinned hint":        {"run trilha vendor <pkg@version> so the file has a version and a sha256 in vendor.lock, or delete it", "rode trilha vendor <pacote@versão> para o arquivo ter versão e sha256 no vendor.lock, ou apague o arquivo"},
	"islands stale hint":          {"the island props changed; run: trilha gen", "as props das ilhas mudaram; rode: trilha gen"},
	"cli skew":                    {"trilha CLI %s, library %s in go.mod", "CLI do trilha %s, biblioteca %s no go.mod"},
	"cli skew hint":               {"generated code may use what the library does not have yet: install the matching CLI or update go.mod", "o código gerado pode usar o que a biblioteca ainda não tem: instale a CLI da mesma versão ou atualize o go.mod"},
	"cli match":                   {"CLI and library at the same version", "CLI e biblioteca na mesma versão"},
	"go unsupported":              {"Go %s unsupported", "Go %s sem suporte"},
	"go unsupported hint":         {"Trilha requires Go 1.22+", "o Trilha exige Go 1.22+"},
	"gitignore missing":           {".gitignore without .trilha/cache/ and bin/", ".gitignore sem .trilha/cache/ e bin/"},
	"gitignore hint":              {"temporary binaries may end up in git", "binários temporários podem ir para o git"},
	"gitignore ok":                {".gitignore covers .trilha/ and bin/", ".gitignore cobre .trilha/ e bin/"},
	"vet problems":                {"go vet found problems", "go vet encontrou problemas"},
	"vet clean":                   {"go vet clean", "go vet limpo"},
	"vuln found":                  {"govulncheck found vulnerabilities", "govulncheck encontrou vulnerabilidades"},
	"vuln not installed":          {"TRILHA_CHECK_VULN asks for the scan and govulncheck is not in the PATH", "a TRILHA_CHECK_VULN pede a varredura e o govulncheck não está no PATH"},
	"vuln did not run":            {"govulncheck did not finish the scan (%v): %s", "o govulncheck não terminou a varredura (%v): %s"},
	"vuln failed":                 {"govulncheck could not run", "govulncheck não pôde rodar"},
	"vuln failed hint":            {"no network? use --no-vuln; ", "sem rede? use --no-vuln; "},
	"vuln clean":                  {"govulncheck found no known vulnerabilities", "govulncheck sem vulnerabilidades conhecidas"},
	// audit: observability and OIDC (specs 014 and 016)
	"obs token short":             {"TRILHA_OBS_TOKEN too short", "TRILHA_OBS_TOKEN curto demais"},
	"obs token short hint":        {"tokens shorter than 32 bytes never authorize; generate one with: openssl rand -hex 32", "tokens com menos de 32 bytes nunca autorizam; gere com: openssl rand -hex 32"},
	"metrics exposed":             {"metrics exposed without a token or a trusted network", "métricas expostas sem token nem rede confiável"},
	"metrics exposed hint":        {"set TRILHA_OBS_TOKEN (32+ bytes) or Observability.Trusted; until then the endpoint answers 401", "defina TRILHA_OBS_TOKEN (32+ bytes) ou Observability.Trusted; sem isso o endereço responde 401"},
	"metrics protected":           {"metrics endpoint protected", "endereço de métricas protegido"},
	"metrics off":                 {"metrics not exposed", "métricas não expostas"},
	"obs open":                    {"observability open to any origin", "observabilidade aberta a qualquer origem"},
	"obs open hint":               {"0.0.0.0/0 in Trusted makes metrics and health details public; restrict it to the collector's CIDR", "0.0.0.0/0 em Trusted deixa métricas e detalhe do health públicos; restrinja ao CIDR do coletor"},
	"island runtime ok":           {"ui.island.js is in public/", "ui.island.js está em public/"},
	"island runtime missing":      {"this project uses c.Island but public/ui.island.js is missing", "este projeto usa c.Island mas falta public/ui.island.js"},
	"island runtime old":          {"public/ui.island.js is of another version of Trilha", "public/ui.island.js é de outra versão da Trilha"},
	"island runtime old hint":     {"it follows the version in go.mod: run `trilha ui` with the CLI of that version", "ele acompanha a versão do go.mod: rode `trilha ui` com a CLI dessa versão"},
	"island runtime no assets":    {"public/ui.island.js does not know c.IslandAssets: island.asset does not exist in the browser", "public/ui.island.js não conhece o c.IslandAssets: o island.asset não existe no navegador"},
	"island runtime own":          {"public/ui.island.js is not the one of this version: edited, or copied without its header", "public/ui.island.js não é o desta versão: editado, ou copiado sem o cabeçalho"},
	"island runtime own hint":     {"if the changes are not yours, `trilha ui --force ui.island.js` puts the kit's in place", "se as mudanças não são suas, `trilha ui --force ui.island.js` põe o do kit no lugar"},
	"ui no file":                  {"%s is not a file of the kit; it has %s", "%s não é um arquivo do kit; ele tem %s"},
	"island runtime unknown":      {"public/ui.island.js was not compared: the Trilha of go.mod is not on this machine", "public/ui.island.js não foi comparado: a Trilha do go.mod não está nesta máquina"},
	"island runtime unknown hint": {"run go mod download, then trilha ui if the version changed", "rode go mod download, e trilha ui se a versão mudou"},
	"island runtime missing hint": {"run `trilha ui` to write the kit files; without it the island shows only its fallback", "rode `trilha ui` para gravar os arquivos do kit; sem ele a ilha mostra só o recuo"},
	"docs index head":             {"Trilha %s — the documentation of this version, embedded in this binary (%s, %d pages).\n`trilha docs <path|slug>` prints a page as Markdown; `trilha docs <words>` searches.", "Trilha %s — a documentação desta versão, embutida neste binário (%s, %d páginas).\n`trilha docs <caminho|slug>` imprime uma página em Markdown; `trilha docs <palavras>` busca."},
	"docs search head":            {"no page is called %q; pages that mention it:", "nenhuma página se chama %q; páginas que falam disso:"},
	"docs none":                   {"no page of this version's documentation matches %q (trilha docs lists them all)", "nenhuma página da documentação desta versão corresponde a %q (trilha docs lista todas)"},
	"docs ambiguous":              {"%q names more than one page; ask for one by its path:%s", "%q nomeia mais de uma página; peça uma pelo caminho:%s"},
	"docs lang":                   {"--lang takes en or pt, not %q", "--lang aceita en ou pt, não %q"},
	"flag mcp write":              {"offer the tool that writes files (generate); off by default", "oferece a ferramenta que grava arquivos (generate); desligada por padrão"},
	"flag mcp from routes":        {"print the tools mcp.FromRoutes would expose for this project's API, and exit", "imprime as ferramentas que mcp.FromRoutes exporia para a API deste projeto, e sai"},
	"flag mcp include":            {"with --from-routes: the route patterns to include, comma-separated (default /api/*)", "com --from-routes: os padrões de rota a incluir, separados por vírgula (padrão /api/*)"},
	"mcp from routes head":        {"tools mcp.FromRoutes would expose (include: %s):", "ferramentas que mcp.FromRoutes exporia (include: %s):"},
	"mcp from routes none":        {"no API route matches", "nenhuma rota de API corresponde"},
	"mcp from routes left out":    {"left out:", "de fora:"},
	"mcp read only":               {"read-only: no tool here writes a file. Start with --write to offer generate.", "somente leitura: nenhuma ferramenta aqui grava arquivo. Use --write para oferecer o generate."},
	"mcp timeout":                 {"the command did not finish within %s", "o comando não terminou em %s"},
	"mcp bad arg":                 {"refused: %s = %q is not a value this tool accepts", "recusado: %s = %q não é um valor que esta ferramenta aceita"},
	"policy ok":                   {"every module of the policy is required by a route", "todo módulo da política é exigido por alguma rota"},
	"policy loose":                {"the policy declares %s and no route requires it", "a política declara %s e nenhuma rota exige"},
	"policy loose hint":           {"add auth.RequirePolicy(Policy, module, level) to the middleware.go of that area, or take the module out of the policy", "ponha auth.RequirePolicy(Policy, módulo, nível) no middleware.go daquela área, ou tire o módulo da política"},
	"policy unit":                 {"%d route(s) guard a module scoped by unit and never check the unit", "%d rota(s) guardam módulo com escopo por unidade e nunca conferem a unidade"},
	"policy unit hint":            {"the folder was entered and every record of it is served the same: call Requirement.In(c, unit) with the unit of the record (%s)", "a pasta foi aberta e todo registro dela é servido igual: chame Requirement.In(c, unidade) com a unidade do registro (%s)"},
	"policy unit ok":              {"every route on a unit-scoped module checks the unit", "toda rota de módulo com escopo por unidade confere a unidade"},
	"time format":                 {"%d date(s) formatted with a layout of their own", "%d data(s) formatada(s) com layout próprio"},
	"time format hint":            {"ui.Date(c, t) writes the date in the app language and zone; a layout in the page ignores Config.TimeZone", "ui.Date(c, t) escreve a data no idioma e no fuso do app; layout na página ignora o Config.TimeZone"},
	"audit anon":                  {"c.Audit is called and no route requires a session", "c.Audit é chamado e nenhuma rota exige sessão"},
	"audit anon hint":             {"the trail would say anonymous did it; guard the route with auth.Require or set the actor with c.SetActor", "a trilha diria que foi anônimo; guarde a rota com auth.Require ou marque o ator com c.SetActor"},
	"upstream no timeout":         {"proxy without Timeout", "proxy sem Timeout"},
	"upstream no timeout hint":    {"Upstream.Timeout is 30 s by default; a slow API then holds 30 s of requests, and the failure arrives as \"our app is down\" — set it to what you are willing to wait", "o Upstream.Timeout é 30 s por padrão; uma API lenta segura 30 s de requisições, e a falha chega como \"nosso app caiu\" — defina o que você está disposto a esperar"},
	"mail unset":                  {"the app sends e-mail and no server is configured", "o app manda e-mail e não há servidor configurado"},
	"mail unset hint":             {"without TRILHA_MAIL_URL, Send answers mail.ErrNotConfigured in production (and writes .eml files into ./mail in dev)", "sem TRILHA_MAIL_URL o Send devolve mail.ErrNotConfigured em produção (e em dev escreve .eml em ./mail)"},
	"mail password env":           {"the mail password is in TRILHA_MAIL_URL", "a senha do e-mail está em TRILHA_MAIL_URL"},
	"mail password env hint":      {"the environment shows in docker inspect and /proc/<pid>/environ; leave the URL without it and set TRILHA_MAIL_PASSWORD_FILE (or TRILHA_MAIL_URL_FILE)", "o ambiente aparece no docker inspect e em /proc/<pid>/environ; deixe a URL sem ela e use TRILHA_MAIL_PASSWORD_FILE (ou TRILHA_MAIL_URL_FILE)"},
	"mail ok":                     {"mail server configured", "servidor de e-mail configurado"},
	"stream open":                 {"%d event stream(s) with nothing above them", "%d fluxo(s) de eventos sem nada acima"},
	"stream open hint":            {"everyone who connects receives everything the route sends; put a middleware.go on the folder (%s)", "todo mundo que conecta recebe tudo o que a rota manda; ponha um middleware.go na pasta (%s)"},
	"audit anonymous":             {"%d route(s) write to the audit trail with nothing above them", "%d rota(s) escrevem na trilha de auditoria sem nada acima"},
	"audit anonymous hint":        {"the record exists and does not say who: guard the folder, or the trail names an anonymous actor (%s)", "o registro existe e não diz quem: guarde a pasta, ou a trilha nomeia um ator anônimo (%s)"},
	"string unbounded":            {"%d string field(s) come from outside with no size limit", "%d campo(s) string vêm de fora sem limite de tamanho"},
	"string unbounded hint":       {"add max= to the validate tag: without it the column is what refuses, in production, with the driver's message (%s)", "acrescente max= na tag validate: sem ele quem recusa é a coluna, em produção, com a mensagem do driver (%s)"},
	"crud no column":              {"has no column in the table, the generator does not map this type:", "ficou sem coluna na tabela, o gerador não mapeia este tipo:"},
	"crud guard helper":           {"%s closes this folder: the generated test opens a session first, with %s", "%s fecha esta pasta: o teste gerado abre uma sessão antes, com %s"},
	"crud guard skip":             {"%s closes this folder and there is no test helper to open a session: the generated test is skipped until you point it at your login", "%s fecha esta pasta e não há ajudante de teste para abrir uma sessão: o teste gerado fica pulado até você apontá-lo para o seu login"},
	"crud skipped":                {"left off the screens, the CRUD does not draw this type yet:", "ficou fora das telas, o CRUD ainda não desenha este tipo:"},
	"crud already":                {"already generated — nothing was written.", "já gerado — nada foi escrito."},
	"crud complete":               {"The screens have every field of the struct.", "As telas têm todos os campos do struct."},
	"crud missing form":           {"is not in the form", "não está no formulário"},
	"crud missing list":           {"is not in the listing", "não está na lista"},
	"crud missing schema":         {"is not in the form schema", "não está no schema do formulário"},
	"crud missing add":            {"add", "acrescente"},
	"no checks":                   {"no readiness check registered", "nenhuma verificação de prontidão registrada"},
	"no checks hint":              {"/_trilha/health/ready always answers 200; register a.Check(\"db\", ...) in app/setup.go", "/_trilha/health/ready sempre responde 200; registre a.Check(\"banco\", ...) em app/setup.go"},
	"checks ok":                   {"readiness checks registered", "verificações de prontidão registradas"},
	"asset immutable":             {"immutable cache on unversioned addresses", "cache imutável em endereços sem versão"},
	"asset immutable hint":        {"StaticCacheControl with immutable freezes the file in the browser; use c.Asset(\"/style.css\") in the layout to put the content hash in the URL", "StaticCacheControl com immutable congela o arquivo no navegador; use c.Asset(\"/style.css\") no layout para pôr o hash do conteúdo na URL"},
	"oidc secret hard":            {"OIDC client secret in the code", "segredo do cliente OIDC no código"},
	"oidc secret hard hint":       {"pass it through an environment variable (os.Getenv); a committed secret must be rotated at the provider", "passe-o por variável de ambiente (os.Getenv); um segredo commitado precisa ser rotacionado no provedor"},
	"oidc secret ok":              {"OIDC client secret outside the code", "segredo do cliente OIDC fora do código"},
	"oidc cleartext":              {"redirect_uri over http:// outside localhost", "redirect_uri em http:// fora de localhost"},
	"oidc cleartext hint":         {"the authorization code travels in that URL; use https:// (Entra ID and Keycloak refuse cleartext in production)", "o código de autorização viaja nessa URL; use https:// (Entra ID e Keycloak recusam cleartext em produção)"},
}
