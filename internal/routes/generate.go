package routes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/repos"
)

// Generate writes knowledge/proxy/<env>/<app>/<service>.json for every environment from the code of the services in
// base: one file per service, in the folder of its app (service.json "app", else its own name), so the services of one
// system sit together. The branch or tag each env runs is checked out (fetched first when fetch is true) and its routes read.
// Route files no service writes any more (and the older layouts) are removed. logf reports progress.
func Generate(base *knowledge.Base, knowledgeDir, reposDir string, fetch bool, logf func(string, ...any)) error {
	for _, env := range core.Envs {
		written := map[string]bool{}
		for _, svc := range base.Services {
			rule := svc.Environments[env]
			if rule == nil || svc.Repo == "" {
				continue
			}
			if rule.Branch == "" && rule.Tag == "" {
				logf("%s %s: only branch and tag rules are supported (got %s); skipped", svc.Name, env, rule.Label())
				continue
			}
			clone, commit, err := repos.Checkout(reposDir, svc.Repo, rule.Branch, rule.Tag, fetch)
			if err != nil {
				return fmt.Errorf("%s %s: %w", svc.Name, env, err)
			}
			rs, kind, err := Extract(clone)
			if err != nil {
				return fmt.Errorf("%s %s: %w", svc.Name, env, err)
			}
			if kind == "" {
				continue
			}
			short := commit[:min(12, len(commit))]
			file := knowledge.ProxyFile{
				Source: &knowledge.ProxySource{Repo: svc.Name + "@" + short, File: "routes declared in code (luma-routes)", Ref: string(env)},
				Groups: groups(svc, rs),
			}
			path := knowledge.ProxyFilePath(knowledgeDir, env, svc.AppOf(), svc.Name)
			if err := writeJSON(path, file); err != nil {
				return err
			}
			written[filepath.Clean(path)] = true
			logf("%s %s/%s: %d routes (%s, %s, %s)", env, svc.AppOf(), svc.Name, len(rs), kind, rule.Label(), short)
		}
		if err := removeStale(filepath.Join(knowledgeDir, "proxy", string(env)), written); err != nil {
			return err
		}
	}
	old, _ := filepath.Glob(filepath.Join(knowledgeDir, "proxy", "routes.*.json"))
	for _, f := range old {
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	return nil
}

// removeStale deletes the route files under dir that were not just written, and the app folders left empty.
func removeStale(dir string, written map[string]bool) error {
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	nested, _ := filepath.Glob(filepath.Join(dir, "*", "*.json"))
	for _, f := range append(files, nested...) {
		if !written[filepath.Clean(f)] {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
	}
	apps, _ := os.ReadDir(dir)
	for _, a := range apps {
		if a.IsDir() {
			_ = os.Remove(filepath.Join(dir, a.Name())) // only removes an empty folder
		}
	}
	return nil
}

// groups turns the routes of one service into proxy groups. Without a proxy in
// front, the path the web app calls is the path on the service (target = path),
// and the upstream is the service itself.
func groups(svc knowledge.Service, rs []Route) []knowledge.ProxyGroup {
	byGroup := map[string]*knowledge.ProxyGroup{}
	var order []string
	for _, r := range rs {
		g := byGroup[r.Group]
		if g == nil {
			g = &knowledge.ProxyGroup{Group: svc.Name + ":" + r.Group, Upstreams: []string{svc.Name}, Endpoints: []knowledge.ProxyEndpoint{}}
			byGroup[r.Group] = g
			order = append(order, r.Group)
		}
		g.Endpoints = append(g.Endpoints, knowledge.ProxyEndpoint{Method: r.Method, Path: r.Path, Target: r.Path, Scopes: checksFor(svc.Routes, r)})
	}
	sort.Strings(order)
	out := make([]knowledge.ProxyGroup, 0, len(order))
	for _, name := range order {
		out = append(out, *byGroup[name])
	}
	return out
}

// checksFor: the route's own checks after the service's global ones, unless a
// public rule from service.json matches it.
func checksFor(rc *knowledge.RouteConfig, r Route) []string {
	if rc != nil {
		for pattern, instead := range rc.Public {
			if publicMatches(pattern, r) {
				if instead == "" {
					return []string{}
				}
				return []string{instead}
			}
		}
	}
	var out []string
	if rc != nil {
		out = append(out, rc.Checks...)
	}
	for _, c := range r.Checks {
		out = addCheck(out, c)
	}
	if out == nil {
		return []string{}
	}
	return out
}

func publicMatches(pattern string, r Route) bool {
	method, p, ok := strings.Cut(strings.TrimSpace(pattern), " ")
	if !ok || (method != "*" && !strings.EqualFold(method, r.Method) && r.Method != "ANY") {
		return false
	}
	if rest, ok := strings.CutSuffix(p, "*"); ok {
		return strings.HasPrefix(r.Path, rest)
	}
	return p == r.Path
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
