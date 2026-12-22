package knowledge

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"luma-mcp/internal/core"
	"luma-mcp/internal/testkit"
)

func TestLoadFixture(t *testing.T) {
	b, warnings, err := Load(testkit.Knowledge(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings: %v", warnings)
	}
	s := b.Service("service-sales-order")
	if s == nil {
		t.Fatal("service-sales-order not loaded")
	}
	if got := s.Envs[core.EnvDev].Docs.Names(); !slices.Equal(got, []string{"01-ringkasan", "04-katalog-error", "usecase/so-submit"}) {
		t.Errorf("dev docs = %v", got)
	}
	if s.Environments[core.EnvUAT] != nil || s.Environments[core.EnvUAT].Label() != "not deployed" {
		t.Errorf("uat should be not deployed")
	}
	if len(b.Routes[core.EnvDev].Groups) != 2 || len(b.Routes[core.EnvProd].Groups) != 0 {
		t.Errorf("routes: dev %d groups, prod %d", len(b.Routes[core.EnvDev].Groups), len(b.Routes[core.EnvProd].Groups))
	}
	if len(b.UIs) != 2 || b.UIApp("luma") == nil || b.UIApp("luma").Envs[core.EnvDev].Docs["00-menu"] == "" {
		t.Errorf("ui apps not loaded: %+v", b.UIs)
	}
	docs, services, routeEnvs := b.Counts()
	if docs != 8 || services != 1 || routeEnvs != 1 {
		t.Errorf("counts = %d docs, %d services, %d route envs", docs, services, routeEnvs)
	}
}

func TestLoadReportsBadServiceJSON(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir+"/services/broken/service.json", "{not json")
	mustWrite(t, dir+"/services/nometa/dev/01-ringkasan.md", "# x")
	_, _, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "services/broken") || !strings.Contains(err.Error(), "services/nometa") {
		t.Errorf("err = %v, want both broken services reported", err)
	}
}

func mustWrite(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRelationsOf(t *testing.T) {
	text := "x\n```relasi\n# komentar\nA | lalu | B\nC | bagian dari | D\nE | terkait | F\nrusak | baris\n```\nG | lalu | H\n"
	unknown := map[string][]string{}
	edges := RelationsOf(text, "svc/doc", unknown)
	want := []string{"A lalu B alur", "D berisi C berisi", "E terkait F menyatakan"}
	var got []string
	for _, e := range edges {
		got = append(got, e.From+" "+e.Relation+" "+e.To+" "+string(e.Kind))
	}
	if !slices.Equal(got, want) {
		t.Errorf("edges = %v, want %v", got, want)
	}
	if !slices.Equal(unknown["terkait"], []string{"svc/doc"}) {
		t.Errorf("unknown = %v", unknown)
	}
}

func TestQueryGroups(t *testing.T) {
	g := ParseGlossary("| Istilah | Sama dengan | Arti |\n|---|---|---|\n| CPO | Customer PO, PO customer | x |\n| Hold | On Hold, ditahan | y |\n")
	got := g.QueryGroups("Kenapa PO customer saya di-hold?")
	want := [][]string{{"cpo", "customer po", "po customer"}, {"hold", "on hold", "ditahan"}}
	if len(got) != len(want) {
		t.Fatalf("groups = %v, want %v", got, want)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Errorf("group %d = %v, want %v", i, got[i], want[i])
		}
	}
	if g.TermOf("customer po") != "cpo" {
		t.Errorf("TermOf(customer po) = %q", g.TermOf("customer po"))
	}
}

func TestSectionsOfSkipsFences(t *testing.T) {
	s := SectionsOf("doc", "intro\n## A\nisi\n```bash\n# bukan heading\n```\n## B\nisi b")
	var hs []string
	for _, x := range s {
		hs = append(hs, x.Heading)
	}
	if !slices.Equal(hs, []string{"doc", "A", "B"}) {
		t.Errorf("headings = %v", hs)
	}
}

func TestRoutesPerApp(t *testing.T) {
	root := testkit.Knowledge(t)
	b, _, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	dev := b.Routes[core.EnvDev]
	if len(dev.Groups) != 2 || dev.Groups[0].App != "luma" || len(dev.Sources) != 1 || dev.Sources[0].App != "luma" {
		t.Errorf("dev routes = %+v", dev)
	}
	if app := b.Service("service-sales-order").AppOf(); app != "luma" {
		t.Errorf("app of service-sales-order = %q", app)
	}

	// route files of an older layout are not read, and say so
	for _, path := range []string{"proxy/routes.dev.json", "proxy/dev/luma.json"} {
		p := filepath.Join(root, filepath.FromSlash(path))
		if err := os.WriteFile(p, []byte(`{"groups":[]}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, warnings, err := Load(root)
	if err != nil || len(warnings) != 1 || !strings.Contains(warnings[0], "old layout") || len(b.Routes[core.EnvDev].Groups) != 2 {
		t.Errorf("old layout: %v %v", warnings, err)
	}
}
