package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
)

// The OAuth server Claude needs to connect: one owner, who signs in with the password made at install time.
// Claude registers itself (RFC 7591) as a public client. There is nothing to store for that, because a code only ever
// goes to Claude's own callback or to a loopback address, and only with PKCE.
const (
	clientID      = "claude"
	claudeWeb     = "https://claude.ai/api/mcp/auth_callback"
	codeTTL       = 2 * time.Minute
	accessTTL     = time.Hour
	refreshTTL    = 30 * 24 * time.Hour
	maxFailures   = 10
	failureWindow = 15 * time.Minute
)

type authServer struct {
	publicURL   string // https://host, without a slash at the end
	password    string
	secret      []byte
	sessionFile string
	now         func() time.Time

	mu       sync.Mutex
	codes    map[string]pendingCode
	refresh  map[string]time.Time // sha256 of a refresh token -> expiry
	failures []time.Time
}

type pendingCode struct {
	redirectURI, challenge string
	expires                time.Time
}

func newAuthServer(publicURL, password, secret, sessionFile string) (*authServer, error) {
	u, err := url.Parse(publicURL)
	if err != nil || u.Host == "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "https" && !isLoopback(u.Hostname())) {
		return nil, fmt.Errorf("VPS_MCP_PUBLIC_URL must be https://<domain>, got %q", publicURL)
	}
	if len(password) < 24 || len(secret) < 32 {
		return nil, errors.New("VPS_MCP_PASSWORD (24+) and VPS_MCP_SECRET (32+) are missing or too short")
	}
	s := &authServer{publicURL: strings.TrimSuffix(publicURL, "/"), password: password, secret: []byte(secret), sessionFile: sessionFile,
		now: time.Now, codes: map[string]pendingCode{}, refresh: map[string]time.Time{}}
	raw, err := os.ReadFile(sessionFile)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.refresh); err != nil {
		return nil, fmt.Errorf("%s: %w", sessionFile, err)
	}
	return s, nil
}

func (s *authServer) resource() string { return s.publicURL + "/mcp" }
func (s *authServer) metadataURL() string {
	return s.publicURL + "/.well-known/oauth-protected-resource"
}

func (s *authServer) register(mux *http.ServeMux) {
	resource := func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"resource": s.resource(), "authorization_servers": []string{s.publicURL}, "bearer_methods_supported": []string{"header"},
		})
	}
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", resource)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp", resource)
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"issuer":                                s.publicURL,
			"authorization_endpoint":                s.publicURL + "/authorize",
			"token_endpoint":                        s.publicURL + "/token",
			"registration_endpoint":                 s.publicURL + "/register",
			"response_types_supported":              []string{"code"},
			"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
			"code_challenge_methods_supported":      []string{"S256"},
			"token_endpoint_auth_methods_supported": []string{"none"},
		})
	})
	mux.HandleFunc("POST /register", s.handleRegister)
	mux.HandleFunc("GET /authorize", s.handleAuthorize)
	mux.HandleFunc("POST /authorize", s.handleAuthorize)
	mux.HandleFunc("POST /token", s.handleToken)
}

func isLoopback(host string) bool { return host == "localhost" || host == "127.0.0.1" }

// allowedRedirect accepts Claude's hosted callback, and Claude Code's loopback callback on any port.
func allowedRedirect(raw string) bool {
	if raw == claudeWeb {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "http" && isLoopback(u.Hostname()) && u.Path == "/callback" &&
		u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

func (s *authServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RedirectURIs []string `json:"redirect_uris"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil || len(body.RedirectURIs) == 0 {
		oauthError(w, "invalid_client_metadata")
		return
	}
	for _, uri := range body.RedirectURIs {
		if !allowedRedirect(uri) {
			oauthError(w, "invalid_redirect_uri")
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id": clientID, "redirect_uris": body.RedirectURIs, "token_endpoint_auth_method": "none",
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"},
	})
}

var loginPage = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="id"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Kontrol VPS</title>
<style>body{font:16px/1.5 system-ui;max-width:26rem;margin:12vh auto;padding:0 1.25rem;color:#1c1c1c}
input,button{font:inherit;width:100%;box-sizing:border-box;padding:.65rem;margin-top:.5rem;border:1px solid #999;border-radius:.4rem}
button{background:#1c1c1c;color:#fff;border:0;margin-top:1rem}.error{color:#b00020}</style>
<h1>Kontrol VPS</h1>
<p>Claude akan bisa melihat status dan log, me-restart, dan me-rollback container yang diizinkan di VPS ini.</p>
<p>Setelah masuk, akses dikirim ke <strong>{{.Host}}</strong>.{{if .Loopback}} Lanjutkan hanya kalau kamu sendiri yang sedang menyambungkan Claude Code di komputer ini.{{end}}</p>
{{if .Error}}<p class="error" role="alert">{{.Error}}</p>{{end}}
<form method="post"><label for="password">Kata sandi</label>
<input id="password" name="password" type="password" autocomplete="current-password" required autofocus>
<button>Izinkan</button></form></html>`))

// handleAuthorize shows the password form, and on the right password sends a one-time code to Claude. The request's
// parameters stay in the query, which the form posts back to.
func (s *authServer) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	redirectURI, challenge := q.Get("redirect_uri"), q.Get("code_challenge")
	// checked before anything is sent anywhere: a bad request must not become a redirect
	if q.Get("client_id") != clientID || !allowedRedirect(redirectURI) || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" || len(challenge) != 43 {
		http.Error(w, "Permintaan login tidak valid. Mulai lagi dari Claude.", http.StatusBadRequest)
		return
	}
	if resource := q.Get("resource"); resource != "" && strings.TrimSuffix(resource, "/") != s.resource() {
		http.Error(w, "Alamat server di Claude harus "+s.resource(), http.StatusBadRequest)
		return
	}
	target, _ := url.Parse(redirectURI)
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	page := map[string]any{"Host": target.Host, "Loopback": isLoopback(target.Hostname()), "Error": ""}
	if r.Method == http.MethodGet {
		_ = loginPage.Execute(w, page)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	status, problem := s.checkPassword(r.PostFormValue("password"))
	if problem != "" {
		slog.Warn("login refused", "reason", problem)
		page["Error"] = problem
		w.WriteHeader(status)
		_ = loginPage.Execute(w, page)
		return
	}
	code := rand.Text()
	s.mu.Lock()
	for old, pending := range s.codes {
		if s.now().After(pending.expires) {
			delete(s.codes, old)
		}
	}
	s.codes[code] = pendingCode{redirectURI: redirectURI, challenge: challenge, expires: s.now().Add(codeTTL)}
	s.mu.Unlock()
	slog.Info("login accepted", "redirect_host", target.Host)
	answer := url.Values{"code": {code}, "iss": {s.publicURL}}
	if state := q.Get("state"); state != "" {
		answer.Set("state", state)
	}
	target.RawQuery = answer.Encode()
	http.Redirect(w, r, target.String(), http.StatusSeeOther)
}

func (s *authServer) checkPassword(given string) (int, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recent := s.failures[:0]
	for _, at := range s.failures {
		if s.now().Sub(at) < failureWindow {
			recent = append(recent, at)
		}
	}
	s.failures = recent
	if len(s.failures) >= maxFailures {
		return http.StatusTooManyRequests, "Terlalu banyak percobaan. Coba lagi 15 menit lagi."
	}
	want, got := sha256.Sum256([]byte(s.password)), sha256.Sum256([]byte(given))
	if subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
		s.failures = append(s.failures, s.now())
		return http.StatusUnauthorized, "Kata sandi salah."
	}
	return http.StatusOK, ""
}

func (s *authServer) handleToken(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if r.PostFormValue("client_id") != clientID {
		oauthError(w, "invalid_client")
		return
	}
	switch r.PostFormValue("grant_type") {
	case "authorization_code":
		code := r.PostFormValue("code")
		s.mu.Lock()
		pending, ok := s.codes[code]
		delete(s.codes, code)
		s.mu.Unlock()
		sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		if !ok || s.now().After(pending.expires) || pending.redirectURI != r.PostFormValue("redirect_uri") ||
			subtle.ConstantTimeCompare([]byte(challenge), []byte(pending.challenge)) != 1 {
			oauthError(w, "invalid_grant")
			return
		}
		s.issue(w, "")
	case "refresh_token":
		s.issue(w, r.PostFormValue("refresh_token"))
	default:
		oauthError(w, "unsupported_grant_type")
	}
}

// issue answers with a new access and refresh token; used is the refresh token this replaces, if any.
func (s *authServer) issue(w http.ResponseWriter, used string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if used != "" {
		expires, ok := s.refresh[hashToken(used)]
		if !ok || s.now().After(expires) {
			oauthError(w, "invalid_grant")
			return
		}
	}
	next := rand.Text() + rand.Text()
	updated := map[string]time.Time{hashToken(next): s.now().Add(refreshTTL)}
	for hash, expires := range s.refresh {
		if s.now().Before(expires) && hash != hashToken(used) {
			updated[hash] = expires
		}
	}
	if err := saveJSON(s.sessionFile, updated); err != nil {
		slog.Error("sessions not saved", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	s.refresh = updated
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": s.accessToken(s.now().Add(accessTTL)), "token_type": "Bearer",
		"expires_in": int(accessTTL.Seconds()), "refresh_token": next,
	})
}

// An access token is its expiry signed for this server, so checking one needs no storage.
func (s *authServer) accessToken(expires time.Time) string {
	payload := strconv.FormatInt(expires.Unix(), 10)
	return payload + "." + s.sign(payload)
}

func (s *authServer) sign(payload string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte("access|" + s.resource() + "|" + payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *authServer) verify(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
	payload, signature, _ := strings.Cut(token, ".")
	if !hmac.Equal([]byte(signature), []byte(s.sign(payload))) {
		return nil, auth.ErrInvalidToken
	}
	unix, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		return nil, auth.ErrInvalidToken
	}
	return &auth.TokenInfo{UserID: "owner", Expiration: time.Unix(unix, 0)}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func saveJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(path), ".sessions.tmp")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func oauthError(w http.ResponseWriter, code string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": code})
}
