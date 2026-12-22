package semantic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The model in this repo keeps the conventions in every environment.
func TestRepoModel(t *testing.T) {
	m, err := Load(filepath.Join("..", "..", "semantic", "cubes"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range m.Check() {
		t.Error(e)
	}
	for env, cubes := range m.Envs {
		if len(cubes) == 0 {
			t.Errorf("%s has no cubes", env)
		}
	}
}

func write(t *testing.T, dir, path, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckFindsBrokenConventions(t *testing.T) {
	dir := t.TempDir()
	for _, env := range []string{"dev", "uat"} {
		write(t, dir, env+"/svc/a.yml", `
cubes:
  - name: orders
    sql_table: public.orders
    meta: {service: svc}
    dimensions:
      - {name: id, sql: id, type: string, primary_key: true}
      - {name: owner_id, sql: owner_id, type: string}
`)
	}
	write(t, dir, "prod/svc/a.yml", `
cubes:
  - name: orders
    sql_table: public.orders
    meta: {service: other}
    joins:
      - {name: customers}
    dimensions:
      - {name: id, sql: id, type: string}
      - {name: token, sql: "{CUBE}.access_token", type: string}
  - name: middleware_logs
    sql_table: public.t_logs
    data_source: middleware
    meta: {service: svc}
    dimensions:
      - {name: id, sql: id, type: string, primary_key: true}
  - name: secrets
    sql_table: public.s
    data_source: middleware
    meta: {service: svc}
    dimensions:
      - {name: id, sql: id, type: string, primary_key: true}
      - {name: owner_id, sql: owner_id, type: string}
`)
	m, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range m.Check() {
		got = append(got, e.Error())
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{
		`meta.service is "other"`,
		"0 primary key dimensions",
		"no owner_id dimension",
		"member token reads access_token",
		"joins customers, which prod has no cube of",
		"middleware_logs: its name makes it developer only",
		"secrets: data_source middleware is not per business",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in:\n%s", want, all)
		}
	}
	if len(got) != 7 {
		t.Errorf("%d problems, want 7:\n%s", len(got), all)
	}

	if _, err := Load(filepath.Join(dir, "none")); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("missing env folders: %v", err)
	}
}
