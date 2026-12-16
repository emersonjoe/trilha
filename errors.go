package trilha

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrNotFound makes the framework respond with 404 using the app's not-found
// page (HTML routes) or a JSON error (API routes).
var ErrNotFound = errors.New("trilha: not found")

// RedirectError is returned by handlers to redirect the client.
type RedirectError struct {
	URL  string
	Code int
	// Reload asks a client that follows redirects in place to load the
	// destination for real (RedirectReload).
	Reload bool
}

func (e *RedirectError) Error() string {
	return fmt.Sprintf("trilha: redirect %d to %s", e.Code, e.URL)
}

// Redirect returns a 303 See Other redirect error (POST → redirect → GET).
//
// It takes a path and refuses an address that leaves the site. That refusal is
// the point: the destination of a redirect almost always came from a form or a
// query string — `?next=` is how somebody gets back to the page that asked
// them to log in — and a redirect that follows it anywhere is an open redirect,
// which is a phishing link on your own domain.
//
// Sanitising instead of refusing is how an open redirect gets written with
// more steps. "//evil.com", "/\evil.com" and "https:/\evil.com" all exist
// because each of them walked past a check somebody thought was enough. What
// passes here is a path: it starts with "/" and does not start with "//" or
// "/\".
//
// To leave the site on purpose, say so:
//
//	return c.RedirectExternal("https://gov.example/pay")
func Redirect(url string) error { return RedirectCode(url, http.StatusSeeOther) }

// RedirectCode returns a redirect error with a custom 3xx status, and refuses
// the same addresses Redirect refuses.
func RedirectCode(url string, code int) error {
	if !localPath(url) {
		return NewHint(ErrRedirectAbsolute,
			fmt.Errorf("trilha: refusing to redirect to %q, which leaves this site", url))
	}
	return &RedirectError{URL: url, Code: code}
}

// RedirectReload is Redirect for when the frame around the content changes —
// login, logout, switching organization or language. Without JavaScript it is
// the same 303. On a fragment the kit would otherwise swap the destination
// into the region and keep the old header and menu (#291); this tells it to
// load the page whole.
func RedirectReload(url string) error {
	err := Redirect(url)
	if re, ok := err.(*RedirectError); ok {
		re.Reload = true
	}
	return err
}

// RedirectExternal redirects to another site. It is a separate function so
// that leaving is written down: a reviewer reading RedirectExternal knows
// somebody meant it, and a reviewer reading Redirect knows nobody could have.
//
// It does not check the address, because there is nothing to check — it is a
// literal in your code, not a value from a request. Handing it something a
// visitor sent is the whole thing Redirect exists to prevent, done on purpose.
func RedirectExternal(url string) error {
	return &RedirectError{URL: url, Code: http.StatusSeeOther}
}

// localPath reports whether url is a path on this site.
//
// The rules are short because every extra rule is a place for a bypass to
// live. A path starts with a single "/" and its second character is not
// another slash or a backslash: "//evil.com" is a protocol-relative URL, and
// browsers read "/\evil.com" as one too. No control character anywhere:
// browsers drop tab, CR and LF before parsing, so "/\t/evil.com" arrives as
// "//evil.com".
func localPath(url string) bool {
	if url == "" || url[0] != '/' {
		return false
	}
	for i := 0; i < len(url); i++ {
		if url[i] < 0x20 || url[i] == 0x7f {
			return false
		}
	}
	if len(url) > 1 && (url[1] == '/' || url[1] == '\\') {
		return false
	}
	return true
}

// HTTPError carries an HTTP status and a message safe to show to the client.
// Err, when set, is the cause behind it: it is for the app and its logs —
// reached with errors.Unwrap or errors.As — and is never sent to the client,
// nor part of Error().
type HTTPError struct {
	Code    int
	Message string
	Err     error
}

// Unwrap returns the cause the app can inspect; the client never sees it.
func (e *HTTPError) Unwrap() error { return e.Err }

func (e *HTTPError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("trilha: %d %s", e.Code, http.StatusText(e.Code))
	}
	return fmt.Sprintf("trilha: %d %s", e.Code, e.Message)
}

// Errorf builds an HTTPError with a formatted client-visible message.
func Errorf(code int, format string, a ...any) error {
	return &HTTPError{Code: code, Message: fmt.Sprintf(format, a...)}
}

// StatusOf reports the HTTP status the framework will send for err. It is what
// app/error.go asks when the page differs by status — a 403 with the app's own
// wording, say — since the page receives the error, not the code.
func StatusOf(err error) int { return statusOf(err) }

// statusOf classifies an error into an HTTP status code.
func statusOf(err error) int {
	var he *HTTPError
	var fe FieldErrors
	var p *Problem
	switch {
	case err == nil:
		return http.StatusOK
	case errors.As(err, &p) && p.Status != 0:
		return p.Status
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.As(err, &fe):
		return http.StatusUnprocessableEntity
	case errors.As(err, &he):
		return he.Code
	case errors.As(err, new(*http.MaxBytesError)):
		// A handler reading the body itself and hitting the limit means the
		// request was too big, not that the app broke.
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}
