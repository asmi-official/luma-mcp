// Package lumactx verifies X-Luma-Context: a short-lived HS256 token Luma's backend signs for every request of a
// user (their business, environment and email). Middleware AI carries it unchanged to this server; it cannot read
// a business from anywhere else, so neither it nor a user can ask for another business's data. With
// LUMA_CONTEXT_SECRET set, a user's business and environment come only from this token, never from plain headers.
//
// Claims (JSON): iss "luma-backend", aud "luma-mcp", owner_id (uuid), env (dev|uat|prod), email (optional), iat, exp.
package lumactx

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"luma-mcp/internal/core"
)

// Header carries the token.
const Header = "X-Luma-Context"

const (
	issuer   = "luma-backend"
	audience = "luma-mcp"
	// a token is for one request: anything that lives longer was not made for that
	maxLifetime = 10 * time.Minute
	// clocks of the two servers may differ a little
	skew = 30 * time.Second
	// MinSecretLength is the shortest LUMA_CONTEXT_SECRET accepted.
	MinSecretLength = 32
)

var (
	b64  = base64.RawURLEncoding
	uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type claims struct {
	Iss     string `json:"iss"`
	Aud     string `json:"aud"`
	OwnerID string `json:"owner_id"`
	Env     string `json:"env"`
	Email   string `json:"email"`
	Iat     int64  `json:"iat"`
	Exp     int64  `json:"exp"`
}

// Verify checks a token's signature and claims and returns what it says.
func Verify(token, secret string, now time.Time) (core.Signed, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return core.Signed{}, errors.New("not a JWT")
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := decode(parts[0], &header); err != nil || header.Alg != "HS256" {
		return core.Signed{}, errors.New("not an HS256 token")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := b64.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return core.Signed{}, errors.New("bad signature")
	}
	var c claims
	if err := decode(parts[1], &c); err != nil {
		return core.Signed{}, errors.New("unreadable claims")
	}
	switch {
	case c.Iss != issuer || c.Aud != audience:
		return core.Signed{}, fmt.Errorf("issuer %q / audience %q: want %s / %s", c.Iss, c.Aud, issuer, audience)
	case c.Exp == 0 || c.Iat == 0:
		return core.Signed{}, errors.New("no iat or exp")
	case now.After(time.Unix(c.Exp, 0).Add(skew)):
		return core.Signed{}, errors.New("expired")
	case time.Unix(c.Iat, 0).After(now.Add(skew)):
		return core.Signed{}, errors.New("issued in the future")
	case time.Duration(c.Exp-c.Iat)*time.Second > maxLifetime:
		return core.Signed{}, fmt.Errorf("lives longer than %s", maxLifetime)
	case !uuid.MatchString(c.OwnerID):
		return core.Signed{}, errors.New("owner_id is not a uuid")
	}
	env, ok := core.ParseEnv(c.Env)
	if !ok {
		return core.Signed{}, fmt.Errorf("env %q: want dev, uat or prod", c.Env)
	}
	return core.Signed{OwnerID: strings.ToLower(c.OwnerID), Env: env, Email: strings.TrimSpace(c.Email)}, nil
}

func decode(part string, v any) error {
	raw, err := b64.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

type ctxKey struct{}

// Middleware verifies the token of a request that has one: a valid one is put in the request's context
// (FromContext), an invalid one is refused with 401, so a client learns at once that its context is wrong. A request
// without one goes on: listing tools needs no business, and the tools refuse what needs one. With no secret,
// tokens are not read at all.
func Middleware(secret string, next http.Handler) http.Handler {
	if secret == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get(Header)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}
		signed, err := Verify(token, secret, time.Now())
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			body, _ := json.Marshal(map[string]string{"error": "invalid " + Header + ": " + err.Error()})
			w.Write(body)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, signed)))
	})
}

// FromContext is the verified context Middleware put there.
func FromContext(ctx context.Context) (core.Signed, bool) {
	s, ok := ctx.Value(ctxKey{}).(core.Signed)
	return s, ok
}
