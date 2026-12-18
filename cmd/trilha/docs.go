package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/emersonjoe/trilha/site/manual"
)

// cmdDocs prints the documentation of this version, embedded in the binary
// (spec 195): no network, and no chance of reading the page of a release you
// do not have.
func cmdDocs(args []string) error { return docsTo(os.Stdout, args) }

// docsTo is cmdDocs with the writer given, for the tests. The language flag
// may stand anywhere, as in `trilha add` (#254); the rest is the topic.
func docsTo(w io.Writer, args []string) error {
	locale := lang
	var words []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--lang" || a == "-lang":
			if i+1 >= len(args) {
				return fmt.Errorf(t("docs lang"), "")
			}
			i++
			a = "--lang=" + args[i]
			fallthrough
		case strings.HasPrefix(a, "--lang=") || strings.HasPrefix(a, "-lang="):
			v := a[strings.Index(a, "=")+1:]
			if v != "en" && v != "pt" {
				return fmt.Errorf(t("docs lang"), v)
			}
			locale = v
		default:
			words = append(words, a)
		}
	}
	topic := strings.TrimSpace(strings.Join(words, " "))
	if topic == "" {
		return docsIndex(w, locale)
	}
	page, candidates := manual.Find(topic, locale)
	if page.Path != "" {
		_, err := io.WriteString(w, page.Markdown())
		return err
	}
	if len(candidates) > 0 {
		var list strings.Builder
		for _, c := range candidates {
			fmt.Fprintf(&list, "\n  %-36s %s", c.Path, c.Title)
		}
		return fmt.Errorf(t("docs ambiguous"), topic, list.String())
	}
	hits := manual.Search(topic, locale, 15)
	if len(hits) == 0 {
		return fmt.Errorf(t("docs none"), topic)
	}
	fmt.Fprintf(w, t("docs search head")+"\n", topic)
	for _, h := range hits {
		fmt.Fprintf(w, "  %-36s %s — %s\n", h.Path, h.Title, h.Description)
	}
	return nil
}

func docsIndex(w io.Writer, locale string) error {
	pages := manual.Pages(locale)
	fmt.Fprintf(w, t("docs index head")+"\n", version, locale, len(pages))
	section := ""
	for _, p := range pages {
		if p.Section != section {
			section = p.Section
			fmt.Fprintf(w, "\n%s\n", section)
		}
		fmt.Fprintf(w, "  %-36s %s\n", p.Path, p.Title)
	}
	return nil
}
