package store

import (
	"context"
	"os"
	"reflect"
	"testing"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/testkit"
)

// Integration tests. They run only when LUMA_TEST_DATABASE_URL is set, and they
// REPLACE the index in that database, so point it at a database you can wipe.
func openTest(t *testing.T) (*Store, *knowledge.Base) {
	t.Helper()
	url := os.Getenv("LUMA_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("LUMA_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	st, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	for range 2 { // the second run must be a no-op
		if err := st.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	b, _, err := knowledge.Load(testkit.Knowledge(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.ReplaceAll(ctx, b); err != nil {
		t.Fatal(err)
	}
	return st, b
}

func TestSnapshotRoundTripAndVersion(t *testing.T) {
	st, b := openTest(t)
	ctx := context.Background()
	got, v1, err := st.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, b) {
		t.Error("snapshot differs from what was indexed")
	}
	if _, err := st.ReplaceAll(ctx, b); err != nil {
		t.Fatal(err)
	}
	v2, err := st.Version(ctx)
	if err != nil || v2 != v1+1 {
		t.Errorf("version after reindex = %d (%v), want %d", v2, err, v1+1)
	}
}

func search(t *testing.T, st *Store, env core.Env, groups ...[]string) []SearchHit {
	t.Helper()
	hits, err := st.Search(context.Background(), SearchParams{
		Env: env, Groups: groups, Limit: 10, Exclude: []string{OwnerPlatform + "/" + knowledge.GlossaryDoc},
	})
	if err != nil {
		t.Fatal(err)
	}
	return hits
}

func TestSearch(t *testing.T) {
	st, _ := openTest(t)
	g := knowledge.ParseGlossary("| Istilah | Sama dengan | Arti |\n|---|---|---|\n| CPO | Customer PO, PO customer | x |\n")

	// a synonym phrase finds the section, and the glossary itself is not an answer
	hits := search(t, st, core.EnvDev, g.QueryGroups("PO customer")...)
	if len(hits) == 0 {
		t.Fatal("no hits for a glossary synonym")
	}
	for _, h := range hits {
		if h.Doc == knowledge.GlossaryDoc {
			t.Error("glossary returned as a hit")
		}
	}

	// sections matching more groups rank first
	hits = search(t, st, core.EnvDev, []string{"konversi"}, []string{"submit"})
	if len(hits) == 0 || hits[0].Matched != 2 {
		t.Errorf("best hit should match both groups: %+v", hits)
	}

	// Indonesian stemming: "dikonversi" finds "konversi"
	if hits := search(t, st, core.EnvDev, []string{"dikonversi"}); len(hits) == 0 {
		t.Error("stemmed word found nothing")
	}

	// environments do not leak: the katalog error exists only in dev
	for _, h := range search(t, st, core.EnvProd, []string{"convert"}) {
		if h.Owner == "service-sales-order" {
			t.Errorf("prod search returned a dev-only section: %+v", h)
		}
	}
	// platform documents are in every environment
	if hits := search(t, st, core.EnvProd, []string{"tim"}); len(hits) == 0 || hits[0].Owner != OwnerPlatform {
		t.Errorf("platform doc not found from prod: %+v", hits)
	}

	// owner filter
	hits, err := st.Search(context.Background(), SearchParams{Env: core.EnvDev, Groups: [][]string{{"konversi"}}, Owners: []string{OwnerPlatform}, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hits {
		if h.Owner != OwnerPlatform {
			t.Errorf("owner filter leaked %s", h.Owner)
		}
	}
}
