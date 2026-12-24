package data

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"luma-mcp/internal/core"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	secret = "0123456789abcdef0123456789abcdef"
	owner  = "c43d53c4-20e5-422e-8556-87dbe7609d12"
)

// fakeCube checks the token like Cube does and records what it was asked.
type fakeCube struct {
	mu      sync.Mutex
	claims  []map[string]any
	queries []map[string]any
	waits   int // "Continue wait" answers before the result
}

func (f *fakeCube) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tok := r.Header.Get("Authorization")
	parts := strings.Split(tok, ".")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if len(parts) != 3 || b64.EncodeToString(mac.Sum(nil)) != parts[2] {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"Invalid token"}`))
		return
	}
	payload, _ := b64.DecodeString(parts[1])
	var claims map[string]any
	_ = json.Unmarshal(payload, &claims)
	var body map[string]any
	if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claims = append(f.claims, claims)
	if q, ok := body["query"].(map[string]any); ok {
		f.queries = append(f.queries, q)
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/v1/meta"):
		w.Write([]byte(`{"cubes":[
			{"name":"purchases","title":"Pembelian","meta":{"service":"luma-backend-projek","topics":"uang keluar"},
			 "measures":[{"name":"purchases.count","shortTitle":"Jumlah","type":"number"}],
			 "dimensions":[{"name":"purchases.status","title":"Status","type":"string"}],"segments":[]},
			{"name":"purchase_items","title":"Rincian pembelian","meta":{"service":"luma-backend-projek"},
			 "measures":[],"dimensions":[],"segments":[]},
			{"name":"middleware_usage_logs","title":"Log pemakaian","meta":{"service":"middleware-skill-mcp-9router-ai","developer_only":true},
			 "measures":[],"dimensions":[],"segments":[]}]}`))
	case strings.HasSuffix(r.URL.Path, "/v1/load"):
		if f.waits > 0 {
			f.waits--
			w.Write([]byte(`{"error":"Continue wait"}`))
			return
		}
		q := body["query"].(map[string]any)
		if ms, _ := q["measures"].([]any); len(ms) > 0 && ms[0] == "nope.count" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Cube 'nope' not found"}`))
			return
		}
		w.Write([]byte(`{"data":[{"purchases.status":"Selesai","purchases.count":"3"}]}`))
	case strings.HasSuffix(r.URL.Path, "/v1/sql"):
		w.Write([]byte(`{"sql":{"sql":["SELECT 1",[]]}}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func connect(t *testing.T, rc core.RequestContext, cube *fakeCube) *mcp.ClientSession {
	t.Helper()
	srv := httptest.NewServer(cube)
	t.Cleanup(srv.Close)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	docs := func(_ context.Context, service string, env core.Env) []string {
		return []string{"01-ringkasan", "03-database", "env-" + string(env)}
	}
	m := New(Settings{URL: srv.URL + "/cubejs-api", Secret: secret, MaxRows: 100}, docs, log)
	m.client.wait = time.Millisecond
	s := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	m.Register(s, rc)
	st, ct := mcp.NewInMemoryTransports()
	if _, err := s.Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "client"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func user(headers map[string]string) core.RequestContext {
	h := http.Header{}
	for k, v := range headers {
		h.Set(k, v)
	}
	return core.RequestContext{Audience: core.User, Headers: h, DefaultEnv: core.EnvProd}
}

func TestUserReadsProdOfOwnBusinessOnly(t *testing.T) {
	cube := &fakeCube{waits: 2}
	// the user's app claims dev in a plain header: without a signed context, data is prod
	cs := connect(t, user(map[string]string{"X-App-Env": "dev", "X-Owner-Id": owner}), cube)

	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		raw, _ := json.Marshal(tool.InputSchema)
		if strings.Contains(string(raw), `"env"`) || strings.Contains(string(raw), "show_sql") {
			t.Errorf("user tool %s offers env or show_sql: %s", tool.Name, raw)
		}
	}

	text, isErr := call(t, cs, "data_query", map[string]any{
		"measures": []string{"purchases.count"}, "dimensions": []string{"purchases.status"}, "limit": 1000,
	})
	if isErr || !strings.Contains(text, `"env": "prod"`) || !strings.Contains(text, `"row_count": 1`) {
		t.Fatalf("query = %s", text)
	}
	last := cube.claims[len(cube.claims)-1]
	if last["env"] != "prod" || last["audience"] != "user" || last["owner_id"] != owner {
		t.Errorf("claims = %v", last)
	}
	if cube.queries[len(cube.queries)-1]["limit"] != float64(100) {
		t.Errorf("limit not capped: %v", cube.queries[len(cube.queries)-1]["limit"])
	}
	if tz := cube.queries[len(cube.queries)-1]["timezone"]; tz != "Asia/Jakarta" {
		t.Errorf("timezone = %v, want WIB", tz)
	}
	if len(cube.claims) != 3 {
		t.Errorf("Continue wait: %d calls, want 3", len(cube.claims))
	}

	// a user passing env or show_sql is refused by the schema
	if _, isErr := call(t, cs, "data_query", map[string]any{"measures": []string{"purchases.count"}, "env": "dev"}); !isErr {
		t.Error("user passing env must be refused")
	}

	text, isErr = call(t, cs, "data_model", map[string]any{})
	if isErr || strings.Contains(text, "middleware_usage_logs") || !strings.Contains(text, "env-prod") {
		t.Errorf("user model = %s", text)
	}
	// the list names the cubes and measures only; the members come with one cube, so neither is cut by the client
	if !strings.Contains(text, "purchases.count") || strings.Contains(text, "purchases.status") {
		t.Errorf("list of cubes = %s", text)
	}
	// with the words owners use and how to answer them
	if !strings.Contains(text, "uang keluar") || !strings.Contains(text, "Laba bersih = laba kotor") {
		t.Errorf("list of cubes without topics or guide = %s", text)
	}
	if text, isErr = call(t, cs, "data_model", map[string]any{"cube": "purchases"}); isErr || !strings.Contains(text, "purchases.status") {
		t.Errorf("one cube = %s", text)
	}
	// several cubes in one call, and what is not there (or not for users) is said
	text, isErr = call(t, cs, "data_model", map[string]any{"cubes": []string{"purchases", "purchase_items", "middleware_usage_logs"}})
	if isErr || !strings.Contains(text, "purchases.status") || !strings.Contains(text, `"cube":"purchase_items"`) ||
		!strings.Contains(text, "no cube middleware_usage_logs") {
		t.Errorf("several cubes = %s", text)
	}
	if text, isErr = call(t, cs, "data_model", map[string]any{"cubes": []string{"a", "b", "c", "d", "e", "f"}}); !isErr || !strings.Contains(text, "at most 5") {
		t.Errorf("too many cubes = %s", text)
	}
}

func TestUserWithoutOwnerIsRefused(t *testing.T) {
	cube := &fakeCube{}
	cs := connect(t, user(map[string]string{"X-App-Env": "prod"}), cube)
	text, isErr := call(t, cs, "data_query", map[string]any{"measures": []string{"purchases.count"}})
	if !isErr || !strings.Contains(text, "X-Owner-Id") {
		t.Errorf("without X-Owner-Id: %s", text)
	}
	bad := connect(t, user(map[string]string{"X-Owner-Id": "owner-1"}), cube)
	if text, isErr := call(t, bad, "data_query", map[string]any{"measures": []string{"purchases.count"}}); !isErr || !strings.Contains(text, "not a uuid") {
		t.Errorf("X-Owner-Id not a uuid: %s", text)
	}
	if len(cube.claims) != 0 {
		t.Error("Cube was called without a valid owner")
	}
}

func TestDeveloperPicksEnvAndSeesSQL(t *testing.T) {
	cube := &fakeCube{}
	cs := connect(t, core.RequestContext{Audience: core.Developer, DefaultEnv: core.EnvDev}, cube)

	text, isErr := call(t, cs, "data_model", map[string]any{"cube": "purchases", "env": "prod"})
	if isErr || !strings.Contains(text, `"env": "prod"`) || !strings.Contains(text, "purchase_items") {
		t.Errorf("model = %s", text)
	}
	if c := cube.claims[0]; c["env"] != "prod" || c["audience"] != "developer" || c["owner_id"] != nil {
		t.Errorf("claims = %v", c)
	}
	text, isErr = call(t, cs, "data_model", map[string]any{"service": "middleware-skill-mcp-9router-ai"})
	if isErr || !strings.Contains(text, "middleware_usage_logs") || !strings.Contains(text, `"env": "dev"`) {
		t.Errorf("developer middleware model = %s", text)
	}

	text, isErr = call(t, cs, "data_query", map[string]any{"measures": []string{"purchases.count"}, "show_sql": true})
	if isErr || !strings.Contains(text, "SELECT 1") {
		t.Errorf("show_sql = %s", text)
	}
}

func TestQueryMistakesComeBack(t *testing.T) {
	cs := connect(t, core.RequestContext{Audience: core.Developer, DefaultEnv: core.EnvDev}, &fakeCube{})
	for args, want := range map[string]string{
		`{}`:                          "at least one measure or dimension",
		`{"measures":["Purchases"]}`:  "cube.member",
		`{"measures":["nope.count"]}`: "Cube 'nope' not found",
		`{"dimensions":["purchases.status"],"filters":[{"member":"purchases.status","operator":"like"}]}`:                             "operator",
		`{"dimensions":["purchases.status"],"time_dimensions":[{"dimension":"purchases.purchase_date","date_range":["2026-01-01"]}]}`: "date_range",
	} {
		var a map[string]any
		_ = json.Unmarshal([]byte(args), &a)
		text, isErr := call(t, cs, "data_query", a)
		if !isErr || !strings.Contains(text, want) {
			t.Errorf("%s: %s (want %q)", args, text, want)
		}
	}
}

func TestNotSetUp(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	m := New(Settings{}, nil, log)
	_, err := m.query(context.Background(), core.RequestContext{Audience: core.Developer, DefaultEnv: core.EnvDev},
		queryIn{Measures: []string{"purchases.count"}})
	if err == nil || !strings.Contains(err.Error(), "CUBE_API_URL") {
		t.Errorf("err = %v", err)
	}
}

func TestSignedContextDecidesTheBusiness(t *testing.T) {
	cube := &fakeCube{}
	forged := "11111111-1111-1111-1111-111111111111"
	rc := user(map[string]string{"X-App-Env": "prod", "X-Owner-Id": forged})
	rc.Strict, rc.Signed = true, &core.Signed{OwnerID: owner, Env: core.EnvDev, Email: "owner@toko.id"}
	cs := connect(t, rc, cube)
	if text, isErr := call(t, cs, "data_query", map[string]any{"measures": []string{"purchases.count"}}); isErr {
		t.Fatalf("query: %s", text)
	}
	if got := cube.claims[len(cube.claims)-1]; got["owner_id"] != owner || got["env"] != "dev" {
		t.Errorf("claims = %v: the business and environment must come from the signed context", got)
	}

	// strict, no signed context: refused, whatever X-Owner-Id says
	rc = user(map[string]string{"X-App-Env": "prod", "X-Owner-Id": forged})
	rc.Strict = true
	text, isErr := call(t, connect(t, rc, &fakeCube{}), "data_query", map[string]any{"measures": []string{"purchases.count"}})
	if !isErr || !strings.Contains(text, "X-Luma-Context") {
		t.Errorf("strict without context: %s", text)
	}
}
