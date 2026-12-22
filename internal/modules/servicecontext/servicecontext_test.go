package servicecontext

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/store"
	"luma-mcp/internal/testkit"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeIndex serves the fixture without a database; Search records what it was asked.
type fakeIndex struct {
	base *knowledge.Base
	last store.SearchParams
}

func (f *fakeIndex) Version(context.Context) (int64, error) { return 1, nil }
func (f *fakeIndex) Snapshot(context.Context) (*knowledge.Base, int64, error) {
	return f.base, 1, nil
}
func (f *fakeIndex) Search(_ context.Context, p store.SearchParams) ([]store.SearchHit, error) {
	f.last = p
	return []store.SearchHit{{Owner: "service-sales-order", Doc: "01-ringkasan", Heading: "Usecase", Body: "isi", Matched: 1}}, nil
}

func fixture(t *testing.T) (*Catalog, *fakeIndex) {
	t.Helper()
	b, _, err := knowledge.Load(testkit.Knowledge(t))
	if err != nil {
		t.Fatal(err)
	}
	idx := &fakeIndex{base: b}
	c, err := NewCatalog(b, nil, idx)
	if err != nil {
		t.Fatal(err)
	}
	return c, idx
}

func TestExploreUsesGlossaryNames(t *testing.T) {
	c, _ := fixture(t)
	r, err := c.Explore("PO customer", core.EnvDev, 60)
	if err != nil {
		t.Fatal(err)
	}
	if r.Node != "CPO" || !slices.Contains(r.AlsoCalled, "Customer PO") {
		t.Errorf("node = %q, also_called = %v", r.Node, r.AlsoCalled)
	}
	if len(r.ByKind[knowledge.Alur]) == 0 || !strings.Contains(r.ByKind[knowledge.Alur][0], "CPO —lalu→ SO") {
		t.Errorf("alur = %v", r.ByKind[knowledge.Alur])
	}
}

func TestExploreMatchesFilledErrorAndRealPath(t *testing.T) {
	c, _ := fixture(t)
	r, err := c.Explore("failed to convert UOM for item 1000033: not found", core.EnvDev, 60)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Node, "%s") {
		t.Errorf("error with values should resolve to its template, got %q", r.Node)
	}
	r, err = c.Explore("PUT /api/sales-orders/42/submit", core.EnvDev, 60)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Node, "{sales_order_id}") {
		t.Errorf("path with id should resolve to its route, got %q", r.Node)
	}
}

func TestTracePath(t *testing.T) {
	c, _ := fixture(t)
	r, err := c.TracePath("failed to convert UOM for item %s: %v", "Tim IT", core.EnvDev, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Path) != 3 || !strings.Contains(r.Path[2], "ditangani oleh") {
		t.Errorf("path = %v", r.Path)
	}
	r, _ = c.TracePath("CPO", "Tim IT", core.EnvDev, 1)
	if len(r.Path) != 0 || r.Note == "" {
		t.Errorf("1 step should not reach: %+v", r)
	}
}

func TestPathMatchesWildcard(t *testing.T) {
	cases := map[string]bool{
		"/v1/chat/completions": true,
		"/v1/models":           true,
		"/v1":                  false,
		"/v2/models":           false,
	}
	for path, want := range cases {
		if got := pathMatches("/v1/{*path}", path); got != want {
			t.Errorf("pathMatches(/v1/{*path}, %s) = %v, want %v", path, got, want)
		}
	}
}

func TestUIApps(t *testing.T) {
	c, idx := fixture(t)
	if _, err := c.ReadUIDoc("", "00-menu", core.EnvDev); err == nil || !strings.Contains(err.Error(), "name the web app: ai, luma") {
		t.Errorf("two apps and none named: %v", err)
	}
	for _, name := range []string{"luma", "ui/luma"} {
		if text, err := c.ReadUIDoc(name, "00-menu", core.EnvDev); err != nil || !strings.Contains(text, "SO Generation") {
			t.Errorf("ReadUIDoc(%q): %v", name, err)
		}
	}
	if _, err := c.ReadUIDoc("crm", "00-menu", core.EnvDev); err == nil || !strings.Contains(err.Error(), "no web app crm") {
		t.Errorf("unknown app: %v", err)
	}
	if _, err := c.Search(context.Background(), "menu", "ui", 5, core.EnvDev); err != nil || !slices.Equal(idx.last.Owners, []string{"ui/ai", "ui/luma"}) {
		t.Errorf("search ui owners = %v (%v)", idx.last.Owners, err)
	}
	// menu edges of each app are in the graph, sourced to that app
	r, err := c.Explore("Chat", core.EnvDev, 10)
	if err != nil || !strings.Contains(r.ByKind[knowledge.Alur][0], "ui/ai/00-menu") {
		t.Errorf("explore Chat = %+v %v", r, err)
	}
}

func TestTraceRoute(t *testing.T) {
	c, _ := fixture(t)
	r, err := c.TraceRoute("https://app.example/api/sales-orders/42/submit?x=1", "put", core.EnvDev)
	if err != nil {
		t.Fatal(err)
	}
	e := r.Endpoints[0]
	if r.MatchedBy != "path" || *e.Service != "service-sales-order" || len(e.InDocs) == 0 || len(e.InUI) == 0 {
		t.Errorf("trace = %+v", r)
	}
	if !strings.Contains(e.Permission, "no access check on the route") {
		t.Errorf("permission = %q", e.Permission)
	}
	if !strings.HasPrefix(e.InUI[0].Doc, "ui/luma/") {
		t.Errorf("in_ui doc should name the app: %q", e.InUI[0].Doc)
	}
	// by the path on the service
	if r, err := c.TraceRoute("/v1/cpo", "", core.EnvDev); err != nil || r.MatchedBy != "target" {
		t.Errorf("target match: %+v %v", r, err)
	}
	if _, err := c.TraceRoute("/api/x", "", core.EnvProd); err == nil {
		t.Error("prod has no routes: expected error")
	}
}

func TestListServicesAndRoutes(t *testing.T) {
	c, _ := fixture(t)
	full := c.ListServices(core.EnvDev)
	if len(full.Services) != 1 || full.Services[0].ProxyEndpoints != 2 || full.Services[0].Runs != "branch master" {
		t.Errorf("services = %+v", full.Services)
	}
	if len(full.ProxyUpstreamsWithoutKnw) != 1 || full.ProxyUpstreamsWithoutKnw[0].Host != "service-matrix-kecil" {
		t.Errorf("unmapped = %+v", full.ProxyUpstreamsWithoutKnw)
	}
	brief := c.ListServicesBrief(core.EnvUAT)
	if len(brief.Services) != 0 || len(brief.ServicesWithoutDocs) != 1 {
		t.Errorf("uat brief = %+v", brief)
	}
	routes, err := c.ListRoutes("", "", "cpo:create", 10, core.EnvDev)
	if err != nil || routes.Total != 1 {
		t.Errorf("routes = %+v %v", routes, err)
	}
}

func TestReadDocExplainsWhatIsMissing(t *testing.T) {
	c, _ := fixture(t)
	if _, err := c.ReadDoc("service-sales-order", "01-ringkasan", core.EnvUAT); err == nil || !strings.Contains(err.Error(), "not deployed to uat") {
		t.Errorf("uat: %v", err)
	}
	if _, err := c.ReadDoc("service-sales-order", "99-x", core.EnvDev); err == nil || !strings.Contains(err.Error(), "documents: 01-ringkasan") {
		t.Errorf("missing doc: %v", err)
	}
	if _, err := c.ReadDoc("service-x", "01-ringkasan", core.EnvDev); err == nil || !strings.Contains(err.Error(), "no service service-x") {
		t.Errorf("unknown service: %v", err)
	}
}

func TestExplainResponse(t *testing.T) {
	c, _ := fixture(t)
	body := `{"code": 400, "message": "Bad Request", "error": "failed to convert UOM for item 1000033: not found"}`
	r, err := c.ExplainResponse(context.Background(), body, "/api/sales-orders/1/submit", "PUT", core.EnvDev)
	if err != nil {
		t.Fatal(err)
	}
	if !r.ReadFromResponse.JSON || len(r.Matches) < 2 || r.Matches[0].Doc != "04-katalog-error" {
		t.Errorf("matches = %+v", r.Matches)
	}
	if _, ok := r.Route.(traceResult); !ok {
		t.Errorf("route = %#v", r.Route)
	}
	if !slices.Equal(r.ReadFromResponse.Codes, []string{"400"}) || len(r.LinesWithCode) != 0 {
		t.Errorf("HTTP status must not be looked up as a business code: %+v", r)
	}
}

func TestCompareEnvs(t *testing.T) {
	c, _ := fixture(t)
	r, err := c.CompareEnvs("service-sales-order", core.EnvProd, core.EnvDev, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.DocsOnlyInTo, []string{"04-katalog-error", "usecase/so-submit"}) || len(r.ChangedSections) != 1 {
		t.Errorf("compare = %+v", r)
	}
}

func TestSearchExcludesGlossaryAndExpandsSynonyms(t *testing.T) {
	c, idx := fixture(t)
	if _, err := c.Search(context.Background(), "kenapa PO customer ditolak", "", 10, core.EnvDev); err != nil {
		t.Fatal(err)
	}
	if len(idx.last.Groups) != 2 || !slices.Contains(idx.last.Groups[0], "cpo") {
		t.Errorf("groups = %v", idx.last.Groups)
	}
	if !slices.Equal(idx.last.Exclude, []string{"platform/05-glosarium"}) {
		t.Errorf("exclude = %v", idx.last.Exclude)
	}
	if _, err := c.Search(context.Background(), "?", "", 10, core.EnvDev); err == nil {
		t.Error("expected error for a query without words")
	}
}

// connect is an MCP client talking to the module as rc.
func connect(t *testing.T, rc core.RequestContext) *mcp.ClientSession {
	t.Helper()
	b, _, err := knowledge.Load(testkit.Knowledge(t))
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	m := New(NewSource(&fakeIndex{base: b}, nil, time.Minute, log), log)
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

func toolsOf(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		out[tool.Name] = tool
	}
	return out
}

func hasEnvParam(t *testing.T, tool *mcp.Tool) (bool, []any) {
	t.Helper()
	raw, _ := json.Marshal(tool.InputSchema)
	var s jsonschema.Schema
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	p, ok := s.Properties["env"]
	if !ok {
		return false, nil
	}
	return true, p.Enum
}

func TestAudiencesSeeDifferentTools(t *testing.T) {
	dev := toolsOf(t, connect(t, core.RequestContext{Audience: core.Developer, DefaultEnv: core.EnvDev}))
	user := toolsOf(t, connect(t, core.RequestContext{Audience: core.User, Headers: http.Header{"X-App-Env": {"dev"}}}))

	if _, ok := dev["compare_envs"]; !ok {
		t.Error("developer should have compare_envs")
	}
	if _, ok := user["compare_envs"]; ok {
		t.Error("user must not have compare_envs")
	}
	if len(dev) != 11 || len(user) != 10 {
		t.Errorf("tools: developer %d, user %d", len(dev), len(user))
	}
	for name, tool := range user {
		if has, _ := hasEnvParam(t, tool); has {
			t.Errorf("user tool %s offers env", name)
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not read-only", name)
		}
	}
	if has, enum := hasEnvParam(t, dev["search_service_docs"]); !has || len(enum) != 3 {
		t.Errorf("developer search_service_docs env: %v %v", has, enum)
	}
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func TestUserIsLockedToAppEnv(t *testing.T) {
	// The user's app is PROD; asking for dev is not even possible (the schema has no env).
	cs := connect(t, core.RequestContext{Audience: core.User, Headers: http.Header{"X-App-Env": {"prod"}}})
	text, isErr := call(t, cs, "read_service_doc", map[string]any{"service": "service-sales-order", "doc": "04-katalog-error"})
	if !isErr || !strings.Contains(text, "has no document 04-katalog-error") {
		t.Errorf("user in prod read a dev-only document: %q", text)
	}
	if _, isErr := call(t, cs, "read_service_doc", map[string]any{"service": "service-sales-order", "env": "dev"}); !isErr {
		t.Error("user passing env must be refused by the schema")
	}

	noEnv := connect(t, core.RequestContext{Audience: core.User, Headers: http.Header{}})
	if text, isErr := call(t, noEnv, "list_services", nil); !isErr || !strings.Contains(text, "X-App-Env") {
		t.Errorf("user without X-App-Env: %q", text)
	}
}

func TestDeveloperPicksEnv(t *testing.T) {
	cs := connect(t, core.RequestContext{Audience: core.Developer, DefaultEnv: core.EnvDev})
	text, isErr := call(t, cs, "read_service_doc", map[string]any{"service": "service-sales-order", "env": "prod"})
	if isErr || !strings.HasPrefix(text, "<!-- env: prod -->") || strings.Contains(text, "Versi DEV") {
		t.Errorf("developer prod read: %q", text)
	}
	text, isErr = call(t, cs, "read_service_doc", map[string]any{"service": "service-sales-order"})
	if isErr || !strings.Contains(text, "Versi DEV") {
		t.Errorf("developer default env read: %q", text)
	}
}
