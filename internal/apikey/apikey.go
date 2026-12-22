// Package apikey decides who an HTTP request is from by its X-Api-Key header: the user key (the assistant backend,
// for business users) or one developer key each.
package apikey

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"luma-mcp/internal/core"
)

// Header carries the key of every request to /mcp.
const Header = "X-Api-Key"

const minKeyLength = 16

type Caller struct {
	Audience core.Audience
	Person   string
}

type entry struct {
	caller Caller
	key    []byte
}

type Keys struct{ entries []entry }

// New from MCP_USER_API_KEY and MCP_DEVELOPER_API_KEYS ("name:key" or a bare key each). At least one is required,
// each 16 characters or more and all different: the knowledge describes internal systems, and the key decides who asks.
func New(userKey string, developerKeys []string) (*Keys, error) {
	k := &Keys{}
	seen := map[string]bool{}
	add := func(c Caller, key string) error {
		if len(key) < minKeyLength {
			return errors.New("every API key must be 16 characters or more")
		}
		if seen[key] {
			return errors.New("every API key must be different")
		}
		seen[key] = true
		k.entries = append(k.entries, entry{caller: c, key: []byte(key)})
		return nil
	}
	if userKey != "" {
		if err := add(Caller{Audience: core.User}, userKey); err != nil {
			return nil, err
		}
	}
	for _, d := range developerKeys {
		person, key := "", d
		if name, rest, ok := strings.Cut(d, ":"); ok && name != "" {
			person, key = name, rest
		}
		if err := add(Caller{Audience: core.Developer, Person: person}, key); err != nil {
			return nil, err
		}
	}
	if len(k.entries) == 0 {
		return nil, errors.New("set MCP_USER_API_KEY and/or MCP_DEVELOPER_API_KEYS for HTTP")
	}
	return k, nil
}

// CallerOf compares the X-Api-Key header in constant time against every key.
func (k *Keys) CallerOf(r *http.Request) (Caller, bool) {
	given := []byte(strings.TrimSpace(r.Header.Get(Header)))
	var (
		found Caller
		ok    bool
	)
	for _, e := range k.entries {
		if subtle.ConstantTimeCompare(given, e.key) == 1 {
			found, ok = e.caller, true
		}
	}
	return found, ok
}

// Audiences summarizes what the keys serve, for the startup log.
func (k *Keys) Audiences() (users, developers int) {
	for _, e := range k.entries {
		if e.caller.Audience == core.User {
			users++
		} else {
			developers++
		}
	}
	return users, developers
}

type ctxKey struct{}

// Require answers 401 to a request without a known key and passes the caller on in its context.
func (k *Keys) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := k.CallerOf(r)
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"missing or unknown X-Api-Key"}`))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, c)))
	})
}

// FromContext is the caller Require put there.
func FromContext(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(ctxKey{}).(Caller)
	return c, ok
}
