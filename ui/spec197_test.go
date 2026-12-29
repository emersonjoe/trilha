package ui

import (
	"regexp"
	"strings"
	"testing"
)

// #335 — in oklch, transparent has no hue and a low-chroma colour loses its
// own: the mix is drawn at hue 0, which is pink. In srgb the mix is the colour
// with another alpha, and nothing else.
func TestMixWithTransparentKeepsTheHue(t *testing.T) {
	css := string(Asset("ui.css"))
	if bad := regexp.MustCompile(`color-mix\(in (oklch|hsl|hwb|lch)\b[^;]*transparent[^;]*;`).FindAllString(css, -1); len(bad) > 0 {
		t.Fatalf("mixes with transparent in a polar space:\n%s", strings.Join(bad, "\n"))
	}
	if !strings.Contains(cssRule(t, ".ui-header"), "color-mix(in srgb, var(--background) 85%, transparent)") {
		t.Fatal("the header is no longer the translucent background")
	}
}

// #336 — one rule for every class, and no patch per class left behind.
func TestHiddenBeatsEveryDisplay(t *testing.T) {
	rule := cssRule(t, `[hidden]:not([hidden="until-found" i])`)
	if !strings.Contains(rule, "display: none !important") {
		t.Fatalf("hidden loses to the classes that declare display: %q", rule)
	}
	if bad := regexp.MustCompile(`(?m)^\.ui-[\w-]+\[hidden\].*$`).FindAllString(string(Asset("ui.css")), -1); len(bad) > 0 {
		t.Fatalf("patches per class, covered by the one rule:\n%s", strings.Join(bad, "\n"))
	}
}
