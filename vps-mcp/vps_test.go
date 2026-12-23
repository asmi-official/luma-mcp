package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const testPassword = "a-long-enough-test-password"

// fakeDocker is one compose app, luma-backend, with the images v1, v2 and v3bad (never healthy) on the VPS.
type fakeDocker struct {
	dir   string
	calls []string
}

func (f *fakeDocker) runningTag() string {
	raw, _ := os.ReadFile(filepath.Join(f.dir, ".env"))
	for line := range strings.Lines(string(raw)) {
		if tag, ok := strings.CutPrefix(strings.TrimSpace(line), "IMAGE_TAG="); ok {
			return tag
		}
	}
	return ""
}

func (f *fakeDocker) run(_ context.Context, args ...string) (string, error) {
	line := strings.Join(args, " ")
	f.calls = append(f.calls, line)
	switch {
	case strings.HasPrefix(line, "inspect") && strings.Contains(line, ".Config.Image"):
		return "ghcr.io/acme/luma:" + f.runningTag() + "\tluma\t" + f.dir + "\t" + f.dir + "/docker-compose.yml\n", nil
	case strings.HasPrefix(line, "inspect"):
		if f.runningTag() == "v3bad" {
			return "restarting unhealthy\n", nil
		}
		return "running healthy\n", nil
	case strings.HasPrefix(line, "image inspect"):
		if !slices.Contains([]string{"v1", "v2", "v3bad"}, line[strings.LastIndex(line, ":")+1:]) {
			return "", errors.New("no such image")
		}
	case strings.HasPrefix(line, "image ls"):
		return "v2\t2026-12-23\nv1\t2026-12-22\n<none>\t2026-12-01\n", nil
	case strings.HasPrefix(line, "logs"):
		return "DB_PASSWORD=hunter2 ready\n", nil
	}
	return "", nil
}

func newTestAgent(t *testing.T) (*agent, *fakeDocker) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write(".env", "IMAGE_TAG=v2\nCONTAINER_PREFIX=luma\n")
	docker := &fakeDocker{dir: dir}
	return &agent{
		containersFile: write("containers.json", `{"luma-backend": ["logs", "restart", "rollback"], "postgres": ["logs"]}`),
		lockFile:       filepath.Join(dir, "deploy.lock"),
		healthTimeout:  time.Minute, poll: time.Millisecond, docker: docker.run,
	}, docker
}

func do(t *testing.T, a *agent, method, target string) (int, string) {
	t.Helper()
	w := httptest.NewRecorder()
	a.routes().ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w.Code, w.Body.String()
}

func TestAgentRefusesWhatIsNotAllowed(t *testing.T) {
	a, docker := newTestAgent(t)
	for _, request := range []string{
		"POST /restart?container=postgres",
		"POST /rollback?container=postgres&tag=v1",
		"POST /restart?container=other",
		"POST /restart?container=--help",
		"POST /rollback?container=luma-backend&tag=--privileged",
		"POST /rollback?container=luma-backend&tag=v1%0AX=1",
		"GET /logs?container=other&lines=10",
		"GET /logs?container=luma-backend&lines=501",
		"GET /logs?container=luma-backend&lines=10&since=--follow",
	} {
		method, target, _ := strings.Cut(request, " ")
		if code, body := do(t, a, method, target); code != http.StatusBadRequest {
			t.Errorf("%s: got %d %s", request, code, body)
		}
	}
	if len(docker.calls) != 0 {
		t.Errorf("docker was called: %v", docker.calls)
	}
}

func TestLogsAreMasked(t *testing.T) {
	a, _ := newTestAgent(t)
	code, body := do(t, a, "GET", "/logs?container=luma-backend&lines=10")
	if code != http.StatusOK || strings.Contains(body, "hunter2") || !strings.Contains(body, "ready") {
		t.Errorf("got %d %s", code, body)
	}
}

func TestRollback(t *testing.T) {
	tests := map[string]struct{ tag, status, message, runs string }{
		"healthy version":   {"v1", "succeeded", "from v2 to v1", "v1"},
		"unhealthy version": {"v3bad", "failed", "v2 runs again and is healthy", "v2"},
		"unknown version":   {"v9", "failed", "not on this VPS", "v2"},
		"same version":      {"v2", "failed", "already runs v2", "v2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, docker := newTestAgent(t)
			_, body := do(t, a, "POST", "/rollback?container=luma-backend&tag="+tt.tag)
			var got job
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatal(err)
			}
			if got.Status != tt.status || !strings.Contains(got.Message, tt.message) {
				t.Errorf("got %s: %s", got.Status, got.Message)
			}
			env, _ := os.ReadFile(filepath.Join(docker.dir, ".env"))
			if want := "IMAGE_TAG=" + tt.runs + "\nCONTAINER_PREFIX=luma\n"; string(env) != want {
				t.Errorf(".env is %q, want %q", env, want)
			}
		})
	}
}

func TestNoActionDuringADeploy(t *testing.T) {
	a, docker := newTestAgent(t)
	f, err := os.Create(a.lockFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"/restart?container=luma-backend", "/rollback?container=luma-backend&tag=v1"} {
		if _, body := do(t, a, "POST", target); !strings.Contains(body, "a deploy is running") {
			t.Errorf("%s: %s", target, body)
		}
	}
	if len(docker.calls) != 0 {
		t.Errorf("docker was called: %v", docker.calls)
	}
}

func TestRedact(t *testing.T) {
	for _, line := range []string{
		`{"password":"SECRETVALUE"}`, `API_KEY=SECRETVALUE`, `Authorization: Bearer SECRETVALUE`, `postgres://luma:SECRETVALUE@db:5432/luma`,
		`key msk_SECRETVALUE`, `eyJhbGciOiJI.SECRETVALUE.SECRETVALUE`, "-----BEGIN PRIVATE KEY-----\nSECRETVALUE\n-----END PRIVATE KEY-----",
		`GET /cb?access_token=SECRETVALUE&x=1`, `refresh_token: 'SECRETVALUE'`,
	} {
		if got := redact(line); strings.Contains(got, "SECRETVALUE") {
			t.Errorf("%q became %q", line, got)
		}
	}
	if line := `2026-12-23 GET /api/products 200 12ms`; redact(line) != line {
		t.Errorf("a normal line changed: %q", redact(line))
	}
}

func newTestServer(t *testing.T) (*httptest.Server, *authServer, *fakeDocker) {
	t.Helper()
	a, docker := newTestAgent(t)
	// a short path: unix socket paths are limited to about 100 bytes
	dir, err := os.MkdirTemp("", "vps")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	agentServer := &http.Server{Handler: a.routes()}
	go func() { _ = agentServer.Serve(listener) }()
	t.Cleanup(func() { _ = agentServer.Close() })

	web := httptest.NewUnstartedServer(nil)
	oauth, err := newAuthServer("http://"+web.Listener.Addr().String(), testPassword, strings.Repeat("s", 32), filepath.Join(dir, "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	web.Config.Handler = newHandler(oauth, newAgentClient(socket))
	web.Start()
	t.Cleanup(web.Close)
	return web, oauth, docker
}

const verifier = "a-code-verifier-that-is-at-least-43-characters-long"

func authorizeURL(base, redirect string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base + "/authorize?" + url.Values{"client_id": {clientID}, "response_type": {"code"}, "redirect_uri": {redirect}, "state": {"xyz"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "resource": {base + "/mcp"}}.Encode()
}

func postForm(t *testing.T, target string, form url.Values) (*http.Response, map[string]any) {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.PostForm(target, form)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	return res, body
}

func login(t *testing.T, base string) url.Values {
	t.Helper()
	res, _ := postForm(t, authorizeURL(base, claudeWeb), url.Values{"password": {testPassword}})
	location, err := res.Location()
	if err != nil || !strings.HasPrefix(location.String(), claudeWeb+"?") || location.Query().Get("state") != "xyz" {
		t.Fatalf("got %d to %v (%v)", res.StatusCode, location, err)
	}
	return url.Values{"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {location.Query().Get("code")},
		"redirect_uri": {claudeWeb}, "code_verifier": {verifier}}
}

func TestLoginThenTools(t *testing.T) {
	web, _, docker := newTestServer(t)
	res, err := http.Post(web.URL+"/mcp", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized || !strings.Contains(res.Header.Get("WWW-Authenticate"), "/.well-known/oauth-protected-resource") {
		t.Fatalf("without a token: %d %q", res.StatusCode, res.Header.Get("WWW-Authenticate"))
	}

	_, tokens := postForm(t, web.URL+"/token", login(t, web.URL))
	access, _ := tokens["access_token"].(string)
	client := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: web.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearer(access)}, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	list, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		changes := tool.Name == "restart_container" || tool.Name == "rollback_container"
		if tool.Annotations.ReadOnlyHint == changes {
			t.Errorf("%s: readOnlyHint is %v", tool.Name, tool.Annotations.ReadOnlyHint)
		}
	}
	call := func(name string, args map[string]any) (string, bool) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return result.Content[0].(*mcp.TextContent).Text, result.IsError
	}
	if text, failed := call("list_versions", map[string]any{"container": "luma-backend"}); failed || !strings.Contains(text, `"current":"v2"`) {
		t.Errorf("list_versions: %s", text)
	}
	if text, failed := call("rollback_container", map[string]any{"container": "luma-backend", "version": "v1"}); failed || docker.runningTag() != "v1" {
		t.Errorf("rollback_container: %s", text)
	}
	if text, failed := call("restart_container", map[string]any{"container": "postgres"}); !failed || !strings.Contains(text, "not allowed") {
		t.Errorf("restart_container postgres: %s", text)
	}
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func TestCodesAndRefreshTokensWorkOnce(t *testing.T) {
	web, oauth, _ := newTestServer(t)
	form := login(t, web.URL)
	res, tokens := postForm(t, web.URL+"/token", form)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("got %d %v", res.StatusCode, tokens)
	}
	if _, body := postForm(t, web.URL+"/token", form); body["error"] != "invalid_grant" {
		t.Errorf("a used code: %v", body)
	}
	wrong := login(t, web.URL)
	wrong.Set("code_verifier", "something-else")
	if _, body := postForm(t, web.URL+"/token", wrong); body["error"] != "invalid_grant" {
		t.Errorf("a wrong verifier: %v", body)
	}

	refresh := url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {tokens["refresh_token"].(string)}}
	// a restart of the container keeps the session
	again, err := newAuthServer(oauth.publicURL, testPassword, string(oauth.secret), oauth.sessionFile)
	if err != nil || len(again.refresh) != len(oauth.refresh) {
		t.Fatalf("sessions after a restart: %v (%v)", again, err)
	}
	if res, body := postForm(t, web.URL+"/token", refresh); res.StatusCode != http.StatusOK {
		t.Errorf("refresh: %v", body)
	}
	if _, body := postForm(t, web.URL+"/token", refresh); body["error"] != "invalid_grant" {
		t.Errorf("a used refresh token: %v", body)
	}
}

func TestLoginRefusals(t *testing.T) {
	web, oauth, _ := newTestServer(t)
	for _, redirect := range []string{"https://evil.example/callback", "https://claude.ai.evil.example/api/mcp/auth_callback",
		"http://localhost.evil.example/callback", "http://localhost@evil.example/callback", "http://localhost:3118/other"} {
		if res, _ := postForm(t, authorizeURL(web.URL, redirect), url.Values{"password": {testPassword}}); res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: got %d", redirect, res.StatusCode)
		}
	}
	if !allowedRedirect("http://localhost:3118/callback") || !allowedRedirect("http://127.0.0.1:50000/callback") {
		t.Error("Claude Code's loopback callback is refused")
	}
	target := authorizeURL(web.URL, claudeWeb)
	for i := range maxFailures {
		if res, _ := postForm(t, target, url.Values{"password": {"wrong"}}); res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("wrong password %d: got %d", i, res.StatusCode)
		}
	}
	if res, _ := postForm(t, target, url.Values{"password": {testPassword}}); res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("after too many failures: got %d", res.StatusCode)
	}
	if _, err := oauth.verify(t.Context(), "9999999999."+strings.Repeat("0", 64), nil); err == nil {
		t.Error("a forged token is accepted")
	}
}
