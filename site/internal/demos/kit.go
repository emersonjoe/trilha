package demos

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"time"

	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/auth"
	"github.com/emersonjoe/trilha/h"
	"github.com/emersonjoe/trilha/task"
	kit "github.com/emersonjoe/trilha/ui"
)

// Demos of the ui kit. The result pane is wrapped in .ui-body.kit so the kit's
// styles apply inside the docs site without touching the rest of the page.
func wrap(n h.Node) h.Node { return h.Div(h.Class("ui-body ui-stack kit"), n) }

// pedidoStatusPT and orderStatusEN back the ui-status demo: a trilha.Enum
// declared once, the same shape an app would use for the status of anything.
var pedidoStatusPT = trilha.Enum{
	{Value: "enviado", Label: "Enviado", Tone: "info"},
	{Value: "entregue", Label: "Entregue", Tone: "success"},
	{Value: "cancelado", Label: "Cancelado", Tone: "danger"},
}

var orderStatusEN = trilha.Enum{
	{Value: "shipped", Label: "Shipped", Tone: "info"},
	{Value: "delivered", Label: "Delivered", Tone: "success"},
	{Value: "cancelled", Label: "Cancelled", Tone: "danger"},
}

// errKitDemo stands in for a real failure in the ui-vazio demo; EmptyError
// only shows it in trilha.Dev, and the demo passes a nil Ctx, so the message
// never reaches the rendered output either way.
var errKitDemo = errors.New("connection refused")

// kitDemoLogoDataURL is a 1x1 transparent PNG, so the ui-preview demo's image
// branch has something real to decode without shipping a binary asset.
const kitDemoLogoDataURL = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

// demoCtx renders build through a real *trilha.Ctx configured for locale —
// the handful of kit components that read Config.Locale (ui.DataTable,
// ui.SearchBox, ui.SearchResults, ui.Date and its neighbors) need a real Ctx
// to say the right word in the right language, not a nil one. It is the same
// trick ui/format_test.go uses to test the formatters in both languages, used
// here to render a demo instead of asserting on one.
func demoCtx(locale string, build func(*trilha.Ctx) h.Node) h.Node {
	cfg := trilha.Config{Locale: locale, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if locale == "pt-BR" {
		cfg.TimeZone = "America/Sao_Paulo"
	}
	a := trilha.New(cfg)
	var out h.Node
	a.Register(trilha.Route{Pattern: "/", Page: func(c *trilha.Ctx) (h.Node, error) {
		out = build(c)
		return h.Div(), nil
	}})
	a.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	return out
}

// demoDoc backs ui-listagem and ui-listagem-vazia: the six rows a repository
// would already have answered, formatted the way the app chose to.
type demoDoc struct{ Name, Kind, Size string }

var demoDocsEN = []demoDoc{
	{"contract-2024.pdf", "PDF", "482 KB"},
	{"invoice-0093.pdf", "PDF", "96 KB"},
	{"logo-final.png", "Image", "128 KB"},
	{"notes.txt", "Text", "4 KB"},
	{"backup.zip", "Archive", "12 MB"},
	{"deck-q3.pptx", "Slides", "3 MB"},
}

var demoDocsPT = []demoDoc{
	{"contract-2024.pdf", "PDF", "482 KB"},
	{"invoice-0093.pdf", "PDF", "96 KB"},
	{"logo-final.png", "Imagem", "128 KB"},
	{"notes.txt", "Texto", "4 KB"},
	{"backup.zip", "Compactado", "12 MB"},
	{"deck-q3.pptx", "Slides", "3 MB"},
}

// classificationNodesEN/PT back ui-arvore: a three-level plan, the shape of
// the example in reference/ui.md's "Trees" section.
var classificationNodesEN = []kit.TreeNode{
	{Value: "100", Label: "100 Administrative", Open: true, Children: []kit.TreeNode{
		{Value: "100.1", Label: "100.1 Budget", Leaf: true},
		{Value: "100.2", Label: "100.2 Personnel", Leaf: true},
	}},
	{Value: "200", Label: "200 Legal", Leaf: true},
}

var classificationNodesPT = []kit.TreeNode{
	{Value: "100", Label: "100 Administrativo", Open: true, Children: []kit.TreeNode{
		{Value: "100.1", Label: "100.1 Orçamento", Leaf: true},
		{Value: "100.2", Label: "100.2 Pessoal", Leaf: true},
	}},
	{Value: "200", Label: "200 Jurídico", Leaf: true},
}

// demoCitiesEN/PT back ui-combobox: proper nouns, so the two lists agree.
var demoCities = []kit.Option{
	{Value: "3550308", Label: "São Paulo"},
	{Value: "3304557", Label: "Rio de Janeiro"},
	{Value: "4106902", Label: "Curitiba"},
}

// demoSearchEN/PT back ui-busca: a trilha.Search over trilha.SearchMemory,
// with a fixed index so the same query always answers the same hits.
var demoSearchEN = trilha.NewSearch(trilha.SearchOpts{Store: trilha.SearchMemory()}).
	Kind("document", trilha.KindOpts{Label: "Documents"}).
	Kind("person", trilha.KindOpts{Label: "People"})

var demoSearchPT = trilha.NewSearch(trilha.SearchOpts{Store: trilha.SearchMemory()}).
	Kind("document", trilha.KindOpts{Label: "Documentos"}).
	Kind("person", trilha.KindOpts{Label: "Pessoas"})

func init() {
	demoSearchEN.Put(nil,
		trilha.Doc{Kind: "document", ID: "1", Title: "Monthly report", Body: "Revenue and expenses for August", URL: "#"},
		trilha.Doc{Kind: "document", ID: "2", Title: "Vacation policy", Body: "How to request time off", URL: "#"},
		trilha.Doc{Kind: "person", ID: "3", Title: "Ana Paula Reis", Body: "Finance team, writes the monthly report", URL: "#"},
	)
	demoSearchPT.Put(nil,
		trilha.Doc{Kind: "document", ID: "1", Title: "Relatório mensal", Body: "Receita e despesas de agosto", URL: "#"},
		trilha.Doc{Kind: "document", ID: "2", Title: "Política de férias", Body: "Como pedir folga", URL: "#"},
		trilha.Doc{Kind: "person", ID: "3", Title: "Ana Paula Reis", Body: "Time financeiro, escreve o relatório mensal", URL: "#"},
	)
}

// demoDataEN/PT and demoWeekly back ui-indicadores: four numbers and a week
// of a fifth, the size of panel a dashboard opens on.
var demoDataEN = []kit.Datum{
	{Label: "Documents", Value: 1204, Text: "1,204"},
	{Label: "Contracts", Value: 340, Text: "340"},
	{Label: "Invoices", Value: 512, Text: "512"},
	{Label: "Reports", Value: 88, Text: "88"},
}

var demoDataPT = []kit.Datum{
	{Label: "Documentos", Value: 1204, Text: "1.204"},
	{Label: "Contratos", Value: 340, Text: "340"},
	{Label: "Faturas", Value: 512, Text: "512"},
	{Label: "Relatórios", Value: 88, Text: "88"},
}

var demoWeekly = []float64{18, 22, 19, 27, 24, 31, 29}

// localeMoment backs ui-locale: a fixed instant, so Date, DateOnly and
// TimeOnly print the same text at every build. Relative is the one value that
// has to be computed close to "now" — it is measured once and read twice, so
// the English and the pt-BR column always land in the same minute.
var localeMoment = time.Date(2026, 9, 8, 15, 4, 0, 0, time.UTC)

// dataTableDemo builds ui-listagem: a working DataTable over ListParams, with
// ordering, a search field and pagination all coming from the URL.
func dataTableDemo(pt bool) h.Node {
	docs, nameLabel, kindLabel, sizeLabel, search, locale := demoDocsEN, "File", "Type", "Size", "Search files", ""
	if pt {
		docs, nameLabel, kindLabel, sizeLabel, search, locale = demoDocsPT, "Arquivo", "Tipo", "Tamanho", "Buscar arquivos", "pt-BR"
	}
	cols := kit.Columns[demoDoc]{
		{Key: "name", Label: nameLabel, Sort: true, Cell: func(d demoDoc) h.Node { return h.Text(d.Name) }},
		{Key: "kind", Label: kindLabel, Cell: func(d demoDoc) h.Node { return h.Text(d.Kind) }},
		{Key: "size", Label: sizeLabel, Sort: true, Num: true, Cell: func(d demoDoc) h.Node { return h.Text(d.Size) }},
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(kit.DataTable(c, cols, docs[:4], kit.ListState{
			Params:  trilha.ListParams{Page: 1, PerPage: 4, Sort: "name", Dir: "asc"},
			Total:   len(docs),
			Search:  search,
			RowHref: func(int) string { return "#" },
		}))
	})
}

// emptyDataTableDemo builds ui-listagem-vazia: the same table with no rows,
// once with no search typed and once with a search that matched nothing —
// the distinction ui.DataTable draws on its own, and the one an app writes by
// hand with ListState.Empty when the kit's own words are not its language.
func emptyDataTableDemo(pt bool) h.Node {
	nameLabel, search, locale := "File", "Search files", ""
	var blank, filtered kit.ListState
	if pt {
		nameLabel, search, locale = "Arquivo", "Buscar arquivos", "pt-BR"
		blank.Empty = kit.Empty(kit.EmptyOpts{Icon: "info", Title: "Nada por aqui ainda"})
		filtered.Empty = kit.Empty(kit.EmptyOpts{
			Icon: "search", Title: "Nenhum resultado para “invoice-9999”",
			Hint:   "Tente outro termo, ou limpe a busca.",
			Action: h.A(h.Href("#"), h.Class("ui-btn ui-btn-outline ui-btn-sm"), h.Text("Limpar a busca")),
		})
	}
	col := kit.Columns[demoDoc]{{Key: "name", Label: nameLabel, Cell: func(d demoDoc) h.Node { return h.Text(d.Name) }}}
	blank.Params, blank.Total, blank.Search = trilha.ListParams{Page: 1, PerPage: 5}, 0, search
	filtered.Params, filtered.Total, filtered.Search = trilha.ListParams{Page: 1, PerPage: 5, Q: "invoice-9999"}, 0, search
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(h.Div(h.Class("ui-stack"),
			kit.DataTable(c, col, nil, blank),
			kit.DataTable(c, col, nil, filtered),
		))
	})
}

// treeDemo builds ui-arvore: the hierarchy as navigation, and the same nodes
// as a TreePicker field.
// recorderDemo renders the capture island. The page of the docs has no
// microphone and no route: what is drawn is the fallback everybody starts
// from — the file field and the button that sends it.
func recorderDemo(pt bool) h.Node {
	locale, action, target := "en", "/api/voice", "answer"
	if pt {
		locale, action, target = "pt-BR", "/api/voz", "resposta"
	}
	return wrap(demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return kit.Recorder(c, kit.RecorderOpts{Action: action, Target: target, MaxSeconds: 60})
	}))
}

func treeDemo(pt bool) h.Node {
	nodes, label := classificationNodesEN, "Classification"
	if pt {
		nodes, label = classificationNodesPT, "Classificação"
	}
	return wrap(h.Div(h.Class("ui-stack"),
		kit.Tree(kit.TreeOpts{Nodes: nodes, Label: label, Current: "100.1"}),
		kit.Field("code", label, kit.TreePicker(kit.TreePickerOpts{
			Name: "code", Value: "100.1", Nodes: nodes, Label: label,
		})),
	))
}

// comboboxDemo builds ui-combobox: a field that searches a short list without
// a round trip.
func comboboxDemo(pt bool) h.Node {
	label, placeholder := "City", "Search a city"
	if pt {
		label, placeholder = "Cidade", "Buscar uma cidade"
	}
	return wrap(kit.Field("city", label, kit.Combobox(kit.ComboboxOpts{
		Name: "city_id", Value: "3550308", Label: "São Paulo",
		Options: demoCities, Placeholder: placeholder,
	})))
}

// searchDemo builds ui-busca: the box and the grouped result of a real
// trilha.Search.Query over the fixed index above.
func searchDemo(pt bool) h.Node {
	s, q, locale := demoSearchEN, "report", ""
	if pt {
		s, q, locale = demoSearchPT, "relatorio", "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		res, _ := s.Query(c, q, trilha.SearchQuery{Limit: 5})
		return wrap(h.Div(h.Class("ui-stack"),
			kit.SearchBox(c, "#", kit.SearchBoxOpts{Value: q}),
			kit.SearchResults(c, res, kit.SearchResultsOpts{}),
		))
	})
}

// localeComparison builds ui-locale: the eight formatters rendered once with
// Config.Locale in English and once in pt-BR, side by side in one table — the
// screen is the same regardless of which site locale it is embedded in,
// because the contrast is the point.
func localeComparison(pt bool) h.Node {
	now := time.Now().Add(-3 * time.Minute)
	sample := func(locale string) []h.Node {
		var out []h.Node
		demoCtx(locale, func(c *trilha.Ctx) h.Node {
			out = []h.Node{
				kit.Date(c, localeMoment),
				kit.Date(c, localeMoment, kit.DateOnly()),
				kit.Date(c, localeMoment, kit.TimeOnly()),
				kit.Date(c, now, kit.Relative()),
				kit.Bytes(c, 1_400_000),
				kit.Duration(c, 2*time.Hour+5*time.Minute),
				kit.Number(c, 12345),
				kit.Number(c, 12345.678, kit.Decimals(2)),
			}
			return h.Div()
		})
		return out
	}
	en, br := sample(""), sample("pt-BR")
	labels := []string{"Date", "Date only", "Time only", "Relative", "Bytes", "Duration", "Number", "Number, 2 decimals"}
	if pt {
		labels = []string{"Data", "Somente a data", "Somente a hora", "Relativo", "Bytes", "Duração", "Número", "Número, 2 casas"}
	}
	rows := make([]h.Node, len(labels))
	for i, l := range labels {
		rows[i] = h.Tr(h.Th(h.Attr("scope", "row"), h.Text(l)), h.Td(en[i]), h.Td(br[i]))
	}
	return wrap(kit.Table(
		h.Thead(h.Tr(h.Th(h.Text("Config.Locale")), h.Th(h.Text("en")), h.Th(h.Text("pt-BR")))),
		h.Tbody(rows...),
	))
}

// chartsDemo builds ui-indicadores: four cards, none of them a charting
// library — a Stat with a Sparkline, Bars, a Donut, and a Stat with a titled
// Sparkline.
func chartsDemo(pt bool) h.Node {
	data := demoDataEN
	openLabel, hint, avgLabel, avgValue, byType, share, response := "Open", "+38 this week", "Avg. response", "2 h 5 min", "Documents by type", "Share of the month", "Response time, 7 days"
	if pt {
		data = demoDataPT
		openLabel, hint, avgLabel, avgValue, byType, share, response = "Aberto", "+38 nesta semana", "Resposta média", "2 h 5 min", "Documentos por tipo", "Parte do mês", "Tempo de resposta, 7 dias"
	}
	return wrap(kit.Grid(
		kit.Card(kit.CardContent(kit.Stat(openLabel, data[0].Text, kit.StatHint(hint)), kit.Sparkline(demoWeekly, kit.SparkOpts{}))),
		kit.Card(kit.CardHeader(kit.CardTitle(byType)), kit.CardContent(kit.Bars(data, kit.ChartTitle(byType)))),
		kit.Card(kit.CardHeader(kit.CardTitle(share)), kit.CardContent(kit.Donut(data, kit.ChartTitle(share)))),
		kit.Card(kit.CardContent(kit.Stat(avgLabel, avgValue), kit.SparklineTitle(demoWeekly, kit.SparkOpts{Width: 160}, kit.ChartTitle(response)))),
	))
}

// liveDemo builds ui-ao-vivo: the real data-trilha-poll and data-trilha-on
// attributes of a cell that refreshes itself, over src="#" — there is no
// fragment route behind the demo card to answer them, and the docs site does
// not load ui.live.js on this page (LiveScript is a choice the app that has a
// tree makes), so the attributes sit inert instead of asking a real page for
// something that is not there. The number itself is frozen for the same
// reason ui-atraso's placeholder (spec 139) is: nothing here is going to move
// on a published page.
func liveDemo(pt bool) h.Node {
	label, hint, event := "Jobs in queue", "updated 6s ago", "queue:changed"
	if pt {
		label, hint, event = "Tarefas na fila", "atualizado há 6 s", "fila:mudou"
	}
	return wrap(h.Div(h.ID("kit-fila"), kit.Poll("6s", "#"), kit.On(event, "#"),
		kit.Stat(label, "3", kit.StatHint(hint))))
}

// demoRefDate is the fixed "now" the pattern-screen demos compute against, so
// an absolute date or a deadline bucket reads the same on every build instead
// of drifting with the day the site happens to be generated.
var demoRefDate = time.Date(2024, time.March, 4, 9, 30, 0, 0, time.UTC)

// auditDemo builds ui-auditoria: trilha add audit's own screen, over two rows
// that show the shape ui.AuditTable is for — a person, and a key acting as
// itself.
func auditDemo(pt bool) h.Node {
	action1, action2, target, subject := "updated", "revoked", "invoice/2024-093", "svc-billing"
	if pt {
		action1, action2 = "atualizou", "revogou"
	}
	records := []trilha.AuditRecord{
		{At: demoRefDate, Action: action1, Target: target, Actor: trilha.Actor{Name: "Ana Souza"}, IP: "203.0.113.9"},
		{At: demoRefDate.Add(-40 * time.Minute), Action: action2, Target: "api-key/ak_92f", Actor: trilha.Actor{Subject: subject, Via: "api_key"}},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(kit.AuditTable(c, records, kit.AuditOpts{
			Total: len(records), Actions: []string{action1, action2}, Export: "#",
		}))
	})
}

// apiKeysDemo builds ui-chaves-api: the card that shows a freshly issued key
// once, and the list underneath it — the two `trilha add api-keys` writes.
func apiKeysDemo(pt bool) h.Node {
	name1, name2 := "Documents integration", "Nightly export"
	if pt {
		name1, name2 = "Integração de documentos", "Exportação noturna"
	}
	rows := []kit.APIKeyRow{
		{ID: "1", Handle: "docs-integration", Name: name1, Scopes: []string{"docs:read", "docs:write"},
			Created: demoRefDate.AddDate(0, -1, 0), LastUsed: demoRefDate.Add(-2 * time.Hour)},
		{ID: "2", Handle: "nightly-export", Name: name2, Scopes: []string{"docs:read"},
			Created: demoRefDate.AddDate(0, 0, -9), Revoked: true},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(h.Div(h.Class("ui-stack"),
			kit.SecretOnce(c, "ak_live_9f2c3d4e5b6a7c8d9e0f1a2b3c4d5e6f"),
			kit.APIKeysTable(c, rows, kit.APIKeysOpts{Revoke: "#"}),
		))
	})
}

// apiUsageDemo builds ui-uso-api: the calls column's own screen, one panel
// with the total, the shape by day and the busiest routes.
func apiUsageDemo(pt bool) h.Node {
	days := make([]kit.APIUsageDay, 7)
	for i := range days {
		days[i] = kit.APIUsageDay{Day: demoRefDate.AddDate(0, 0, -6+i), Count: 220 + i*30, Errors: i % 3}
	}
	data := kit.APIUsageData{
		Total: 1842, Errors: 6, Last: demoRefDate, Days: days,
		Routes: []kit.APIUsageRoute{
			{Method: "GET", Route: "/documents/{id}", Count: 1210, Errors: 2, Last: demoRefDate},
			{Method: "POST", Route: "/documents", Count: 632, Errors: 4, Last: demoRefDate},
		},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(kit.APIUsage(c, data, kit.APIUsageOpts{Days: 30}))
	})
}

// policyGridDemo builds ui-permissoes: the matrix trilha add permissions
// writes, over the same three roles and three modules the auth chapter's own
// example declares.
func policyGridDemo(pt bool) h.Node {
	p := auth.Policy{
		Modules: []string{"docs", "processes", "hr"},
		Levels:  auth.Levels{"view", "edit", "manage"},
		Roles: map[string]auth.Grants{
			"admin":   auth.All("manage"),
			"analyst": {"docs": "edit", "processes": "view"},
			"reader":  auth.All("view"),
		},
	}
	labels := map[string]string{"docs": "Documents"}
	// The second half of a cell: how far the grant reaches inside the
	// organisation. The analyst holds documents in their own unit, which is
	// what makes the column worth drawing here.
	scopes := map[string]string{}
	if pt {
		p = auth.Policy{
			Modules: []string{"docs", "processos", "rh"},
			Levels:  auth.Levels{"ver", "editar", "administrar"},
			Roles: map[string]auth.Grants{
				"admin":    auth.All("administrar"),
				"analista": {"docs": auth.Grant("editar", auth.ScopeUnit), "processos": "ver"},
				"leitor":   auth.All("ver"),
			},
		}
		labels = map[string]string{"docs": "Documentos"}
		scopes = map[string]string{"": "organização", "unit": "unidade", "tree": "unidade e abaixo"}
	} else {
		p.Roles["analyst"] = auth.Grants{"docs": auth.Grant("edit", auth.ScopeUnit), "processes": "view"}
	}
	return wrap(kit.PolicyGrid(p, kit.PolicyGridOpts{Action: "#", Labels: labels, ScopeLabels: scopes}))
}

// demoAssistantEN/PT are the settings section the app.md chapter's own
// example declares — two structs and not one, because label and help are
// tags, read once and never translated at request time.
type demoAssistantEN struct {
	Model       string  `json:"model" form:"model" validate:"required,max=60" label:"Model" help:"the name the provider knows"`
	Temperature float64 `json:"temperature" form:"temperature" validate:"min=0,max=2" label:"Temperature"`
	Tools       bool    `json:"tools" form:"tools" label:"Let it use the tools"`
}

type demoAssistantPT struct {
	Modelo      string  `json:"modelo" form:"modelo" validate:"required,max=60" label:"Modelo" help:"o nome que o provedor conhece"`
	Temperatura float64 `json:"temperatura" form:"temperatura" validate:"min=0,max=2" label:"Temperatura"`
	Ferramentas bool    `json:"ferramentas" form:"ferramentas" label:"Deixar usar as ferramentas"`
}

var demoSettingsEN = trilha.NewSettings("assistant", demoAssistantEN{Temperature: 0.7, Tools: true})
var demoSettingsPT = trilha.NewSettings("assistente", demoAssistantPT{Temperatura: 0.7, Ferramentas: true})

// settingsFormDemo builds ui-configuracoes: the section trilha add settings
// writes, drawn straight from the struct that declares it.
func settingsFormDemo(pt bool) h.Node {
	locale := ""
	if pt {
		locale = "pt-BR"
		return demoCtx(locale, func(c *trilha.Ctx) h.Node { return wrap(kit.SettingsForm(c, demoSettingsPT, nil)) })
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node { return wrap(kit.SettingsForm(c, demoSettingsEN, nil)) })
}

// inboxDemo builds ui-aprovacoes: the queue trilha add approvals writes, one
// row waiting and one already decided.
func inboxDemo(pt bool) h.Node {
	subject1, subject2, kind1, kind2 := "Contract renewal — Acme", "Expense report — March", "contract", "expense"
	if pt {
		subject1, subject2, kind1, kind2 = "Renovação de contrato — Acme", "Relatório de despesas — Março", "contrato", "despesa"
	}
	rows := []kit.InboxRow{
		{ID: "1", Kind: kind1, Subject: subject1, State: "pending", Due: demoRefDate.AddDate(0, 0, 3)},
		{ID: "2", Kind: kind2, Subject: subject2, State: "approved", Due: demoRefDate.AddDate(0, 0, -2), By: "Ana Souza"},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(h.Div(h.Class("ui-stack"),
			kit.Inbox(c, rows, kit.InboxOpts{Decide: "#"}),
			kit.InboxBadge(1),
		))
	})
}

// deadlineDemo builds ui-prazos: the cards, the list and the badge of a
// trilha.Deadlines summary — no recipe writes this one, it is the runtime
// primitive used straight from an app's own page.
func deadlineDemo(pt bool) h.Node {
	title1, title2, kind1, kind2 := "SSL certificate — api.example.com", "Vendor contract — Acme", "certificate", "contract"
	if pt {
		title1, title2, kind1, kind2 = "Certificado SSL — api.example.com", "Contrato de fornecedor — Acme", "certificado", "contrato"
	}
	items := []trilha.Deadline{
		{Title: title1, Kind: kind1, Due: demoRefDate.AddDate(0, 0, -2), URL: "#"},
		{Title: title2, Kind: kind2, Due: demoRefDate.AddDate(0, 0, 5), URL: "#"},
		{Title: title2, Kind: kind2, Due: demoRefDate.AddDate(0, 0, 20), URL: "#"},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		summary := trilha.Deadlines(items, trilha.DeadlineOpts{Now: demoRefDate})
		return wrap(h.Div(h.Class("ui-stack"),
			kit.DeadlineCards(c, summary),
			kit.DeadlineList(c, items, kit.DeadlineListOpts{Limit: 10}),
			kit.DeadlineBadge(c, summary.Overdue),
		))
	})
}

// versionListDemo builds ui-versoes: the history over trilha.Versioned[T],
// with ui.Changed working out the one field that actually moved between two
// versions — no recipe writes this one either.
func versionListDemo(pt bool) h.Node {
	by, note, titleKey, bodyKey := "Ana Souza", "first draft", "Title", "Body"
	if pt {
		note, titleKey, bodyKey = "primeiro rascunho", "Título", "Corpo"
	}
	changed := kit.Changed(
		map[string]string{titleKey: "SLA — Enterprise", bodyKey: "v1"},
		map[string]string{titleKey: "SLA — Enterprise (revised)", bodyKey: "v1"},
	)
	rows := []kit.VersionRow{
		{N: 3, By: by, At: demoRefDate, Published: true, Changed: changed},
		{N: 2, By: by, At: demoRefDate.AddDate(0, 0, -6), Note: note},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(kit.VersionList(c, rows, kit.VersionOpts{Restore: "#", Publish: "#"}))
	})
}

// taskDemo builds ui-tarefas: the two screens trilha add tasks writes, seeded
// straight into a task.Memory() store so the page shows a real running task,
// a finished one and a failed one without a worker goroutine racing the test
// that renders it.
func taskDemo(pt bool) h.Node {
	step, failure := "Classify", "the OCR could not read page 3"
	if pt {
		step, failure = "Classificar", "o OCR não leu a página 3"
	}
	store := task.Memory()
	ctx := context.Background()
	store.Save(ctx, task.Task{ID: "t-1", Name: "ocr", Key: "doc-93", State: task.Running,
		Step: step, N: 2, Of: 4, Queued: demoRefDate, Started: demoRefDate, By: "ana"})
	store.Save(ctx, task.Task{ID: "t-2", Name: "export", Key: "batch-12", State: task.Done,
		Queued: demoRefDate.Add(-time.Hour), Started: demoRefDate.Add(-time.Hour), Ended: demoRefDate.Add(-50 * time.Minute), By: "ana"})
	store.Save(ctx, task.Task{ID: "t-3", Name: "ocr", Key: "doc-77", State: task.Failed, Err: failure,
		Queued: demoRefDate.Add(-2 * time.Hour), Started: demoRefDate.Add(-2 * time.Hour), Ended: demoRefDate.Add(-118 * time.Minute), By: "ana"})
	list, _ := store.List(ctx, task.ListParams{})
	tasks := task.New(task.Options{Store: store})
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(h.Div(h.Class("ui-stack"),
			kit.TaskProgress(c, tasks, "t-1"),
			kit.TaskTable(c, list, kit.TaskTableOpts{Retry: "#"}),
		))
	})
}

// webhooksDemo builds ui-webhooks: the panel trilha add webhooks writes, one
// active subscription and one revoked one — the revoked row is what draws
// the Reactivate button — and two deliveries, one that worked, one the
// partner rejected.
func webhooksDemo(pt bool) h.Node {
	label, oldLabel, event1, event2 := "Billing sync", "Old CRM", "order.paid", "order.refunded"
	if pt {
		label, oldLabel = "Sincronização de faturamento", "CRM antigo"
	}
	subs := []kit.WebhookRow{
		{ID: "1", Label: label, URL: "https://billing.example.com/hooks/trilha", Events: []string{event1, event2}, Created: demoRefDate.AddDate(0, -1, 0)},
		{ID: "2", Label: oldLabel, URL: "https://old-crm.example.com/hooks", Events: []string{event1}, Created: demoRefDate.AddDate(0, -6, 0), Revoked: true},
	}
	deliveries := []kit.DeliveryRow{
		{ID: "d1", Event: event1, State: "delivered", Attempt: 1, Status: 200, When: demoRefDate.Add(-3 * time.Hour)},
		{ID: "d2", Event: event2, State: "failed", Attempt: 3, Status: 422,
			Response: "{\"error\":\"unknown field amount_cents\"}", When: demoRefDate.Add(-2 * time.Hour), Next: demoRefDate.Add(2 * time.Hour)},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(kit.WebhooksPanel(c, subs, deliveries, kit.WebhooksOpts{Action: "#", Events: []string{event1, event2}}))
	})
}

// connectionsDemo builds ui-conexoes: the list and the form trilha add
// connections writes — two kinds, one that tested fine and one that did not.
// The form's own secret field is ui.SecretField, drawn by ConnectionsPanel
// itself and never carrying the secret in the HTML.
func connectionsDemo(pt bool) h.Node {
	apiLabel, mcpLabel, billing, docs := "API", "MCP server", "Billing API", "Docs MCP"
	if pt {
		mcpLabel, billing, docs = "Servidor MCP", "API de faturamento", "MCP de documentos"
	}
	store := trilha.ConnectionMemory()
	ctx := context.Background()
	store.Save(ctx, trilha.Connection{ID: "1", Kind: "api", Name: billing, URL: "https://billing.example.com", Auth: "bearer",
		Secret: trilha.Secret("tok-abc123"), LastTest: &trilha.ConnectionTest{At: demoRefDate, OK: true}})
	store.Save(ctx, trilha.Connection{ID: "2", Kind: "mcp", Name: docs, URL: "https://docs.example.com/mcp", Auth: "none",
		LastTest: &trilha.ConnectionTest{At: demoRefDate, OK: false, Message: "timeout"}})
	x := trilha.NewConnections(trilha.ConnectionsOpts{
		Store: store,
		Kinds: []trilha.ConnectionKind{{Key: "api", Label: apiLabel}, {Key: "mcp", Label: mcpLabel}},
	})
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		return wrap(kit.ConnectionsPanel(c, x, kit.ConnectionsOpts{Path: "#"}))
	})
}

// flashesCSVDemo builds ui-avisos-csv: the toast a save leaves for the next
// request and the per-cell table an import leaves on the spot — two screens
// with no recipe of their own, shown together because that is how a CSV
// import actually answers: a flash for the summary, the table for what to
// fix.
func flashesCSVDemo(pt bool) h.Node {
	title := "3 rows imported, 2 rejected"
	msg1, msg2, warn := "not a valid date", `"canceled" is not a known status`, `column "notes" is not used`
	if pt {
		title = "3 linhas importadas, 2 rejeitadas"
		msg1, msg2, warn = "não é uma data válida", `"cancelado" não é um status conhecido`, `coluna "notas" não é usada`
	}
	res := trilha.CSVResult{
		Rows: 5,
		Errors: []trilha.CSVError{
			{Line: 4, Column: "due_date", Message: msg1},
			{Line: 9, Column: "status", Message: msg2},
		},
		Warnings: []string{warn},
	}
	locale := ""
	if pt {
		locale = "pt-BR"
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		c.Flash(kit.FlashSuccess, title)
		return wrap(h.Div(h.Class("ui-stack"),
			kit.Flashes(c),
			kit.CSVErrors(c, res),
		))
	})
}

// publicLookupDemo builds public-lookup: the screen `trilha add public-lookup`
// writes, in its two states side by side — the form somebody types a protocol
// number into, and the timeline that comes back.
//
// The dates are ui.Date with ui.Relative, off a fixed reference, so what the
// demo shows is the thing the recipe renders and not a drawing of it. Nothing
// here is posted anywhere: the form's action is "#", because the interesting
// part of this pattern is the refusal, and a refusal is not something a page
// on a documentation site can honestly perform.
func publicLookupDemo(pt bool) h.Node {
	title, desc := "Track your request", "Type the protocol number and the code you were given. No account, no password."
	code, codeHelp := "Protocol number", "It is on your receipt, with or without the hyphens."
	factor, factorHelp := "Confirmation code", "The four digits sent to you when the request was opened."
	submit, protocol := "Look it up", "Protocol 2026000104."
	caseTitle := "Request 2026-0001"
	steps := []string{"Received", "Under review", "Answered"}
	texts := []string{"The request joined the queue.", "An analyst has it.", "The answer is on its way to you."}
	locale := ""
	if pt {
		locale = "pt-BR"
		title, desc = "Acompanhe seu pedido", "Digite o número do protocolo e o código que você recebeu. Sem conta, sem senha."
		code, codeHelp = "Número do protocolo", "Está no seu comprovante, com ou sem os hífens."
		factor, factorHelp = "Código de confirmação", "Os quatro dígitos enviados a você quando o pedido foi aberto."
		submit, protocol = "Consultar", "Protocolo 2026000104."
		caseTitle = "Pedido 2026-0001"
		steps = []string{"Recebido", "Em análise", "Respondido"}
		texts = []string{"O pedido entrou na fila.", "Um analista está com ele.", "A resposta está a caminho."}
	}
	return demoCtx(locale, func(c *trilha.Ctx) h.Node {
		passos := make([]kit.Step, 0, len(steps))
		detalhes := []h.Node{h.Class("ui-stack")}
		for i, s := range steps {
			passos = append(passos, kit.Step{Label: s})
			detalhes = append(detalhes, h.Li(
				h.Strong(h.Text(s)), h.Text(" "),
				kit.Date(c, demoRefDate.Add(-time.Duration(len(steps)-i)*24*time.Hour), kit.Relative()),
				h.P(h.Text(texts[i])),
			))
		}
		return wrap(h.Div(h.Class("ui-stack"),
			kit.Card(kit.CardContent(
				h.Form(h.Method("post"), h.Action("#"), h.Class("ui-stack"),
					h.H3(h.Class("ui-card-title"), h.Text(title)),
					kit.Muted(h.Text(desc)),
					kit.Field("demo-codigo", code,
						kit.Input(h.ID("demo-codigo"), h.Name("codigo"), h.Type("text"),
							h.Inputmode("numeric"), h.Autocomplete("off"),
							h.Aria("describedby", "demo-codigo-help")),
						kit.Help(codeHelp)),
					kit.Field("demo-fator", factor,
						kit.Input(h.ID("demo-fator"), h.Name("fator"), h.Type("text"),
							h.Inputmode("numeric"), h.Autocomplete("off"),
							h.Aria("describedby", "demo-fator-help")),
						kit.Help(factorHelp)),
					h.Div(kit.Submit(h.Text(submit))),
				),
			)),
			kit.Card(kit.CardContent(
				kit.CardTitle(caseTitle),
				kit.Muted(h.Text(protocol)),
				kit.Steps(passos, len(passos)),
				h.Ol(detalhes...),
			)),
		))
	})
}

func init() {
	// ---- pt ----
	add("pt", Demo{
		Name:  "ui-botoes",
		Title: "Botões: variantes e tamanhos são atributos",
		Source: `ui.Row(
	ui.Button(h.Text("Salvar")),
	ui.Button(ui.Secondary(), h.Text("Rascunho")),
	ui.Button(ui.Outline(), h.Text("Cancelar")),
	ui.Button(ui.Ghost(), ui.Icon("settings")),
	ui.Button(ui.Destructive(), ui.Sm(), ui.Icon("trash"), h.Text("Apagar")),
	ui.Badge(h.Text("novo")),
	ui.Badge(ui.Outline(), h.Text("beta")),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Button(h.Text("Salvar")),
				kit.Button(kit.Secondary(), h.Text("Rascunho")),
				kit.Button(kit.Outline(), h.Text("Cancelar")),
				kit.Button(kit.Ghost(), kit.Icon("settings")),
				kit.Button(kit.Destructive(), kit.Sm(), kit.Icon("trash"), h.Text("Apagar")),
				kit.Badge(h.Text("novo")),
				kit.Badge(kit.Outline(), h.Text("beta")),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-formulario",
		Title: "Campos condicionais sem escrever JavaScript",
		Source: `h.Form(h.Class("ui-stack"),
	ui.Field("tipo", "Tipo de pessoa",
		ui.Select(h.ID("tipo"), h.Name("tipo"),
			h.Option(h.Value("pf"), h.Text("Física")),
			h.Option(h.Value("pj"), h.Text("Jurídica")))),
	ui.Field("cpf", "CPF", ui.Input(h.ID("cpf"), h.Name("cpf")),
		ui.With(ui.ShowWhen("tipo", "pf"))),
	ui.Field("cnpj", "CNPJ", ui.Input(h.ID("cnpj"), h.Name("cnpj")),
		ui.Help("14 dígitos"), ui.With(ui.ShowWhen("tipo", "pj"))),
	ui.CheckRow(ui.Switch(h.ID("nf"), h.Name("nf")), "Emitir nota fiscal", "nf"),
	ui.Field("email", "E-mail para a nota", ui.Input(h.ID("email"), h.Type("email")),
		ui.With(ui.ShowWhen("nf"))),
)`,
		Node: func() h.Node {
			return wrap(h.Form(h.Class("ui-stack"),
				kit.Field("tipo", "Tipo de pessoa",
					kit.Select(h.ID("tipo"), h.Name("tipo"),
						h.Option(h.Value("pf"), h.Text("Física")),
						h.Option(h.Value("pj"), h.Text("Jurídica")))),
				kit.Field("cpf", "CPF", kit.Input(h.ID("cpf"), h.Name("cpf")),
					kit.With(kit.ShowWhen("tipo", "pf"))),
				kit.Field("cnpj", "CNPJ", kit.Input(h.ID("cnpj"), h.Name("cnpj")),
					kit.Help("14 dígitos"), kit.With(kit.ShowWhen("tipo", "pj"))),
				kit.CheckRow(kit.Switch(h.ID("nf"), h.Name("nf")), "Emitir nota fiscal", "nf"),
				kit.Field("email", "E-mail para a nota", kit.Input(h.ID("email"), h.Type("email")),
					kit.With(kit.ShowWhen("nf"))),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-confirmar",
		Title: "Perguntar antes de destruir, no próprio formulário",
		Source: `h.Form(h.Method("post"), h.Action("/blog/"+p.Slug), trilha.CSRFInput(c),
	ui.Confirm("Apagar este post?", "Não dá para desfazer."),
	h.Data("ui-confirm-cancel", "Cancelar"),
	ui.Submit(ui.Destructive(), h.Text("Apagar")),
)`,
		Node: func() h.Node {
			return wrap(h.Form(h.Method("get"), h.Action("#"),
				h.Input(h.Type("hidden"), h.Name("_csrf"), h.Value("token-gerado-por-requisicao")),
				kit.Confirm("Apagar este post?", "Não dá para desfazer."),
				h.Data("ui-confirm-cancel", "Cancelar"),
				kit.Submit(kit.Destructive(), h.Text("Apagar")),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-card",
		Title: "Card, abas e progresso",
		Source: `ui.Card(
	ui.CardHeader(ui.CardTitle("Meta do mês"), ui.CardDescription("7 de 10 posts")),
	ui.CardContent(
		ui.Progress(7, 10),
		ui.Tabs("meta",
			ui.Tab{Label: "Resumo", Content: h.P(h.Text("Faltam 3."))},
			ui.Tab{Label: "Detalhes", Content: h.P(h.Text("Abas com teclado e ARIA."))},
		),
	),
	ui.CardFooter(ui.Button(ui.Sm(), h.Text("Publicar"))),
)`,
		Node: func() h.Node {
			return wrap(kit.Card(
				kit.CardHeader(kit.CardTitle("Meta do mês"), kit.CardDescription("7 de 10 posts")),
				kit.CardContent(
					kit.Progress(7, 10),
					kit.Tabs("meta",
						kit.Tab{Label: "Resumo", Content: h.P(h.Text("Faltam 3."))},
						kit.Tab{Label: "Detalhes", Content: h.P(h.Text("Abas com teclado e ARIA."))},
					),
				),
				kit.CardFooter(kit.Button(kit.Sm(), h.Text("Publicar"))),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-dialogo",
		Title: "Diálogo nativo e aviso que some sozinho",
		Source: `ui.Row(
	ui.DialogTrigger("confirma", ui.Outline(), h.Text("Abrir diálogo")),
	ui.Dialog("confirma", "Publicar agora?",
		ui.DialogDescription("O post fica visível para todos."),
		ui.DialogFooter(ui.DialogClose(ui.Ghost(), h.Text("Depois")), ui.DialogClose(h.Text("Publicar")))),
	ui.Button(ui.Secondary(), h.Data("ui-toast", "Salvo!"), h.Text("Mostrar aviso")),
)
// data-ui-toast mostra um aviso ao clicar; do servidor, após um POST,
// renderize ui.Toast("success", "Salvo!", 4000) dentro de ui.Toaster().`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.DialogTrigger("confirma", kit.Outline(), h.Text("Abrir diálogo")),
				kit.Dialog("confirma", "Publicar agora?",
					kit.DialogDescription("O post fica visível para todos."),
					kit.DialogFooter(kit.DialogClose(kit.Ghost(), h.Text("Depois")), kit.DialogClose(h.Text("Publicar")))),
				kit.Button(kit.Secondary(), h.Data("ui-toast", "Salvo!"), h.Text("Mostrar aviso")),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-formulario-assincrono",
		Title: "Erro assíncrono permanece dentro do diálogo",
		Source: `ui.DialogTrigger("perfil-assincrono", ui.Outline(), h.Text("Editar perfil"))
ui.Dialog("perfil-assincrono", "Editar perfil",
	h.Form(h.Method("post"), h.Class("ui-stack"),
		ui.FormError(),
		ui.Field("email-assincrono", "E-mail",
			ui.Input(h.ID("email-assincrono"), h.Name("email"), h.Type("email"))),
		ui.DialogFooter(ui.DialogClose(ui.Ghost(), h.Text("Cancelar")), ui.Submit(h.Text("Salvar"))),
	),
)`,
		Node: func() h.Node {
			return wrap(h.Div(
				kit.DialogTrigger("perfil-assincrono", kit.Outline(), h.Text("Editar perfil")),
				kit.Dialog("perfil-assincrono", "Editar perfil",
					kit.DialogDescription("A demonstração simula uma resposta remota inválida."),
					h.Form(h.Method("get"), h.Action("#"), h.Class("ui-stack"), h.Data("demo", "async-error"),
						kit.FormError(),
						kit.Field("email-assincrono", "E-mail", kit.Input(h.ID("email-assincrono"), h.Name("email"), h.Type("email"), h.Value("operador@example.com"))),
						kit.DialogFooter(kit.DialogClose(kit.Ghost(), h.Text("Cancelar")), kit.Submit(h.Text("Salvar"))),
					),
				),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-tabela",
		Title: "Tabela com linhas aninhadas (drill-down)",
		Source: `ui.Table(
	h.Thead(h.Tr(h.Th(h.Text("Conta")), h.Th(ui.Num(), h.Text("Orçado")), h.Th(ui.Num(), h.Text("Realizado")))),
	h.Tbody(
		h.Tr(ui.Depth(0), h.Td(h.Strong(h.Text("Despesas"))), h.Td(ui.Num(), h.Text("12.000")), h.Td(ui.Num(), h.Text("11.240"))),
		h.Tr(ui.Depth(1), h.Td(h.Text("Pessoal")), h.Td(ui.Num(), h.Text("8.000")), h.Td(ui.Num(), h.Text("8.000"))),
		h.Tr(ui.Depth(1), h.Td(h.Text("Marketing")), h.Td(ui.Num(), h.Text("4.000")), h.Td(ui.Num(), ui.Badge(ui.Destructive(), h.Text("3.240")))),
	),
)`,
		Node: func() h.Node {
			return wrap(kit.Table(
				h.Thead(h.Tr(h.Th(h.Text("Conta")), h.Th(kit.Num(), h.Text("Orçado")), h.Th(kit.Num(), h.Text("Realizado")))),
				h.Tbody(
					h.Tr(kit.Depth(0), h.Td(h.Strong(h.Text("Despesas"))), h.Td(kit.Num(), h.Text("12.000")), h.Td(kit.Num(), h.Text("11.240"))),
					h.Tr(kit.Depth(1), h.Td(h.Text("Pessoal")), h.Td(kit.Num(), h.Text("8.000")), h.Td(kit.Num(), h.Text("8.000"))),
					h.Tr(kit.Depth(1), h.Td(h.Text("Marketing")), h.Td(kit.Num(), h.Text("4.000")), h.Td(kit.Num(), kit.Badge(kit.Destructive(), h.Text("3.240")))),
				),
			))
		},
	})

	add("pt", Demo{
		Name:  "ui-paginacao",
		Title: "Paginação em links de verdade, dica sem JavaScript",
		Source: `ui.Row(
	ui.Tooltip("Só quem escreveu vê os rascunhos",
		ui.Button(ui.Outline(), h.Text("Rascunhos"))),
	ui.Pagination(ui.Pages{
		Page: 4, Total: 12,
		Href: func(n int) string { return "?pagina=" + strconv.Itoa(n) },
		Prev: "Anterior", Next: "Próxima", Label: "Paginação",
	}),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Tooltip("Só quem escreveu vê os rascunhos",
					kit.Button(kit.Outline(), h.Text("Rascunhos"))),
				kit.Pagination(kit.Pages{
					Page: 4, Total: 12,
					Href: func(n int) string { return "?pagina=" + strconv.Itoa(n) },
					Prev: "Anterior", Next: "Próxima", Label: "Paginação",
				}),
			))
		},
	})

	add("pt", Demo{
		Name:  "ui-shell",
		Title: "A moldura de um app interno, com o item ativo",
		Source: `ui.Shell(c, ui.ShellOpts{
	Brand:   h.Text("Acervo"),
	Current: "/documentos",
	Nav: []ui.NavGroup{
		{Label: "Trabalho", Items: []ui.NavItem{
			{Href: "/painel", Label: "Painel", Icon: "house"},
			{Href: "/documentos", Label: "Documentos", Badge: "12"},
		}},
	},
	User: ui.UserMenu{Name: "Ana Paula", Detail: "ana@acervo.com", Items: []h.Node{
		ui.MenuLink("/perfil", h.Text("Perfil")),
	}},
},
	ui.PageHeader("Documentos",
		ui.ButtonLink("/documentos/novo", ui.Icon("plus"), h.Text("Novo documento"))),
)`,
		Node: func() h.Node {
			return wrap(kit.Shell(nil, kit.ShellOpts{
				Brand:   h.Text("Acervo"),
				Current: "#documentos",
				Nav: []kit.NavGroup{
					{Label: "Trabalho", Items: []kit.NavItem{
						{Href: "#", Label: "Painel", Icon: "house"},
						{Href: "#documentos", Label: "Documentos", Badge: "12"},
					}},
				},
				User: kit.UserMenu{Name: "Ana Paula", Detail: "ana@acervo.com", Items: []h.Node{
					kit.MenuLink("#", h.Text("Perfil")),
				}},
			},
				kit.PageHeader("Documentos",
					kit.ButtonLink("#", kit.Icon("plus"), h.Text("Novo documento"))),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-breadcrumb",
		Title: "Trilha de migalhas e o avatar de quem está logado",
		Source: `ui.Row(
	ui.Breadcrumb(
		ui.Crumb{Label: "Documentos", Href: "/documentos"},
		ui.Crumb{Label: "Contrato 41"},
	),
	ui.Spacer(),
	ui.Avatar("AP", ""),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Breadcrumb(
					kit.Crumb{Label: "Documentos", Href: "#"},
					kit.Crumb{Label: "Contrato 41"},
				),
				kit.Spacer(),
				kit.Avatar("AP", ""),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-menu",
		Title: "Menu num popover nativo",
		Source: `ui.Row(
	ui.MenuTrigger("acoes", ui.Outline(), ui.Icon("settings"), h.Text("Ações")),
	ui.Menu("acoes",
		ui.MenuItem(h.Text("Duplicar")),
		ui.MenuItem(h.Text("Arquivar")),
		ui.MenuLink("/documentos/41/editar", h.Text("Editar")),
	),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.MenuTrigger("kit-acoes", kit.Outline(), kit.Icon("settings"), h.Text("Ações")),
				kit.Menu("kit-acoes",
					kit.MenuItem(h.Text("Duplicar")),
					kit.MenuItem(h.Text("Arquivar")),
					kit.MenuLink("#", h.Text("Editar")),
				),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-colapsavel",
		Title: "Um FAQ sem uma linha de JavaScript",
		Source: `ui.Stack(
	ui.Collapsible("Como funciona o repasse?",
		h.P(h.Text("O pedido passa para outro atendente sem perder o histórico."))),
	ui.Collapsible("Dá para reabrir um pedido fechado?",
		h.P(h.Text("Sim, em até 7 dias após o fechamento."))),
)`,
		Node: func() h.Node {
			return wrap(kit.Stack(
				kit.Collapsible("Como funciona o repasse?",
					h.P(h.Text("O pedido passa para outro atendente sem perder o histórico."))),
				kit.Collapsible("Dá para reabrir um pedido fechado?",
					h.P(h.Text("Sim, em até 7 dias após o fechamento."))),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-abas",
		Title: "Abas com teclado e ARIA, à parte do card",
		Source: `ui.Tabs("config",
	ui.Tab{Label: "Geral", Content: h.P(h.Text("Nome, fuso horário, idioma."))},
	ui.Tab{Label: "Notificações", Content: h.P(h.Text("E-mail e push, por evento."))},
	ui.Tab{Label: "Segurança", Content: h.P(h.Text("Senha e sessões abertas."))},
)`,
		Node: func() h.Node {
			return wrap(kit.Tabs("kit-config",
				kit.Tab{Label: "Geral", Content: h.P(h.Text("Nome, fuso horário, idioma."))},
				kit.Tab{Label: "Notificações", Content: h.P(h.Text("E-mail e push, por evento."))},
				kit.Tab{Label: "Segurança", Content: h.P(h.Text("Senha e sessões abertas."))},
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-grade",
		Title: "Row, Stack, Grid e Separator: os blocos de layout",
		Source: `ui.Stack(
	ui.Row(ui.H3(h.Text("Resumo do mês")), ui.Spacer(), ui.Muted(h.Text("Setembro"))),
	ui.Separator(),
	ui.Grid(
		ui.Card(ui.CardContent(ui.Muted(h.Text("Pedidos")), h.P(h.Text("128")))),
		ui.Card(ui.CardContent(ui.Muted(h.Text("Receita")), h.P(h.Text("R$ 42.300")))),
		ui.Card(ui.CardContent(ui.Muted(h.Text("Em aberto")), h.P(h.Text("9")))),
	),
)`,
		Node: func() h.Node {
			return wrap(kit.Stack(
				kit.Row(kit.H3(h.Text("Resumo do mês")), kit.Spacer(), kit.Muted(h.Text("Setembro"))),
				kit.Separator(),
				kit.Grid(
					kit.Card(kit.CardContent(kit.Muted(h.Text("Pedidos")), h.P(h.Text("128")))),
					kit.Card(kit.CardContent(kit.Muted(h.Text("Receita")), h.P(h.Text("R$ 42.300")))),
					kit.Card(kit.CardContent(kit.Muted(h.Text("Em aberto")), h.P(h.Text("9")))),
				),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-carregamento",
		Title: "Skeleton e Progress: o que aparece antes do dado chegar",
		Source: `ui.Stack(
	ui.Progress(7, 10),
	ui.Skeleton(h.StyleAttr("height: 1.2rem")),
	ui.Skeleton(h.StyleAttr("height: 1.2rem; width: 70%")),
)`,
		Node: func() h.Node {
			return wrap(kit.Stack(
				kit.Progress(7, 10),
				kit.Skeleton(h.StyleAttr("height: 1.2rem")),
				kit.Skeleton(h.StyleAttr("height: 1.2rem; width: 70%")),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-tipografia",
		Title: "Uma tecla e um trecho de código, em linha com o texto",
		Source: `h.P(
	h.Text("Abra a busca com "), ui.Kbd("⌘"), ui.Kbd("K"),
	h.Text(", ou rode "), ui.Code("trilha dev"), h.Text(" no terminal."),
)`,
		Node: func() h.Node {
			return wrap(h.P(
				h.Text("Abra a busca com "), kit.Kbd("⌘"), kit.Kbd("K"),
				h.Text(", ou rode "), kit.Code("trilha dev"), h.Text(" no terminal."),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-status",
		Title: "Status é um valor do enum, com o tom que ele declarou",
		Source: `var Status = trilha.Enum{
	{Value: "enviado", Label: "Enviado", Tone: "info"},
	{Value: "entregue", Label: "Entregue", Tone: "success"},
	{Value: "cancelado", Label: "Cancelado", Tone: "danger"},
}

ui.Row(
	ui.Status(Status, "enviado"),
	ui.Status(Status, "entregue"),
	ui.Status(Status, "cancelado"),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Status(pedidoStatusPT, "enviado"),
				kit.Status(pedidoStatusPT, "entregue"),
				kit.Status(pedidoStatusPT, "cancelado"),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-vazio",
		Title: "Nada para mostrar, e o que não deu para carregar",
		Source: `ui.Row(
	ui.Empty(ui.EmptyOpts{
		Icon:   "info",
		Title:  "Nenhum documento ainda",
		Hint:   "Envie o primeiro PDF e a classificação começa sozinha.",
		Action: ui.ButtonLink("/documentos/novo", h.Text("Enviar documento")),
	}),
	ui.EmptyError(c, "Não deu para carregar os documentos", err,
		ui.ButtonLink("/documentos", h.Text("Tentar de novo"))),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Empty(kit.EmptyOpts{
					Icon:   "info",
					Title:  "Nenhum documento ainda",
					Hint:   "Envie o primeiro PDF e a classificação começa sozinha.",
					Action: kit.ButtonLink("#", h.Text("Enviar documento")),
				}),
				kit.EmptyError(nil, "Não deu para carregar os documentos", errKitDemo,
					kit.ButtonLink("#", h.Text("Tentar de novo"))),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-etapas",
		Title: "O indicador de um formulário em várias telas",
		Source: `ui.Steps([]ui.Step{
	{Label: "Arquivo", Href: "/importar/1"},
	{Label: "Mapeamento", Href: "/importar/2"},
	{Label: "Confirmação"},
}, 2)`,
		Node: func() h.Node {
			return wrap(kit.Steps([]kit.Step{
				{Label: "Arquivo", Href: "#"},
				{Label: "Mapeamento", Href: "#"},
				{Label: "Confirmação"},
			}, 2))
		},
	})
	add("pt", Demo{
		Name:  "ui-atraso",
		Title: "A parte lenta chega um instante depois",
		Source: `ui.Container(
	ui.Grid(estatisticasRapidas...),
	ui.Defer(c, "insights", "/painel/insights", ui.DeferOpts{Height: "8rem"}),
	ui.LiveScript(c),
)
// /painel/insights responde Ctx.Fragment com um elemento id="insights";
// ui.LiveScript(c) é o que liga a troca automática.`,
		Node: func() h.Node {
			return wrap(kit.Defer(nil, "kit-atraso", "#", kit.DeferOpts{Height: "6rem"}))
		},
	})
	add("pt", Demo{
		Name:  "ui-preview",
		Title: "Documento e imagem em linha, com o que fazer quando não dá",
		Source: `ui.Row(
	ui.Preview(c, logoURL, ui.PreviewOpts{Title: "Logo", Type: "image/png"}),
	ui.Preview(c, "/anexos/relatorio.zip", ui.PreviewOpts{
		Title: "Relatório", Type: "application/zip", NoOpen: true,
	}),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Preview(nil, kitDemoLogoDataURL, kit.PreviewOpts{Title: "Logo", Type: "image/png"}),
				kit.Preview(nil, "relatorio.zip", kit.PreviewOpts{
					Title: "Relatório", Type: "application/zip", NoOpen: true,
				}),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-espera",
		Title: "O que aparece enquanto uma troca está no ar",
		Source: `ui.Row(
	ui.ButtonLink("/pedidos/atualizar", ui.Swap("lista"), ui.PendingAfter(150), ui.NoTransition(),
		h.Text("Atualizar")),
	ui.Spinner(ui.Indicator("lista")),
)
// ui.Spinner(ui.Indicator("lista")) só aparece enquanto o alvo "lista" estiver
// esperando além do limite de ui.PendingAfter; ui.NoTransition desliga o
// esmaecimento cruzado deste gatilho.`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Button(kit.Outline(), h.Text("Atualizar")),
				kit.Spinner(),
			))
		},
	})
	add("pt", Demo{
		Name:  "ui-listagem",
		Title: "Listagem sobre ListParams: ordenação e busca na URL",
		Source: `ui.DataTable(c, ui.Columns[Documento]{
	{Key: "nome", Label: "Arquivo", Sort: true, Cell: func(d Documento) h.Node { return h.Text(d.Nome) }},
	{Key: "tipo", Label: "Tipo", Cell: func(d Documento) h.Node { return h.Text(d.Tipo) }},
	{Key: "tamanho", Label: "Tamanho", Sort: true, Num: true, Cell: func(d Documento) h.Node { return h.Text(d.Tamanho) }},
}, docs, ui.ListState{
	Params: q.ListParams, Total: total, Search: "Buscar arquivos",
	RowHref: func(i int) string { return "/documentos/" + docs[i].Slug },
})
// docs, total := repo.Listar(c.Context(), q.Sort, q.Asc(), q.Offset(), q.Limit(), q.Q)`,
		Node: func() h.Node { return dataTableDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-listagem-vazia",
		Title: "Vazia sem busca, vazia por causa da busca",
		Source: `// mesma chamada nos dois casos — o kit lê q.ListParams.Q e escolhe a mensagem:
ui.DataTable(c, cols, docs, ui.ListState{Params: q.ListParams, Total: total, Search: "Buscar arquivos"})
// GET /documentos                    → "Nothing here yet" (o texto do kit é inglês)
// GET /documentos?q=invoice-9999     → "No results for “invoice-9999”"
//
// para dizer isso em português, ListState.Empty substitui os dois:
ui.DataTable(c, cols, docs, ui.ListState{
	Params: q.ListParams, Total: total, Search: "Buscar arquivos",
	Empty: vazioPara(q.Q), // "Nada por aqui ainda" ou "Nenhum resultado para “%s”"
})`,
		Node: func() h.Node { return emptyDataTableDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-arvore",
		Title: "Uma hierarquia que abre nó a nó, e o campo que escolhe um nó",
		Source: `ui.Tree(ui.TreeOpts{
	Nodes:   plano.Raizes(atual),  // com o caminho até o nó atual já aberto
	Label:   "Classificação",
	Current: atual,
})

ui.Field("codigo", "Classificação", ui.TreePicker(ui.TreePickerOpts{
	Name:  "codigo",
	Value: atual,
	Nodes: plano.Raizes(atual),
	Label: "Classificação",
}))`,
		Node: func() h.Node { return treeDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-combobox",
		Title: "Um campo de texto que busca, sem viagem ao servidor para uma lista curta",
		Source: `ui.Field("cidade", "Cidade", ui.Combobox(ui.ComboboxOpts{
	Name: "cidade_id", Value: doc.CidadeID, Label: doc.CidadeNome,
	Options:     cidades, // lista curta: filtra no navegador
	Placeholder: "Buscar uma cidade",
}))`,
		Node: func() h.Node { return comboboxDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-busca",
		Title: "Uma caixa, vários tipos de coisa, sobre um trilha.Search de verdade",
		Source: `var Busca = trilha.NewSearch(trilha.SearchOpts{Store: trilha.SearchMemory()}).
	Kind("documento", trilha.KindOpts{Label: "Documentos"}).
	Kind("pessoa", trilha.KindOpts{Label: "Pessoas"})

ui.SearchBox(c, "/busca", ui.SearchBoxOpts{Value: c.Query("q")})

res, _ := Busca.Query(c, c.Query("q"), trilha.SearchQuery{Limit: 10})
ui.SearchResults(c, res, ui.SearchResultsOpts{})`,
		Node: func() h.Node { return searchDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-locale",
		Title: "Config.Locale muda a palavra, não o código",
		Source: `ui.Date(c, doc.CriadoEm)                 // 08/09/2026 12:04
ui.Date(c, doc.CriadoEm, ui.Relative())  // há 3 min
ui.Bytes(c, doc.Tamanho)                 // 1,4 MB
ui.Duration(c, tarefa.Decorrido)         // 2 h 5 min
ui.Number(c, total)                      // 12.345
ui.Number(c, preco, ui.Decimals(2))      // 1.234,56
// o mesmo código, com cfg.Locale = "en" em vez de "pt-BR", escreve a coluna ao lado`,
		Node: func() h.Node { return localeComparison(true) },
	})
	add("pt", Demo{
		Name:  "ui-indicadores",
		Title: "Quatro números e os desenhos ao lado, sem biblioteca de gráfico",
		Source: `ui.Grid(
	ui.Card(ui.CardContent(ui.Stat("Aberto", "1.204", ui.StatHint("+38 nesta semana")), ui.Sparkline(semana, ui.SparkOpts{}))),
	ui.Card(ui.CardHeader(ui.CardTitle("Documentos por tipo")), ui.CardContent(ui.Bars(dados, ui.ChartTitle("Documentos por tipo")))),
	ui.Card(ui.CardHeader(ui.CardTitle("Parte do mês")), ui.CardContent(ui.Donut(dados, ui.ChartTitle("Parte do mês")))),
	ui.Card(ui.CardContent(ui.Stat("Resposta média", "2 h 5 min"), ui.SparklineTitle(semana, ui.SparkOpts{Width: 160}, ui.ChartTitle("Tempo de resposta, 7 dias")))),
)`,
		Node: func() h.Node { return chartsDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-ao-vivo",
		Title: "Uma célula que se atualiza sozinha",
		Source: `h.Div(h.ID("fila"), ui.Poll("6s", "/tarefas/fila/status"),
	ui.Stat("Tarefas na fila", "3"),
)
// GET /tarefas/fila/status responde Ctx.Fragment com o mesmo id do elemento;
// ui.LiveScript(c) no layout é o que liga a troca automática.
ui.On("fila:mudou", "/tarefas/fila/status")  // também acorda por evento
ui.Live("/eventos")                          // aberto uma vez, no layout`,
		Node: func() h.Node { return liveDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-auditoria",
		Title: "Quem fez o quê, numa DataTable",
		Source: `regs, total := auditoria.Buscar(q)
return ui.AuditTable(c, regs, ui.AuditOpts{
	Params:  q.ListParams,
	Total:   total,
	Actions: auditoria.Acoes(),
	Export:  "/auditoria/csv",
}), nil`,
		Node: func() h.Node { return auditDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-chaves-api",
		Title: "O segredo, uma vez, e a lista que nunca o repete",
		Source: `k, segredo, err := Chaves.Issue(c, f.Nome, f.Escopos, 0)
if err != nil {
	return err
}
return c.Render(200, ui.SecretOnce(c, segredo))
// ...
return ui.APIKeysTable(c, linhas, ui.APIKeysOpts{Revoke: "/chaves/revogar"})`,
		Node: func() h.Node { return apiKeysDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-uso-api",
		Title: "Quantas chamadas, onde, e quando paravam",
		Source: `rel, _ := Chaves.Usage(c.Context(), auth.UsageQuery{Key: id, Since: trinta})
ui.APIUsage(c, ui.APIUsageData{
	Total: rel.Total, Errors: rel.Errors, Last: rel.Last,
	Days: rel.ByDay, Routes: rel.ByRoute,
}, ui.APIUsageOpts{Days: 30})`,
		Node: func() h.Node { return apiUsageDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-permissoes",
		Title: "Papel × módulo × nível, como um formulário",
		Source: `ui.PolicyGrid(acesso.Policy, ui.PolicyGridOpts{
	Action: "/admin/permissoes",
	CSRF:   trilha.CSRFInput(c),
	Labels: map[string]string{"docs": "Documentos"},
})`,
		Node: func() h.Node { return policyGridDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-configuracoes",
		Title: "Um campo por campo da struct, com validação embutida",
		Source: `var Cfg = trilha.NewSettings("assistente", Assistente{Temperatura: 0.7, Ferramentas: true})

func Page(c *trilha.Ctx) (h.Node, error) { return ui.SettingsForm(c, Cfg, nil), nil }
func POST(c *trilha.Ctx) error           { return Cfg.Update(c) }`,
		Node: func() h.Node { return settingsFormDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-aprovacoes",
		Title: "A fila que espera uma pessoa",
		Source: `ui.Inbox(c, linhas, ui.InboxOpts{Decide: "/admin/aprovacoes", CSRF: trilha.CSRFInput(c)})
ui.InboxBadge(len(pendentes))   // o número no item de menu; zero não desenha nada`,
		Node: func() h.Node { return inboxDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-prazos",
		Title: "O que vence, quando, e o que já venceu",
		Source: `resumo := trilha.Deadlines(itens, trilha.DeadlineOpts{Now: time.Now().In(c.Location())})

ui.DeadlineCards(c, resumo)
ui.DeadlineList(c, itens, ui.DeadlineListOpts{Limit: 10, More: "/prazos"})
ui.DeadlineBadge(c, resumo.Overdue)`,
		Node: func() h.Node { return deadlineDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-versoes",
		Title: "Quem publicou o quê, com o que mudou de verdade",
		Source: `n, _ := Modelos.Save(c, id, m, "ajuste")
_ = Modelos.Publish(c, id, n)

ui.VersionList(c, linhas, ui.VersionOpts{Restore: "/admin/modelos/1/restaurar", CSRF: trilha.CSRFInput(c)})
// linha.Changed = ui.Changed(antes, depois)`,
		Node: func() h.Node { return versionListDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-tarefas",
		Title: "Uma barra que para sozinha, e a lista de tudo que rodou",
		Source: `if c.Fragment() == "tarefa" {
	return ui.TaskProgress(c, app.Tarefas, id), nil
}
// ...
ui.TaskTable(c, tarefas, ui.TaskTableOpts{Retry: "/tarefas/retry", CSRF: trilha.CSRFInput(c)})`,
		Node: func() h.Node { return taskDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-webhooks",
		Title: "O que este app avisa para fora, e como cada entrega foi",
		Source: `ui.WebhooksPanel(c, assinaturas, entregas, ui.WebhooksOpts{
	Action: "/webhooks", CSRF: trilha.CSRFInput(c),
	Events: app.Hooks.Events(), Secret: webhook.TakeSecret(c),
})`,
		Node: func() h.Node { return webhooksDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-conexoes",
		Title: "A lista por tipo, o badge do último teste, e o formulário",
		Source: `ui.ConnectionsPanel(c, conexoes.Conexoes, ui.ConnectionsOpts{
	Path: "/admin/conexoes", CSRF: trilha.CSRFInput(c), Editing: editando, Errors: errs,
})`,
		Node: func() h.Node { return connectionsDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-avisos-csv",
		Title: "O aviso da importação, e a célula que não passou",
		Source: `res, err := trilha.BindCSV(up, &linhas)
if !res.OK() {
	return c.Render(422, page(ui.CSVErrors(c, res, ui.CSVErrorsOpts{
		Action: ui.ButtonLink("/importar", h.Text("Escolher outro arquivo")),
	})))
}
c.Flash(ui.FlashSuccess, "3 linhas importadas, 2 rejeitadas")`,
		Node: func() h.Node { return flashesCSVDemo(true) },
	})
	add("pt", Demo{
		Name:  "ui-gravador",
		Title: "Gravar no balcão e mandar o áudio para a rota",
		Source: `ui.Recorder(c, ui.RecorderOpts{
	Action: "/api/voz", Target: "resposta", MaxSeconds: 60,
})
ui.RecorderScript(c)
ui.UploadScript(c)`,
		Node: func() h.Node { return recorderDemo(true) },
	})
	add("pt", Demo{
		Name:  "public-lookup",
		Title: "Consulta por código: o formulário e a linha do tempo",
		Source: `if !trilha.HasCheckDigit(codigo) {
	return naoEncontrado(c) // a mesma resposta do "não existe", e sem consulta
}
reg, err := consulta.Buscar(c.Request().Context(), codigo, fator)
if err != nil {
	return naoEncontrado(c)
}
return c.Render(200, ui.Steps(passos, len(passos)))`,
		Node: func() h.Node { return publicLookupDemo(true) },
	})

	// ---- en ----
	add("en", Demo{
		Name:  "ui-botoes",
		Title: "Buttons: variants and sizes are attributes",
		Source: `ui.Row(
	ui.Button(h.Text("Save")),
	ui.Button(ui.Secondary(), h.Text("Draft")),
	ui.Button(ui.Outline(), h.Text("Cancel")),
	ui.Button(ui.Ghost(), ui.Icon("settings")),
	ui.Button(ui.Destructive(), ui.Sm(), ui.Icon("trash"), h.Text("Delete")),
	ui.Badge(h.Text("new")),
	ui.Badge(ui.Outline(), h.Text("beta")),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Button(h.Text("Save")),
				kit.Button(kit.Secondary(), h.Text("Draft")),
				kit.Button(kit.Outline(), h.Text("Cancel")),
				kit.Button(kit.Ghost(), kit.Icon("settings")),
				kit.Button(kit.Destructive(), kit.Sm(), kit.Icon("trash"), h.Text("Delete")),
				kit.Badge(h.Text("new")),
				kit.Badge(kit.Outline(), h.Text("beta")),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-formulario",
		Title: "Conditional fields without writing JavaScript",
		Source: `h.Form(h.Class("ui-stack"),
	ui.Field("kind", "Customer type",
		ui.Select(h.ID("kind"), h.Name("kind"),
			h.Option(h.Value("person"), h.Text("Individual")),
			h.Option(h.Value("company"), h.Text("Company")))),
	ui.Field("tax-id", "Personal tax ID", ui.Input(h.ID("tax-id"), h.Name("tax-id")),
		ui.With(ui.ShowWhen("kind", "person"))),
	ui.Field("company-id", "Company tax ID", ui.Input(h.ID("company-id"), h.Name("company-id")),
		ui.Help("14 digits"), ui.With(ui.ShowWhen("kind", "company"))),
	ui.CheckRow(ui.Switch(h.ID("invoice"), h.Name("invoice")), "Send an invoice", "invoice"),
	ui.Field("email", "E-mail for the invoice", ui.Input(h.ID("email"), h.Type("email")),
		ui.With(ui.ShowWhen("invoice"))),
)`,
		Node: func() h.Node {
			return wrap(h.Form(h.Class("ui-stack"),
				kit.Field("kind", "Customer type",
					kit.Select(h.ID("kind"), h.Name("kind"),
						h.Option(h.Value("person"), h.Text("Individual")),
						h.Option(h.Value("company"), h.Text("Company")))),
				kit.Field("tax-id", "Personal tax ID", kit.Input(h.ID("tax-id"), h.Name("tax-id")),
					kit.With(kit.ShowWhen("kind", "person"))),
				kit.Field("company-id", "Company tax ID", kit.Input(h.ID("company-id"), h.Name("company-id")),
					kit.Help("14 digits"), kit.With(kit.ShowWhen("kind", "company"))),
				kit.CheckRow(kit.Switch(h.ID("invoice"), h.Name("invoice")), "Send an invoice", "invoice"),
				kit.Field("email", "E-mail for the invoice", kit.Input(h.ID("email"), h.Type("email")),
					kit.With(kit.ShowWhen("invoice"))),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-confirmar",
		Title: "Asking before destroying, on the form itself",
		Source: `h.Form(h.Method("post"), h.Action("/blog/"+p.Slug), trilha.CSRFInput(c),
	ui.Confirm("Delete this post?", "There is no undo."),
	ui.Submit(ui.Destructive(), h.Text("Delete")),
)`,
		Node: func() h.Node {
			return wrap(h.Form(h.Method("get"), h.Action("#"),
				h.Input(h.Type("hidden"), h.Name("_csrf"), h.Value("token-generated-per-request")),
				kit.Confirm("Delete this post?", "There is no undo."),
				kit.Submit(kit.Destructive(), h.Text("Delete")),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-card",
		Title: "Card, tabs and progress",
		Source: `ui.Card(
	ui.CardHeader(ui.CardTitle("Monthly goal"), ui.CardDescription("7 of 10 posts")),
	ui.CardContent(
		ui.Progress(7, 10),
		ui.Tabs("goal",
			ui.Tab{Label: "Summary", Content: h.P(h.Text("3 to go."))},
			ui.Tab{Label: "Details", Content: h.P(h.Text("Tabs with keyboard support and ARIA."))},
		),
	),
	ui.CardFooter(ui.Button(ui.Sm(), h.Text("Publish"))),
)`,
		Node: func() h.Node {
			return wrap(kit.Card(
				kit.CardHeader(kit.CardTitle("Monthly goal"), kit.CardDescription("7 of 10 posts")),
				kit.CardContent(
					kit.Progress(7, 10),
					kit.Tabs("goal",
						kit.Tab{Label: "Summary", Content: h.P(h.Text("3 to go."))},
						kit.Tab{Label: "Details", Content: h.P(h.Text("Tabs with keyboard support and ARIA."))},
					),
				),
				kit.CardFooter(kit.Button(kit.Sm(), h.Text("Publish"))),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-dialogo",
		Title: "Native dialog and a toast that dismisses itself",
		Source: `ui.Row(
	ui.DialogTrigger("confirm", ui.Outline(), h.Text("Open dialog")),
	ui.Dialog("confirm", "Publish now?",
		ui.DialogDescription("The post becomes visible to everyone."),
		ui.DialogFooter(ui.DialogClose(ui.Ghost(), h.Text("Later")), ui.DialogClose(h.Text("Publish")))),
	ui.Button(ui.Secondary(), h.Data("ui-toast", "Saved!"), h.Text("Show toast")),
)
// data-ui-toast shows a toast on click; from the server, after a POST,
// render ui.Toast("success", "Saved!", 4000) inside ui.Toaster().`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.DialogTrigger("confirm", kit.Outline(), h.Text("Open dialog")),
				kit.Dialog("confirm", "Publish now?",
					kit.DialogDescription("The post becomes visible to everyone."),
					kit.DialogFooter(kit.DialogClose(kit.Ghost(), h.Text("Later")), kit.DialogClose(h.Text("Publish")))),
				kit.Button(kit.Secondary(), h.Data("ui-toast", "Saved!"), h.Text("Show toast")),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-formulario-assincrono",
		Title: "Async errors remain inside the dialog",
		Source: `ui.DialogTrigger("async-profile", ui.Outline(), h.Text("Edit profile"))
ui.Dialog("async-profile", "Edit profile",
	h.Form(h.Method("post"), h.Class("ui-stack"),
		ui.FormError(),
		ui.Field("async-email", "Email",
			ui.Input(h.ID("async-email"), h.Name("email"), h.Type("email"))),
		ui.DialogFooter(ui.DialogClose(ui.Ghost(), h.Text("Cancel")), ui.Submit(h.Text("Save"))),
	),
)`,
		Node: func() h.Node {
			return wrap(h.Div(
				kit.DialogTrigger("async-profile", kit.Outline(), h.Text("Edit profile")),
				kit.Dialog("async-profile", "Edit profile",
					kit.DialogDescription("The demo simulates an invalid remote response."),
					h.Form(h.Method("get"), h.Action("#"), h.Class("ui-stack"), h.Data("demo", "async-error"),
						kit.FormError(),
						kit.Field("async-email", "Email", kit.Input(h.ID("async-email"), h.Name("email"), h.Type("email"), h.Value("operator@example.com"))),
						kit.DialogFooter(kit.DialogClose(kit.Ghost(), h.Text("Cancel")), kit.Submit(h.Text("Save"))),
					),
				),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-tabela",
		Title: "Table with nested rows (drill-down)",
		Source: `ui.Table(
	h.Thead(h.Tr(h.Th(h.Text("Account")), h.Th(ui.Num(), h.Text("Budget")), h.Th(ui.Num(), h.Text("Actual")))),
	h.Tbody(
		h.Tr(ui.Depth(0), h.Td(h.Strong(h.Text("Expenses"))), h.Td(ui.Num(), h.Text("12,000")), h.Td(ui.Num(), h.Text("11,240"))),
		h.Tr(ui.Depth(1), h.Td(h.Text("Staff")), h.Td(ui.Num(), h.Text("8,000")), h.Td(ui.Num(), h.Text("8,000"))),
		h.Tr(ui.Depth(1), h.Td(h.Text("Marketing")), h.Td(ui.Num(), h.Text("4,000")), h.Td(ui.Num(), ui.Badge(ui.Destructive(), h.Text("3,240")))),
	),
)`,
		Node: func() h.Node {
			return wrap(kit.Table(
				h.Thead(h.Tr(h.Th(h.Text("Account")), h.Th(kit.Num(), h.Text("Budget")), h.Th(kit.Num(), h.Text("Actual")))),
				h.Tbody(
					h.Tr(kit.Depth(0), h.Td(h.Strong(h.Text("Expenses"))), h.Td(kit.Num(), h.Text("12,000")), h.Td(kit.Num(), h.Text("11,240"))),
					h.Tr(kit.Depth(1), h.Td(h.Text("Staff")), h.Td(kit.Num(), h.Text("8,000")), h.Td(kit.Num(), h.Text("8,000"))),
					h.Tr(kit.Depth(1), h.Td(h.Text("Marketing")), h.Td(kit.Num(), h.Text("4,000")), h.Td(kit.Num(), kit.Badge(kit.Destructive(), h.Text("3,240")))),
				),
			))
		},
	})

	add("en", Demo{
		Name:  "ui-paginacao",
		Title: "Pagination as real links, a hint without JavaScript",
		Source: `ui.Row(
	ui.Tooltip("Only the author sees the drafts",
		ui.Button(ui.Outline(), h.Text("Drafts"))),
	ui.Pagination(ui.Pages{
		Page: 4, Total: 12,
		Href: func(n int) string { return "?page=" + strconv.Itoa(n) },
	}),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Tooltip("Only the author sees the drafts",
					kit.Button(kit.Outline(), h.Text("Drafts"))),
				kit.Pagination(kit.Pages{
					Page: 4, Total: 12,
					Href: func(n int) string { return "?page=" + strconv.Itoa(n) },
				}),
			))
		},
	})

	add("en", Demo{
		Name:  "ui-shell",
		Title: "The frame of an internal app, with the active item",
		Source: `ui.Shell(c, ui.ShellOpts{
	Brand:   h.Text("Acervo"),
	Current: "/documents",
	Nav: []ui.NavGroup{
		{Label: "Work", Items: []ui.NavItem{
			{Href: "/dashboard", Label: "Dashboard", Icon: "house"},
			{Href: "/documents", Label: "Documents", Badge: "12"},
		}},
	},
	User: ui.UserMenu{Name: "Ana Paula", Detail: "ana@acervo.com", Items: []h.Node{
		ui.MenuLink("/profile", h.Text("Profile")),
	}},
},
	ui.PageHeader("Documents",
		ui.ButtonLink("/documents/new", ui.Icon("plus"), h.Text("New document"))),
)`,
		Node: func() h.Node {
			return wrap(kit.Shell(nil, kit.ShellOpts{
				Brand:   h.Text("Acervo"),
				Current: "#documents",
				Nav: []kit.NavGroup{
					{Label: "Work", Items: []kit.NavItem{
						{Href: "#", Label: "Dashboard", Icon: "house"},
						{Href: "#documents", Label: "Documents", Badge: "12"},
					}},
				},
				User: kit.UserMenu{Name: "Ana Paula", Detail: "ana@acervo.com", Items: []h.Node{
					kit.MenuLink("#", h.Text("Profile")),
				}},
			},
				kit.PageHeader("Documents",
					kit.ButtonLink("#", kit.Icon("plus"), h.Text("New document"))),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-breadcrumb",
		Title: "A breadcrumb trail and the avatar of who is signed in",
		Source: `ui.Row(
	ui.Breadcrumb(
		ui.Crumb{Label: "Documents", Href: "/documents"},
		ui.Crumb{Label: "Contract 41"},
	),
	ui.Spacer(),
	ui.Avatar("AP", ""),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Breadcrumb(
					kit.Crumb{Label: "Documents", Href: "#"},
					kit.Crumb{Label: "Contract 41"},
				),
				kit.Spacer(),
				kit.Avatar("AP", ""),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-menu",
		Title: "A menu in a native popover",
		Source: `ui.Row(
	ui.MenuTrigger("actions", ui.Outline(), ui.Icon("settings"), h.Text("Actions")),
	ui.Menu("actions",
		ui.MenuItem(h.Text("Duplicate")),
		ui.MenuItem(h.Text("Archive")),
		ui.MenuLink("/documents/41/edit", h.Text("Edit")),
	),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.MenuTrigger("kit-actions", kit.Outline(), kit.Icon("settings"), h.Text("Actions")),
				kit.Menu("kit-actions",
					kit.MenuItem(h.Text("Duplicate")),
					kit.MenuItem(h.Text("Archive")),
					kit.MenuLink("#", h.Text("Edit")),
				),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-colapsavel",
		Title: "An FAQ without a line of JavaScript",
		Source: `ui.Stack(
	ui.Collapsible("How does handoff work?",
		h.P(h.Text("The ticket moves to another agent without losing the history."))),
	ui.Collapsible("Can a closed ticket be reopened?",
		h.P(h.Text("Yes, up to 7 days after it closes."))),
)`,
		Node: func() h.Node {
			return wrap(kit.Stack(
				kit.Collapsible("How does handoff work?",
					h.P(h.Text("The ticket moves to another agent without losing the history."))),
				kit.Collapsible("Can a closed ticket be reopened?",
					h.P(h.Text("Yes, up to 7 days after it closes."))),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-abas",
		Title: "Tabs with keyboard support and ARIA, on their own",
		Source: `ui.Tabs("settings",
	ui.Tab{Label: "General", Content: h.P(h.Text("Name, time zone, language."))},
	ui.Tab{Label: "Notifications", Content: h.P(h.Text("E-mail and push, per event."))},
	ui.Tab{Label: "Security", Content: h.P(h.Text("Password and open sessions."))},
)`,
		Node: func() h.Node {
			return wrap(kit.Tabs("kit-settings",
				kit.Tab{Label: "General", Content: h.P(h.Text("Name, time zone, language."))},
				kit.Tab{Label: "Notifications", Content: h.P(h.Text("E-mail and push, per event."))},
				kit.Tab{Label: "Security", Content: h.P(h.Text("Password and open sessions."))},
			))
		},
	})
	add("en", Demo{
		Name:  "ui-grade",
		Title: "Row, Stack, Grid and Separator: the layout boxes",
		Source: `ui.Stack(
	ui.Row(ui.H3(h.Text("This month's summary")), ui.Spacer(), ui.Muted(h.Text("September"))),
	ui.Separator(),
	ui.Grid(
		ui.Card(ui.CardContent(ui.Muted(h.Text("Orders")), h.P(h.Text("128")))),
		ui.Card(ui.CardContent(ui.Muted(h.Text("Revenue")), h.P(h.Text("$8,420")))),
		ui.Card(ui.CardContent(ui.Muted(h.Text("Open")), h.P(h.Text("9")))),
	),
)`,
		Node: func() h.Node {
			return wrap(kit.Stack(
				kit.Row(kit.H3(h.Text("This month's summary")), kit.Spacer(), kit.Muted(h.Text("September"))),
				kit.Separator(),
				kit.Grid(
					kit.Card(kit.CardContent(kit.Muted(h.Text("Orders")), h.P(h.Text("128")))),
					kit.Card(kit.CardContent(kit.Muted(h.Text("Revenue")), h.P(h.Text("$8,420")))),
					kit.Card(kit.CardContent(kit.Muted(h.Text("Open")), h.P(h.Text("9")))),
				),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-carregamento",
		Title: "Skeleton and Progress: what shows before the data arrives",
		Source: `ui.Stack(
	ui.Progress(7, 10),
	ui.Skeleton(h.StyleAttr("height: 1.2rem")),
	ui.Skeleton(h.StyleAttr("height: 1.2rem; width: 70%")),
)`,
		Node: func() h.Node {
			return wrap(kit.Stack(
				kit.Progress(7, 10),
				kit.Skeleton(h.StyleAttr("height: 1.2rem")),
				kit.Skeleton(h.StyleAttr("height: 1.2rem; width: 70%")),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-tipografia",
		Title: "A key and a code snippet, inline with the text",
		Source: `h.P(
	h.Text("Open search with "), ui.Kbd("⌘"), ui.Kbd("K"),
	h.Text(", or run "), ui.Code("trilha dev"), h.Text(" in the terminal."),
)`,
		Node: func() h.Node {
			return wrap(h.P(
				h.Text("Open search with "), kit.Kbd("⌘"), kit.Kbd("K"),
				h.Text(", or run "), kit.Code("trilha dev"), h.Text(" in the terminal."),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-status",
		Title: "Status is one enum value, in the tone it declared",
		Source: `var Status = trilha.Enum{
	{Value: "shipped", Label: "Shipped", Tone: "info"},
	{Value: "delivered", Label: "Delivered", Tone: "success"},
	{Value: "cancelled", Label: "Cancelled", Tone: "danger"},
}

ui.Row(
	ui.Status(Status, "shipped"),
	ui.Status(Status, "delivered"),
	ui.Status(Status, "cancelled"),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Status(orderStatusEN, "shipped"),
				kit.Status(orderStatusEN, "delivered"),
				kit.Status(orderStatusEN, "cancelled"),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-vazio",
		Title: "Nothing to show, and what could not load",
		Source: `ui.Row(
	ui.Empty(ui.EmptyOpts{
		Icon:   "info",
		Title:  "No documents yet",
		Hint:   "Send the first PDF and classification starts on its own.",
		Action: ui.ButtonLink("/documents/new", h.Text("Send a document")),
	}),
	ui.EmptyError(c, "Could not load the documents", err,
		ui.ButtonLink("/documents", h.Text("Try again"))),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Empty(kit.EmptyOpts{
					Icon:   "info",
					Title:  "No documents yet",
					Hint:   "Send the first PDF and classification starts on its own.",
					Action: kit.ButtonLink("#", h.Text("Send a document")),
				}),
				kit.EmptyError(nil, "Could not load the documents", errKitDemo,
					kit.ButtonLink("#", h.Text("Try again"))),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-etapas",
		Title: "The indicator of a form in several screens",
		Source: `ui.Steps([]ui.Step{
	{Label: "File", Href: "/import/1"},
	{Label: "Mapping", Href: "/import/2"},
	{Label: "Confirm"},
}, 2)`,
		Node: func() h.Node {
			return wrap(kit.Steps([]kit.Step{
				{Label: "File", Href: "#"},
				{Label: "Mapping", Href: "#"},
				{Label: "Confirm"},
			}, 2))
		},
	})
	add("en", Demo{
		Name:  "ui-atraso",
		Title: "The slow part arrives a moment later",
		Source: `ui.Container(
	ui.Grid(quickStats...),
	ui.Defer(c, "insights", "/panel/insights", ui.DeferOpts{Height: "8rem"}),
	ui.LiveScript(c),
)
// /panel/insights answers Ctx.Fragment with an element id="insights";
// ui.LiveScript(c) is what turns the automatic swap on.`,
		Node: func() h.Node {
			return wrap(kit.Defer(nil, "kit-atraso", "#", kit.DeferOpts{Height: "6rem"}))
		},
	})
	add("en", Demo{
		Name:  "ui-preview",
		Title: "Document and image inline, and what to do when it cannot show",
		Source: `ui.Row(
	ui.Preview(c, logoURL, ui.PreviewOpts{Title: "Logo", Type: "image/png"}),
	ui.Preview(c, "/attachments/report.zip", ui.PreviewOpts{
		Title: "Report", Type: "application/zip", NoOpen: true,
	}),
)`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Preview(nil, kitDemoLogoDataURL, kit.PreviewOpts{Title: "Logo", Type: "image/png"}),
				kit.Preview(nil, "report.zip", kit.PreviewOpts{
					Title: "Report", Type: "application/zip", NoOpen: true,
				}),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-espera",
		Title: "What shows while a swap is in flight",
		Source: `ui.Row(
	ui.ButtonLink("/orders/refresh", ui.Swap("list"), ui.PendingAfter(150), ui.NoTransition(),
		h.Text("Refresh")),
	ui.Spinner(ui.Indicator("list")),
)
// ui.Spinner(ui.Indicator("list")) only shows while target "list" is still
// waiting past ui.PendingAfter; ui.NoTransition turns off the crossfade for
// this trigger.`,
		Node: func() h.Node {
			return wrap(kit.Row(
				kit.Button(kit.Outline(), h.Text("Refresh")),
				kit.Spinner(),
			))
		},
	})
	add("en", Demo{
		Name:  "ui-listagem",
		Title: "A listing over ListParams: ordering and search in the URL",
		Source: `ui.DataTable(c, ui.Columns[Doc]{
	{Key: "name", Label: "File", Sort: true, Cell: func(d Doc) h.Node { return h.Text(d.Name) }},
	{Key: "kind", Label: "Type", Cell: func(d Doc) h.Node { return h.Text(d.Kind) }},
	{Key: "size", Label: "Size", Sort: true, Num: true, Cell: func(d Doc) h.Node { return h.Text(d.Size) }},
}, docs, ui.ListState{
	Params: q.ListParams, Total: total, Search: "Search files",
	RowHref: func(i int) string { return "/documents/" + docs[i].Slug },
})
// docs, total := repo.List(c.Context(), q.Sort, q.Asc(), q.Offset(), q.Limit(), q.Q)`,
		Node: func() h.Node { return dataTableDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-listagem-vazia",
		Title: "Empty with no search, empty because of one",
		Source: `// the same call either way — the kit reads q.ListParams.Q and picks the message:
ui.DataTable(c, cols, docs, ui.ListState{Params: q.ListParams, Total: total, Search: "Search files"})
// GET /documents                → "Nothing here yet"
// GET /documents?q=invoice-9999 → "No results for “invoice-9999”", with a link that clears q
//
// ListState.Empty replaces both when the kit's own words are not the app's language:
ui.DataTable(c, cols, docs, ui.ListState{
	Params: q.ListParams, Total: total, Search: "Search files",
	Empty: emptyFor(q.Q),
})`,
		Node: func() h.Node { return emptyDataTableDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-arvore",
		Title: "A hierarchy that opens node by node, and the field that picks one",
		Source: `ui.Tree(ui.TreeOpts{
	Nodes:   plan.Roots(current),  // with the path down to the current node already open
	Label:   "Classification",
	Current: current,
})

ui.Field("code", "Classification", ui.TreePicker(ui.TreePickerOpts{
	Name:  "code",
	Value: current,
	Nodes: plan.Roots(current),
	Label: "Classification",
}))`,
		Node: func() h.Node { return treeDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-combobox",
		Title: "A text field that searches, with no round trip for a short list",
		Source: `ui.Field("city", "City", ui.Combobox(ui.ComboboxOpts{
	Name: "city_id", Value: doc.CityID, Label: doc.CityName,
	Options:     cities, // short list: filtered in the browser
	Placeholder: "Search a city",
}))`,
		Node: func() h.Node { return comboboxDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-busca",
		Title: "One box, several kinds of thing, over a real trilha.Search",
		Source: `var Search = trilha.NewSearch(trilha.SearchOpts{Store: trilha.SearchMemory()}).
	Kind("document", trilha.KindOpts{Label: "Documents"}).
	Kind("person", trilha.KindOpts{Label: "People"})

ui.SearchBox(c, "/search", ui.SearchBoxOpts{Value: c.Query("q")})

res, _ := Search.Query(c, c.Query("q"), trilha.SearchQuery{Limit: 10})
ui.SearchResults(c, res, ui.SearchResultsOpts{})`,
		Node: func() h.Node { return searchDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-locale",
		Title: "Config.Locale changes the word, not the code",
		Source: `ui.Date(c, doc.CreatedAt)                 // Sep 8, 2026 3:04 PM
ui.Date(c, doc.CreatedAt, ui.Relative())  // 3min ago
ui.Bytes(c, doc.Size)                     // 1.4 MB
ui.Duration(c, job.Elapsed)               // 2 h 5 min
ui.Number(c, total)                       // 12,345
ui.Number(c, price, ui.Decimals(2))       // 1,234.56
// the same code, with cfg.Locale = "pt-BR" instead of "en", writes the column beside it`,
		Node: func() h.Node { return localeComparison(false) },
	})
	add("en", Demo{
		Name:  "ui-indicadores",
		Title: "Four numbers and the drawings beside them, with no chart library",
		Source: `ui.Grid(
	ui.Card(ui.CardContent(ui.Stat("Open", "1,204", ui.StatHint("+38 this week")), ui.Sparkline(weekly, ui.SparkOpts{}))),
	ui.Card(ui.CardHeader(ui.CardTitle("Documents by type")), ui.CardContent(ui.Bars(data, ui.ChartTitle("Documents by type")))),
	ui.Card(ui.CardHeader(ui.CardTitle("Share of the month")), ui.CardContent(ui.Donut(data, ui.ChartTitle("Share of the month")))),
	ui.Card(ui.CardContent(ui.Stat("Avg. response", "2 h 5 min"), ui.SparklineTitle(weekly, ui.SparkOpts{Width: 160}, ui.ChartTitle("Response time, 7 days")))),
)`,
		Node: func() h.Node { return chartsDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-ao-vivo",
		Title: "A cell that refreshes itself",
		Source: `h.Div(h.ID("queue"), ui.Poll("6s", "/jobs/queue/status"),
	ui.Stat("Jobs in queue", "3"),
)
// GET /jobs/queue/status answers Ctx.Fragment with the same element id;
// ui.LiveScript(c) on the layout is what turns the automatic swap on.
ui.On("queue:changed", "/jobs/queue/status")  // wakes on an SSE event too
ui.Live("/events")                            // opened once, in the layout`,
		Node: func() h.Node { return liveDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-auditoria",
		Title: "Who did what, in a DataTable",
		Source: `records, total := auditoria.Search(q)
return ui.AuditTable(c, records, ui.AuditOpts{
	Params:  q.ListParams,
	Total:   total,
	Actions: auditoria.Actions(),
	Export:  "/audit/csv",
}), nil`,
		Node: func() h.Node { return auditDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-chaves-api",
		Title: "The secret, once, and the list that never repeats it",
		Source: `k, secret, err := Keys.Issue(c, f.Name, f.Scopes, 0)
if err != nil {
	return err
}
return c.Render(200, ui.SecretOnce(c, secret))
// ...
return ui.APIKeysTable(c, rows, ui.APIKeysOpts{Revoke: "/keys/revoke"})`,
		Node: func() h.Node { return apiKeysDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-uso-api",
		Title: "How many calls, from where, and when they stopped",
		Source: `rel, _ := Keys.Usage(c.Context(), auth.UsageQuery{Key: id, Since: thirty})
ui.APIUsage(c, ui.APIUsageData{
	Total: rel.Total, Errors: rel.Errors, Last: rel.Last,
	Days: rel.ByDay, Routes: rel.ByRoute,
}, ui.APIUsageOpts{Days: 30})`,
		Node: func() h.Node { return apiUsageDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-permissoes",
		Title: "Role × module × level, as a form",
		Source: `ui.PolicyGrid(access.Policy, ui.PolicyGridOpts{
	Action: "/admin/permissions",
	CSRF:   trilha.CSRFInput(c),
	Labels: map[string]string{"docs": "Documents"},
})`,
		Node: func() h.Node { return policyGridDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-configuracoes",
		Title: "One field per field of the struct, with validation built in",
		Source: `var Cfg = trilha.NewSettings("assistant", Assistant{Temperature: 0.7, Tools: true})

func Page(c *trilha.Ctx) (h.Node, error) { return ui.SettingsForm(c, Cfg, nil), nil }
func POST(c *trilha.Ctx) error           { return Cfg.Update(c) }`,
		Node: func() h.Node { return settingsFormDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-aprovacoes",
		Title: "The queue that waits for a person",
		Source: `ui.Inbox(c, rows, ui.InboxOpts{Decide: "/admin/approvals", CSRF: trilha.CSRFInput(c)})
ui.InboxBadge(len(pending))   // the number on a menu item; zero draws nothing`,
		Node: func() h.Node { return inboxDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-prazos",
		Title: "What is due, when, and what already ran out",
		Source: `summary := trilha.Deadlines(items, trilha.DeadlineOpts{Now: time.Now().In(c.Location())})

ui.DeadlineCards(c, summary)
ui.DeadlineList(c, items, ui.DeadlineListOpts{Limit: 10, More: "/deadlines"})
ui.DeadlineBadge(c, summary.Overdue)`,
		Node: func() h.Node { return deadlineDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-versoes",
		Title: "Who published what, and what actually changed",
		Source: `n, _ := Models.Save(c, id, m, "adjusted")
_ = Models.Publish(c, id, n)

ui.VersionList(c, rows, ui.VersionOpts{Restore: "/admin/models/1/restore", CSRF: trilha.CSRFInput(c)})
// row.Changed = ui.Changed(before, after)`,
		Node: func() h.Node { return versionListDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-tarefas",
		Title: "A bar that stops on its own, and the list of what ran",
		Source: `if c.Fragment() == "task" {
	return ui.TaskProgress(c, app.Tasks, id), nil
}
// ...
ui.TaskTable(c, tasks, ui.TaskTableOpts{Retry: "/tasks/retry", CSRF: trilha.CSRFInput(c)})`,
		Node: func() h.Node { return taskDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-webhooks",
		Title: "What this app tells the outside, and how each delivery went",
		Source: `ui.WebhooksPanel(c, subs, deliveries, ui.WebhooksOpts{
	Action: "/webhooks", CSRF: trilha.CSRFInput(c),
	Events: app.Hooks.Events(), Secret: webhook.TakeSecret(c),
})`,
		Node: func() h.Node { return webhooksDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-conexoes",
		Title: "The list by kind, the badge of the last test, and the form",
		Source: `ui.ConnectionsPanel(c, connections.Connections, ui.ConnectionsOpts{
	Path: "/admin/connections", CSRF: trilha.CSRFInput(c), Editing: editing, Errors: errs,
})`,
		Node: func() h.Node { return connectionsDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-avisos-csv",
		Title: "The note the import leaves, and the cell that did not pass",
		Source: `res, err := trilha.BindCSV(up, &rows)
if !res.OK() {
	return c.Render(422, page(ui.CSVErrors(c, res, ui.CSVErrorsOpts{
		Action: ui.ButtonLink("/import", h.Text("Choose another file")),
	})))
}
c.Flash(ui.FlashSuccess, "3 rows imported, 2 rejected")`,
		Node: func() h.Node { return flashesCSVDemo(false) },
	})
	add("en", Demo{
		Name:  "ui-gravador",
		Title: "Record at the counter and post the audio to the route",
		Source: `ui.Recorder(c, ui.RecorderOpts{
	Action: "/api/voice", Target: "answer", MaxSeconds: 60,
})
ui.RecorderScript(c)
ui.UploadScript(c)`,
		Node: func() h.Node { return recorderDemo(false) },
	})
	add("en", Demo{
		Name:  "public-lookup",
		Title: "Lookup by code: the form and the timeline",
		Source: `if !trilha.HasCheckDigit(codigo) {
	return naoEncontrado(c) // the same answer as "no such code", and no query
}
reg, err := consulta.Buscar(c.Request().Context(), codigo, fator)
if err != nil {
	return naoEncontrado(c)
}
return c.Render(200, ui.Steps(passos, len(passos)))`,
		Node: func() h.Node { return publicLookupDemo(false) },
	})
}
