package data

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
