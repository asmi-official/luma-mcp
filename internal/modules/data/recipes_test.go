package data

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"luma-mcp/internal/core"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v3"
)

// devCubes reads the dev model of Luma from semantic/, as Cube's meta would give it.
func devCubes(t *testing.T) []cubeMeta {
	t.Helper()
	files, err := filepath.Glob("../../../semantic/cubes/dev/luma-backend-projek/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no dev cubes: %v", err)
	}
	var cubes []cubeMeta
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Cubes []cubeMeta `yaml:"cubes"`
		}
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		for _, c := range doc.Cubes {
			for _, ms := range [][]member{c.Measures, c.Dimensions, c.Segments} {
				for i := range ms {
					ms[i].Name = c.Name + "." + ms[i].Name
				}
			}
			cubes = append(cubes, c)
		}
	}
	return cubes
}

func TestRecipesUseMembersOfTheModel(t *testing.T) {
	cubes := devCubes(t)
	lines, err := recipesFor(cubes)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != len(ownerRecipes) {
		t.Errorf("%d of %d recipes fit the dev model:\n%s", len(lines), len(ownerRecipes), strings.Join(lines, "\n"))
	}
	m := New(Settings{}, nil, nil)
	for _, r := range ownerRecipes {
		if _, err := m.toCube(r.Arguments); err != nil {
			t.Errorf("%s: %v", r.Topic, err)
		}
	}

	// an environment without the sales cubes gets no recipe that needs them
	var older []cubeMeta
	for _, c := range cubes {
		if !strings.HasPrefix(c.Name, "transaction") && c.Name != "product_pairs" {
			older = append(older, c)
		}
	}
	lines, err = recipesFor(older)
	if text := strings.Join(lines, "\n"); err != nil || len(lines) == 0 || strings.Contains(text, "transaction") {
		t.Errorf("recipes without sales cubes = %s, %v", text, err)
	}
}

// Middleware AI cuts a tool result at 4000 tokens (16,000 characters) when the owner's own AI account answers; what is cut
// is lost to the model, so the list has to stay under it.
func TestListFitsTheClientLimit(t *testing.T) {
	meta, err := json.Marshal(map[string]any{"cubes": devCubes(t)})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(meta) }))
	t.Cleanup(srv.Close)
	docs := func(context.Context, string, core.Env) []string {
		files, _ := filepath.Glob("../../../knowledge/services/luma-backend-projek/dev/*.md")
		names := make([]string, 0, len(files))
		for _, f := range files {
			names = append(names, strings.TrimSuffix(filepath.Base(f), ".md"))
		}
		return names
	}
	m := New(Settings{URL: srv.URL, Secret: secret}, docs, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rc := core.RequestContext{Audience: core.User, Signed: &core.Signed{OwnerID: owner, Env: core.EnvDev}}
	res, err := m.model(context.Background(), rc, modelIn{})
	if err != nil {
		t.Fatal(err)
	}
	if n := utf8.RuneCountInString(res.Content[0].(*mcp.TextContent).Text); n > 16000 {
		t.Errorf("the list is %d characters, over 16000", n)
	} else {
		t.Logf("the list is %d characters", n)
	}
}
