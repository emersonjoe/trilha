package trilha

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestStatusOf(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{nil, 200},
		{ErrNotFound, 404},
		{fmt.Errorf("wrap: %w", ErrNotFound), 404},
		{Errorf(422, "bad %s", "x"), 422},
		{errors.New("boom"), 500},
	}
	for _, c := range cases {
		if got := statusOf(c.err); got != c.want {
			t.Errorf("statusOf(%v)=%d want %d", c.err, got, c.want)
		}
	}
}

func TestRedirect(t *testing.T) {
	var re *RedirectError
	if err := Redirect("/x"); !errors.As(err, &re) || re.Code != http.StatusSeeOther || re.URL != "/x" {
		t.Fatalf("unexpected %v", err)
	}
	if err := RedirectCode("/y", 301); !errors.As(err, &re) || re.Code != 301 {
		t.Fatalf("unexpected %v", err)
	}
	if got := Errorf(418, "teapot").Error(); got != "trilha: 418 teapot" {
		t.Fatal(got)
	}
}

// The cause an HTTPError wraps is for the app: errors.Is/As/Unwrap reach it, and
// neither Error() nor the answer to the client carries it.
func TestHTTPErrorCauseIsForTheAppOnly(t *testing.T) {
	cause := errors.New("secret detail from upstream")
	a := New(Config{Logger: quiet()})
	a.Register(Route{Pattern: "/x", Kind: KindPage, Methods: map[string]HandlerFunc{
		"GET": func(c *Ctx) error { return &HTTPError{Code: 401, Message: "could not authenticate", Err: cause} },
	}})
	rec := get(t, a, "GET", "/x", "", map[string]string{"Accept": "text/html"})
	if rec.Code != 401 || strings.Contains(rec.Body.String(), "secret detail") {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	err := error(&HTTPError{Code: 401, Message: "m", Err: cause})
	if !errors.Is(err, cause) || errors.Unwrap(err) != cause {
		t.Fatal("cause not reachable")
	}
	if strings.Contains(err.Error(), "secret detail") {
		t.Fatalf("Error() leaks the cause: %q", err.Error())
	}
}
