package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha"
)

// A página leva a ilha, o pedaço que ela importa e o que só o clique carrega,
// todos com a versão do conteúdo: depois de um deploy ninguém mistura metades.
func TestAIlhaEOsPedacosSaemVersionados(t *testing.T) {
	t.Setenv("TRILHA_ENV", "prod")
	t.Setenv("TRILHA_SECRET", strings.Repeat("s", 40))
	c := trilha.NewTestClient(t, newApp())
	body := c.Get("/").WantStatus(200).WantContains(`data-trilha-island="/islands/cena.js?v=`).Body.String()

	m := regexp.MustCompile(`<script type="importmap"[^>]*>(.*?)</script>`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("sem import map")
	}
	var mapa struct{ Imports map[string]string }
	if err := json.Unmarshal([]byte(m[1]), &mapa); err != nil {
		t.Fatal(err)
	}
	achou := map[string]bool{}
	for de, para := range mapa.Imports {
		if !strings.HasPrefix(para, de+"?v=") {
			t.Errorf("%s → %s", de, para)
		}
		c.Get(para).WantStatus(200).
			WantHeader("Content-Type", "text/javascript; charset=utf-8").
			WantHeader("Cache-Control", "public, max-age=31536000, immutable")
		for _, tipo := range []string{"chunk-", "luz-"} {
			achou[tipo] = achou[tipo] || strings.HasPrefix(de, "/islands/"+tipo)
		}
	}
	if !achou["chunk-"] || !achou["luz-"] {
		t.Errorf("faltam pedaços no mapa: %v", mapa.Imports)
	}
}
