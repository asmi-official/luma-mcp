package knowledge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"luma-mcp/internal/core"
)

// Load reads the knowledge base under root. Problems that make it unusable
// (bad JSON, a service without service.json) are errors, all reported together;
// things worth a look (unknown relation names) are warnings.
func Load(root string) (*Base, []string, error) {
	if _, err := os.Stat(root); err != nil {
		return nil, nil, err
	}
	var errs []error
	b := &Base{Routes: map[core.Env]ProxyRoutes{}}

	b.Platform, errs = readDocs(filepath.Join(root, "platform"), false, errs)
	b.UIs, errs = loadUIs(root, errs)
	b.Services, errs = loadServices(root, errs)
	for _, env := range core.Envs {
		var r ProxyRoutes
		r, errs = loadRoutes(root, env, errs)
		b.Routes[env] = r
	}
	if len(errs) > 0 {
		return nil, nil, errors.Join(errs...)
	}
	warnings := b.warnings()
	old, _ := filepath.Glob(filepath.Join(root, "proxy", "routes.*.json"))
	flat, _ := filepath.Glob(filepath.Join(root, "proxy", "*", "*.json"))
	if len(old)+len(flat) > 0 {
		warnings = append(warnings, "route files outside proxy/<env>/<app>/ are an old layout and are not read: run "+
			"go run ./cmd/luma-routes (it writes proxy/<env>/<app>/<service>.json and removes the old files)")
	}
	return b, warnings, nil
}

// loadUIs reads every web app: knowledge/ui/<app>/ui.json and its <env>/ docs.
func loadUIs(root string, errs []error) ([]UIApp, []error) {
	dir := filepath.Join(root, "ui")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []UIApp{}, errs
	}
	if err != nil {
		return nil, append(errs, err)
	}
	apps := []UIApp{}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), "ui.json")); err != nil {
			errs = append(errs, fmt.Errorf("ui/%s has no ui.json", e.Name()))
			continue
		}
		var app UIApp
		app, errs = loadUIApp(e.Name(), filepath.Join(dir, e.Name()), errs)
		apps = append(apps, app)
	}
	return apps, errs
}

func loadUIApp(name, dir string, errs []error) (UIApp, []error) {
	var meta UIMeta
	if err := readJSON(filepath.Join(dir, "ui.json"), &meta, false); err != nil {
		errs = append(errs, err)
	}
	app := UIApp{Name: name, Title: meta.Title, Repo: meta.Repo, Path: meta.Path, Envs: map[core.Env]UIEnv{}}
	for _, env := range core.Envs {
		var docs Docs
		docs, errs = readDocs(filepath.Join(dir, string(env)), false, errs)
		app.Envs[env] = UIEnv{
			EnvDocs: EnvDocs{Commit: meta.SourceCommits[env], Docs: docs},
			Areas:   orEmpty(meta.Areas[env]),
		}
	}
	return app, errs
}

// loadRoutes reads proxy/<env>/<app>/<service>.json into one list for the environment, each group marked with its app.
func loadRoutes(root string, env core.Env, errs []error) (ProxyRoutes, []error) {
	r := ProxyRoutes{Sources: []ProxySource{}, Groups: []ProxyGroup{}}
	files, _ := filepath.Glob(filepath.Join(root, "proxy", string(env), "*", "*.json"))
	slices.Sort(files)
	for _, f := range files {
		app := filepath.Base(filepath.Dir(f))
		var file ProxyFile
		if err := readJSON(f, &file, false); err != nil {
			errs = append(errs, err)
			continue
		}
		if file.Source != nil {
			src := *file.Source
			src.App = app
			r.Sources = append(r.Sources, src)
		}
		for _, g := range file.Groups {
			g.App = app
			r.Groups = append(r.Groups, g)
		}
	}
	return r, errs
}

func loadServices(root string, errs []error) ([]Service, []error) {
	dir := filepath.Join(root, "services")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []Service{}, errs
	}
	if err != nil {
		return nil, append(errs, err)
	}
	services := []Service{}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		s := Service{Name: e.Name(), Envs: map[core.Env]EnvDocs{}}
		metaPath := filepath.Join(dir, e.Name(), "service.json")
		if err := readJSON(metaPath, &s.ServiceMeta, false); err != nil {
			errs = append(errs, fmt.Errorf("services/%s: %w", e.Name(), err))
			continue
		}
		for _, env := range core.Envs {
			var docs Docs
			docs, errs = readDocs(filepath.Join(dir, e.Name(), string(env)), true, errs)
			s.Envs[env] = EnvDocs{Commit: s.SourceCommits[env], Docs: docs}
		}
		s.Schemas, s.Upstreams = orEmpty(s.Schemas), orEmpty(s.Upstreams)
		services = append(services, s)
	}
	return services, errs
}

// readDocs reads the .md files of dir (and of dir/usecase when withUsecases),
// named as paths without .md: "01-ringkasan", "usecase/po-buat". README.md is skipped.
func readDocs(dir string, withUsecases bool, errs []error) (Docs, []error) {
	docs := Docs{}
	subs := []string{""}
	if withUsecases {
		subs = append(subs, "usecase")
	}
	for _, sub := range subs {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || filepath.Ext(name) != ".md" || strings.EqualFold(name, "README.md") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, sub, name))
			if err != nil {
				errs = append(errs, err)
				continue
			}
			key := strings.TrimSuffix(name, ".md")
			if sub != "" {
				key = sub + "/" + key
			}
			docs[key] = strings.ReplaceAll(string(data), "\r\n", "\n")
		}
	}
	return docs, errs
}

func readJSON(path string, v any, optional bool) error {
	data, err := os.ReadFile(path)
	if optional && errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", filepath.ToSlash(path), err)
	}
	return nil
}

// warnings: relation names RelationsOf does not know (read as menyatakan).
func (b *Base) warnings() []string {
	unknown := map[string][]string{}
	for _, name := range b.Platform.Names() {
		RelationsOf(b.Platform[name], "platform/"+name, unknown)
	}
	for _, env := range core.Envs {
		for _, app := range b.UIs {
			docs := app.Envs[env].Docs
			for _, name := range docs.Names() {
				RelationsOf(docs[name], "ui/"+app.Name+"/"+string(env)+"/"+name, unknown)
			}
		}
		for _, s := range b.Services {
			docs := s.Envs[env].Docs
			for _, name := range docs.Names() {
				RelationsOf(docs[name], s.Name+"/"+string(env)+"/"+name, unknown)
			}
		}
	}
	var out []string
	for _, rel := range slices.Sorted(maps.Keys(unknown)) {
		where := slices.Compact(slices.Sorted(slices.Values(unknown[rel])))
		out = append(out, fmt.Sprintf("relation %q is not in knowledge.Relations (read as menyatakan): %s", rel, strings.Join(where, ", ")))
	}
	return out
}

// Counts summarizes the base for luma-index output.
func (b *Base) Counts() (docs int, services int, routeEnvs int) {
	docs = len(b.Platform)
	for _, env := range core.Envs {
		for _, app := range b.UIs {
			docs += len(app.Envs[env].Docs)
		}
		for _, s := range b.Services {
			docs += len(s.Envs[env].Docs)
		}
		if len(b.Routes[env].Groups) > 0 {
			routeEnvs++
		}
	}
	return docs, len(b.Services), routeEnvs
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
