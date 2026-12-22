package apikey

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"luma-mcp/internal/core"
)

func TestNewValidates(t *testing.T) {
	long := "0123456789abcdef"
	cases := map[string]struct {
		user string
		devs []string
	}{
		"none":      {"", nil},
		"short":     {"short", nil},
		"duplicate": {long, []string{"budi:" + long}},
	}
	for name, c := range cases {
		if _, err := New(c.user, c.devs); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestCallerOf(t *testing.T) {
	keys, err := New("user-key-0123456789ab", []string{"budi:dev-key-budi-012345", "dev-key-anon-01234567"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		header, value string
		want          Caller
		ok            bool
	}{
		{Header, "user-key-0123456789ab", Caller{Audience: core.User}, true},
		{"x-api-key", "dev-key-budi-012345", Caller{Audience: core.Developer, Person: "budi"}, true},
		{Header, "dev-key-anon-01234567", Caller{Audience: core.Developer}, true},
		{Header, "budi:dev-key-budi-012345", Caller{}, false},
		{Header, "", Caller{}, false},
		// the Authorization header is not read
		{"Authorization", "Bearer user-key-0123456789ab", Caller{}, false},
		{"Authorization", "user-key-0123456789ab", Caller{}, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		if c.value != "" {
			r.Header.Set(c.header, c.value)
		}
		got, ok := keys.CallerOf(r)
		if ok != c.ok || got != c.want {
			t.Errorf("%s: %q: got %+v %v, want %+v %v", c.header, c.value, got, ok, c.want, c.ok)
		}
	}
}

func TestRequire(t *testing.T) {
	keys, _ := New("user-key-0123456789ab", nil)
	h := keys.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, ok := FromContext(r.Context()); !ok || c.Audience != core.User {
			t.Errorf("caller = %+v %v", c, ok)
		}
	}))
	for key, want := range map[string]int{"user-key-0123456789ab": 200, "wrong-key-0123456789": 401} {
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		r.Header.Set(Header, key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: %d, want %d", key, w.Code, want)
		}
	}
}
