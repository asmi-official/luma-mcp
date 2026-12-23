package lumactx

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"luma-mcp/internal/core"
)

const (
	secret = "0123456789abcdef0123456789abcdef-luma"
	owner  = "c43d53c4-20e5-422e-8556-87dbe7609d12"
)

var now = time.Unix(1_800_000_000, 0)

// sign makes a token the way Luma's backend does.
func sign(t *testing.T, header, claims map[string]any, key string) string {
	t.Helper()
	h, _ := json.Marshal(header)
	c, _ := json.Marshal(claims)
	unsigned := b64.EncodeToString(h) + "." + b64.EncodeToString(c)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(unsigned))
	return unsigned + "." + b64.EncodeToString(mac.Sum(nil))
}

func good() map[string]any {
	return map[string]any{"iss": "luma-backend", "aud": "luma-mcp", "owner_id": owner, "env": "prod",
		"email": "owner@toko.id", "iat": now.Unix(), "exp": now.Add(2 * time.Minute).Unix()}
}

var hs256 = map[string]any{"alg": "HS256", "typ": "JWT"}

func TestVerify(t *testing.T) {
	s, err := Verify(sign(t, hs256, good(), secret), secret, now)
	if err != nil || s != (core.Signed{OwnerID: owner, Env: core.EnvProd, Email: "owner@toko.id"}) {
		t.Fatalf("good token: %+v %v", s, err)
	}

	with := func(k string, v any) map[string]any {
		c := good()
		if v == nil {
			delete(c, k)
		} else {
			c[k] = v
		}
		return c
	}
	for name, c := range map[string]struct {
		token string
		want  string
	}{
		"other secret":     {sign(t, hs256, good(), secret+"x"), "bad signature"},
		"alg none":         {sign(t, map[string]any{"alg": "none"}, good(), secret), "HS256"},
		"expired":          {sign(t, hs256, with("exp", now.Add(-time.Minute).Unix()), secret), "expired"},
		"future":           {sign(t, hs256, with("iat", now.Add(time.Hour).Unix()), secret), "future"},
		"too long":         {sign(t, hs256, with("exp", now.Add(time.Hour).Unix()), secret), "longer"},
		"other audience":   {sign(t, hs256, with("aud", "someone-else"), secret), "audience"},
		"owner not a uuid": {sign(t, hs256, with("owner_id", "owner-1"), secret), "uuid"},
		"no owner":         {sign(t, hs256, with("owner_id", nil), secret), "uuid"},
		"bad env":          {sign(t, hs256, with("env", "staging"), secret), "env"},
		"no exp":           {sign(t, hs256, with("exp", nil), secret), "exp"},
		"garbage":          {"abc", "JWT"},
		"claims tampered": {func() string {
			tok := strings.Split(sign(t, hs256, good(), secret), ".")
			other, _ := json.Marshal(with("owner_id", "00000000-0000-0000-0000-000000000001"))
			return tok[0] + "." + b64.EncodeToString(other) + "." + tok[2]
		}(), "bad signature"},
	} {
		if _, err := Verify(c.token, secret, now); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

func TestMiddleware(t *testing.T) {
	var got *core.Signed
	h := Middleware(secret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s, ok := FromContext(r.Context()); ok {
			got = &s
		}
	}))
	serve := func(token string) int {
		got = nil
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		if token != "" {
			r.Header.Set(Header, token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	c := good()
	c["iat"], c["exp"] = time.Now().Unix(), time.Now().Add(time.Minute).Unix()
	if code := serve(sign(t, hs256, c, secret)); code != 200 || got == nil || got.OwnerID != owner {
		t.Errorf("valid token: %d %+v", code, got)
	}
	if code := serve(sign(t, hs256, c, "wrong-secret-0123456789abcdef0123")); code != 401 || got != nil {
		t.Errorf("forged token: %d %+v", code, got)
	}
	if code := serve(""); code != 200 || got != nil {
		t.Errorf("no token: %d %+v", code, got)
	}
	// no secret: tokens are not read
	if Middleware("", http.NotFoundHandler()) == nil {
		t.Error("nil handler")
	}
}
