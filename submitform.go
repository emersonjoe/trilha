package trilha

import (
	"bytes"
	"html"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// WithFormCSRF sends the CSRF cookie the client holds and no header, which is
// what a browser does with a plain <form method="post">: the token has to come
// in the body, from the field the page rendered. A form written without
// CSRFInput answers 403 here as it does on the screen, where the default —
// the token in the X-CSRF-Token header — would let it through. SubmitForm
// already sends this way.
func WithFormCSRF() TestOption { return func(o *testOptions) { o.formCSRF = true } }

// SubmitForm submits a form of a page the client received, as the browser
// would: it finds the <form> matching sel in res, takes the fields the HTML
// carries — hidden ones included, with the value the server wrote — puts
// values over them, and sends the result to the form's own action, by its own
// method, with no X-CSRF-Token header. A form without its CSRF field is
// refused with 403, exactly as on the screen (#337).
//
//	page := c.Get("/blog/novo").WantStatus(200)
//	c.SubmitForm(page, "#novo", url.Values{"titulo": {"Olá"}}).WantStatus(303)
//
// sel is the compound selector the snapshot assertions use (form, #id,
// .class, [action=/x]); it has to match exactly one form. A name in values the
// form has no enabled control for stops the test, because nobody could have
// typed it. The browser's own validation (required, pattern) does not run, a
// submit button is sent only when values names it, and what a script would add
// to the form is not there.
func (c *TestClient) SubmitForm(res *TestResponse, sel string, values url.Values, opts ...TestOption) *TestResponse {
	c.t.Helper()
	s, err := parseSelector(sel)
	if err != nil {
		c.t.Fatalf("trilha: SubmitForm: %v", err)
		return nil
	}
	forms := parseForms(res.Body.String())
	var found []*htmlForm
	for _, f := range forms {
		if s.match(f.el) {
			found = append(found, f)
		}
	}
	if len(found) != 1 {
		have := make([]string, len(forms))
		for i, f := range forms {
			have[i] = f.el.String()
		}
		c.t.Fatalf("trilha: SubmitForm: %q matches %d forms, want 1; the page has: %s\n%s",
			sel, len(found), strings.Join(have, ", "), res.snippet())
		return nil
	}
	f := found[0]

	for _, name := range sortedValueKeys(values) {
		if !f.names[name] {
			c.t.Fatalf("trilha: SubmitForm: the form %s has no enabled control named %q; it has: %s",
				f.el, name, strings.Join(sortedBoolKeys(f.names), ", "))
			return nil
		}
	}
	form := url.Values{}
	for name, vs := range f.values {
		form[name] = append([]string(nil), vs...)
	}
	for name, vs := range values {
		if len(vs) == 0 { // unchecks a box, clears a select
			delete(form, name)
			continue
		}
		form[name] = append([]string(nil), vs...)
	}

	// The action is resolved against the address of the page, so "", "?x=1"
	// and "../y" mean what they mean on the screen.
	action, err := url.Parse(strings.TrimSpace(f.el.attr("action")))
	if err != nil {
		c.t.Fatalf("trilha: SubmitForm: action of %s: %v", f.el, err)
		return nil
	}
	target := res.Request.URL.ResolveReference(action)
	target.Fragment = ""

	switch method := strings.ToUpper(strings.TrimSpace(f.el.attr("method"))); method {
	case http.MethodPost:
		body := WithForm(form)
		if strings.EqualFold(f.el.attr("enctype"), "multipart/form-data") {
			body = withMultipart(form)
		}
		return c.Request(http.MethodPost, target.String(), append([]TestOption{body, WithFormCSRF()}, opts...)...)
	case "DIALOG":
		c.t.Fatalf("trilha: SubmitForm: %s closes a dialog; the browser sends nothing", f.el)
		return nil
	default: // GET, and any method HTML does not know
		target.RawQuery = form.Encode()
		return c.Request(http.MethodGet, target.String(), opts...)
	}
}

func withMultipart(form url.Values) TestOption {
	return func(o *testOptions) {
		o.body = func(TestingT) (string, []byte) {
			var b bytes.Buffer
			w := multipart.NewWriter(&b)
			for _, name := range sortedValueKeys(form) {
				for _, v := range form[name] {
					_ = w.WriteField(name, v)
				}
			}
			_ = w.Close()
			return w.FormDataContentType(), b.Bytes()
		}
	}
}

// htmlForm is a form of a page: the values it submits untouched, and every
// name one of its enabled controls answers for.
type htmlForm struct {
	el     element
	values url.Values
	names  map[string]bool
}

// parseForms reads the forms of a document with their controls, including the
// ones outside that point at it with form="id".
func parseForms(doc string) []*htmlForm {
	els := parseElements(doc)
	var forms []*htmlForm
	byID := map[string]*htmlForm{}
	for _, el := range els {
		if el.tag == "form" {
			f := &htmlForm{el: el, values: url.Values{}, names: map[string]bool{}}
			forms = append(forms, f)
			if id := el.attr("id"); id != "" && byID[id] == nil {
				byID[id] = f
			}
		}
	}

	var open *htmlForm
	next := 0
	disabled := 0 // depth inside the outermost <fieldset disabled>
	var sel *selectState
	for i, el := range els {
		switch el.tag {
		case "form":
			open = forms[next]
			next++
			continue
		case "/form":
			open = nil
			continue
		case "fieldset":
			if _, off := el.attrs["disabled"]; off || disabled > 0 {
				disabled++
			}
			continue
		case "/fieldset":
			if disabled > 0 {
				disabled--
			}
			continue
		case "option":
			if sel != nil {
				sel.add(el, textAfter(doc, els, i))
			}
			continue
		case "/select":
			sel.close()
			sel = nil
			continue
		case "input", "textarea", "select", "button":
		default:
			continue
		}

		owner := open
		if id, ok := el.attrs["form"]; ok {
			owner = byID[id]
		}
		name := el.attr("name")
		if _, off := el.attrs["disabled"]; off || disabled > 0 || owner == nil || name == "" {
			continue
		}
		switch el.tag {
		case "select":
			_, multiple := el.attrs["multiple"]
			sel = &selectState{form: owner, name: name, multiple: multiple}
			owner.names[name] = true
		case "textarea":
			owner.names[name] = true
			// The parser drops one newline right after the tag.
			owner.values.Add(name, strings.TrimPrefix(textAfter(doc, els, i), "\n"))
		case "button":
			if t := strings.ToLower(el.attr("type")); t != "button" && t != "reset" {
				owner.names[name] = true
			}
		case "input":
			switch strings.ToLower(el.attr("type")) {
			case "button", "reset", "image":
			case "submit", "file":
				owner.names[name] = true
			case "checkbox", "radio":
				owner.names[name] = true
				if _, on := el.attrs["checked"]; on {
					v, ok := el.attrs["value"]
					if !ok {
						v = "on"
					}
					owner.values.Add(name, v)
				}
			default:
				owner.names[name] = true
				owner.values.Add(name, el.attr("value"))
			}
		}
	}
	return forms
}

type selectState struct {
	form     *htmlForm
	name     string
	multiple bool
	first    *string
	chosen   []string
}

func (s *selectState) add(el element, text string) {
	if _, off := el.attrs["disabled"]; off {
		return
	}
	v, ok := el.attrs["value"]
	if !ok {
		v = strings.Join(strings.Fields(text), " ")
	}
	if s.first == nil {
		s.first = &v
	}
	if _, on := el.attrs["selected"]; on {
		s.chosen = append(s.chosen, v)
	}
}

// close settles what the select submits: a single one with nothing marked
// sends its first option, a multiple one sends nothing.
func (s *selectState) close() {
	switch {
	case s == nil:
	case s.multiple:
		for _, v := range s.chosen {
			s.form.values.Add(s.name, v)
		}
	case len(s.chosen) > 0:
		s.form.values.Add(s.name, s.chosen[len(s.chosen)-1])
	case s.first != nil:
		s.form.values.Add(s.name, *s.first)
	}
}

// textAfter is the text between the element at i and the next tag.
func textAfter(doc string, els []element, i int) string {
	start := els[i].end
	n := strings.IndexByte(doc[start:], '<')
	if n < 0 {
		n = len(doc) - start
	}
	return html.UnescapeString(doc[start : start+n])
}

func sortedValueKeys(v url.Values) []string {
	keys := make(map[string]bool, len(v))
	for k := range v {
		keys[k] = true
	}
	return sortedBoolKeys(keys)
}

func sortedBoolKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
