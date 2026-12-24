// Package semantic reads the Cube model of the semantic layer (semantic/cubes/<env>/<service>/*.yml) and holds it to
// the conventions semantic/cube.js relies on to keep a user inside their own business. The model is written per
// environment like knowledge/ (prod first, then copied to uat and dev while they run the same code), by people or by
// the AI, so every write is checked here: luma-index -check runs it, and so do the tests.
package semantic

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"luma-mcp/internal/core"

	"gopkg.in/yaml.v3"
)

// TenantDimension is the dimension of every cube a user may read: semantic/cube.js filters on it with the user's
// owner_id (X-Owner-Id).
const TenantDimension = "owner_id"

// developerOnlyPrefixes name the cubes only developers read: their data is not per business (another database, per
// account of that system). Keep the same as DEVELOPER_ONLY in semantic/cube.js.
var developerOnlyPrefixes = []string{"middleware_"}

// secretColumns never become a member, whatever the table: passwords, keys, tokens, encrypted settings.
var secretColumns = regexp.MustCompile(`\b(password|account_password|api_key|server_key|client_key|access_token|` +
	`refresh_token|secret|secret_enc|client_secret_enc|access_token_enc|refresh_token_enc|env_enc|hash|cookies?)\b`)

type sqlOnly struct {
	SQL string `yaml:"sql"`
}

type Member struct {
	Name       string `yaml:"name"`
	Title      string `yaml:"title"`
	SQL        string `yaml:"sql"`
	Type       string `yaml:"type"`
	PrimaryKey bool   `yaml:"primary_key"`
	Case       *struct {
		When []sqlOnly `yaml:"when"`
	} `yaml:"case"`
	Filters []sqlOnly `yaml:"filters"`
}

// sqls is every SQL fragment of a member.
func (m Member) sqls() []string {
	out := []string{m.SQL}
	if m.Case != nil {
		for _, w := range m.Case.When {
			out = append(out, w.SQL)
		}
	}
	for _, f := range m.Filters {
		out = append(out, f.SQL)
	}
	return out
}

type Cube struct {
	Name       string `yaml:"name"`
	Title      string `yaml:"title"`
	SQL        string `yaml:"sql"`
	SQLTable   string `yaml:"sql_table"`
	DataSource string `yaml:"data_source"`
	Meta       struct {
		Service       string `yaml:"service"`
		DeveloperOnly bool   `yaml:"developer_only"`
		Topics        string `yaml:"topics"`
	} `yaml:"meta"`
	Joins []struct {
		Name string `yaml:"name"`
	} `yaml:"joins"`
	Dimensions []Member `yaml:"dimensions"`
	Measures   []Member `yaml:"measures"`
	Segments   []Member `yaml:"segments"`

	// File is the path of its YAML file; Service the folder it is in.
	File    string `yaml:"-"`
	Service string `yaml:"-"`
}

func (c Cube) source() string {
	if c.DataSource == "" {
		return "default"
	}
	return c.DataSource
}

func (c Cube) developerOnly() bool {
	return slices.ContainsFunc(developerOnlyPrefixes, func(p string) bool { return strings.HasPrefix(c.Name, p) })
}

func (c Cube) dimension(name string) bool {
	return slices.ContainsFunc(c.Dimensions, func(m Member) bool { return m.Name == name })
}

// Model is the cubes of each environment.
type Model struct {
	Dir  string
	Envs map[core.Env][]Cube
}

// Load reads dir (semantic/cubes): one folder per environment, one per service inside, YAML files in it.
func Load(dir string) (*Model, error) {
	m := &Model{Dir: dir, Envs: map[core.Env][]Cube{}}
	var errs []error
	for _, env := range core.Envs {
		envDir := filepath.Join(dir, string(env))
		services, err := os.ReadDir(envDir)
		if errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("%s: missing (write it, or copy the environment before it while both run the same code)", envDir))
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, svc := range services {
			if !svc.IsDir() {
				errs = append(errs, fmt.Errorf("%s: cubes go in a folder per service", filepath.Join(envDir, svc.Name())))
				continue
			}
			files, _ := filepath.Glob(filepath.Join(envDir, svc.Name(), "*.yml"))
			for _, f := range files {
				cubes, err := readFile(f)
				if err != nil {
					errs = append(errs, err)
					continue
				}
				for i := range cubes {
					cubes[i].File, cubes[i].Service = filepath.ToSlash(f), svc.Name()
				}
				m.Envs[env] = append(m.Envs[env], cubes...)
			}
		}
	}
	return m, errors.Join(errs...)
}

func readFile(path string) ([]Cube, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Cubes []Cube `yaml:"cubes"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(file.Cubes) == 0 {
		return nil, fmt.Errorf("%s: no cubes", path)
	}
	return file.Cubes, nil
}

// Check is every way the model breaks the conventions; none means semantic/cube.js can serve it safely.
func (m *Model) Check() []error {
	var errs []error
	for _, env := range core.Envs {
		cubes := m.Envs[env]
		byName := map[string]Cube{}
		for _, c := range cubes {
			at := func(format string, args ...any) {
				errs = append(errs, fmt.Errorf("%s: cube %s: %s", c.File, c.Name, fmt.Sprintf(format, args...)))
			}
			if c.Name == "" {
				at("no name")
				continue
			}
			if prev, dup := byName[c.Name]; dup {
				at("also in %s", prev.File)
			}
			byName[c.Name] = c
			if (c.SQL == "") == (c.SQLTable == "") {
				at("needs sql or sql_table (one of them)")
			}
			if c.Meta.Service != c.Service {
				at("meta.service is %q, want the folder name %q", c.Meta.Service, c.Service)
			}
			keys := 0
			for _, d := range c.Dimensions {
				if d.PrimaryKey {
					keys++
				}
			}
			if keys != 1 {
				at("%d primary key dimensions, want 1", keys)
			}
			switch dev := c.developerOnly(); {
			case dev && !c.Meta.DeveloperOnly:
				at("its name makes it developer only: set meta.developer_only: true")
			case !dev && c.Meta.DeveloperOnly:
				at("meta.developer_only needs a name starting with %s (semantic/cube.js refuses users by name)", strings.Join(developerOnlyPrefixes, " or "))
			case !dev && !c.dimension(TenantDimension):
				at("no %s dimension: users are filtered on it (or make the cube developer only)", TenantDimension)
			case !dev && c.source() != "default":
				at("data_source %s is not per business: make the cube developer only", c.source())
			}
			for _, group := range [][]Member{c.Dimensions, c.Measures, c.Segments} {
				for _, mem := range group {
					for _, sql := range mem.sqls() {
						if col := secretColumns.FindString(sql); col != "" {
							at("member %s reads %s: secrets never become members", mem.Name, col)
						}
					}
				}
			}
		}
		for _, c := range cubes {
			for _, j := range c.Joins {
				target, ok := byName[j.Name]
				switch {
				case !ok:
					errs = append(errs, fmt.Errorf("%s: cube %s: joins %s, which %s has no cube of", c.File, c.Name, j.Name, env))
				case target.source() != c.source():
					errs = append(errs, fmt.Errorf("%s: cube %s: joins %s of another data source", c.File, c.Name, j.Name))
				}
			}
		}
	}
	return errs
}

// Counts is how many cubes each environment has, for a summary line.
func (m *Model) Counts() string {
	var parts []string
	for _, env := range core.Envs {
		parts = append(parts, fmt.Sprintf("%s %d", env, len(m.Envs[env])))
	}
	return strings.Join(parts, ", ")
}
