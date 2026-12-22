// Package knowledge reads the knowledge base in the samb-dev-mcp layout:
//
//	knowledge/
//	  platform/*.md                 the business across services (same for every env)
//	  proxy/<env>/<app>/<service>.json  the APIs of one service in that env, by app (made by luma-routes)
//	  ui/<app>/ui.json, <env>/*.md  each web app: 00-menu and one doc per menu area
//	  services/<service>/service.json
//	  services/<service>/<env>/     01-ringkasan, 02-alur, 03-database, 04-katalog-error, usecase/*.md
package knowledge

import (
	"maps"
	"path/filepath"
	"slices"

	"luma-mcp/internal/core"
)

// EnvRule is what an environment runs of a repo: the tip of a branch, the newest
// tag matching a glob, or the latest release. Review says why a person should check it.
type EnvRule struct {
	Branch  string `json:"branch,omitempty"`
	Tag     string `json:"tag,omitempty"`
	Release bool   `json:"release,omitempty"`
	Review  string `json:"review,omitempty"`
}

func (r *EnvRule) Label() string {
	switch {
	case r == nil:
		return "not deployed"
	case r.Branch != "":
		return "branch " + r.Branch
	case r.Tag != "":
		return "newest tag " + r.Tag
	default:
		return "latest release"
	}
}

// ServiceMeta is knowledge/services/<service>/service.json.
type ServiceMeta struct {
	Title string `json:"title"`
	// App is the system the service belongs to (e.g. luma, middleware-ai): its routes go to proxy/<env>/<app>/. Several
	// services can share one; empty: the service's own name.
	App                string                `json:"app,omitempty"`
	Repo               string                `json:"repo"`
	Environments       map[core.Env]*EnvRule `json:"environments"`
	EnvironmentsPinned bool                  `json:"environments_pinned,omitempty"`
	Schemas            []string              `json:"schemas"`
	Upstreams          []string              `json:"upstreams"`
	SourceCommits      map[core.Env]*string  `json:"source_commits"`
	Logs               []string              `json:"logs,omitempty"`
	// Routes tells luma-routes what the code applies outside the route declarations.
	Routes *RouteConfig `json:"routes,omitempty"`
}

// RouteConfig: Checks applied to every route by a global middleware (e.g. "auth"),
// and Public exceptions copied from the code: "METHOD /path" (method * = any,
// a trailing * = any rest of the path) mapped to the check that applies instead
// ("" = none, e.g. "signed link").
type RouteConfig struct {
	Source string            `json:"source,omitempty"` // where in the code these come from
	Checks []string          `json:"checks,omitempty"`
	Public map[string]string `json:"public,omitempty"`
}

// Docs are documents by name: "01-ringkasan", "usecase/po-buat".
type Docs map[string]string

// Names in a stable order: top-level docs first, then usecase/, each sorted.
func (d Docs) Names() []string {
	names := slices.Collect(maps.Keys(d))
	slices.SortFunc(names, func(a, b string) int {
		ua, ub := len(a) > 8 && a[:8] == "usecase/", len(b) > 8 && b[:8] == "usecase/"
		if ua != ub {
			if ua {
				return 1
			}
			return -1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	return names
}

// EnvDocs are the documents of one environment and the commit they describe.
type EnvDocs struct {
	Commit *string `json:"commit"`
	Docs   Docs    `json:"docs"`
}

type Service struct {
	Name string `json:"name"` // folder name = repo name
	ServiceMeta
	Envs map[core.Env]EnvDocs `json:"envs"`
}

// ProxyEndpoint: what the UI calls (/api/..., params as {name}), where it goes on
// the upstream, and the Keycloak scopes it needs (none: any logged-in user).
type ProxyEndpoint struct {
	Method string   `json:"method"`
	Path   string   `json:"path"`
	Target string   `json:"target"`
	Scopes []string `json:"scopes"`
}

type ProxyGroup struct {
	// App is the system of the service behind the group (its folder in proxy/<env>/).
	App       string          `json:"app,omitempty"`
	Group     string          `json:"group"`
	Upstreams []string        `json:"upstreams"`
	Endpoints []ProxyEndpoint `json:"endpoints"`
}

type ProxySource struct {
	App    string `json:"app,omitempty"`
	Repo   string `json:"repo"`
	File   string `json:"file"`
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
}

// ProxyFile is knowledge/proxy/<env>/<app>/<service>.json: the routes of one service.
type ProxyFile struct {
	Source *ProxySource `json:"source"`
	Groups []ProxyGroup `json:"groups"`
}

// ProxyRoutes are the routes of one environment, every file together.
type ProxyRoutes struct {
	Sources []ProxySource `json:"sources"`
	Groups  []ProxyGroup  `json:"groups"`
}

// ProxyFilePath is where luma-routes writes the routes of one service in one environment.
func ProxyFilePath(knowledgeDir string, env core.Env, app, service string) string {
	return filepath.Join(knowledgeDir, "proxy", string(env), app, service+".json")
}

// AppOf is the system a service belongs to: its app, else its own name.
func (s Service) AppOf() string {
	if s.App != "" {
		return s.App
	}
	return s.Name
}

// UIMeta is knowledge/ui/<app>/ui.json.
type UIMeta struct {
	Title         string                `json:"title"`
	Repo          string                `json:"repo"`
	Path          string                `json:"path"`
	Environments  map[core.Env]*EnvRule `json:"environments,omitempty"` // what each env runs of the repo
	Areas         map[core.Env][]string `json:"areas"`
	SourceCommits map[core.Env]*string  `json:"source_commits"`
}

// UIApp is one web app users work in: knowledge/ui/<name>/ui.json and
// knowledge/ui/<name>/<env>/*.md.
type UIApp struct {
	Name  string             `json:"name"`
	Title string             `json:"title"`
	Repo  string             `json:"repo"`
	Path  string             `json:"path"`
	Envs  map[core.Env]UIEnv `json:"envs"`
}

type UIEnv struct {
	EnvDocs
	Areas []string `json:"areas"`
}

// Base is the whole knowledge base.
type Base struct {
	Platform Docs                     `json:"platform"`
	UIs      []UIApp                  `json:"uis"`
	Services []Service                `json:"services"`
	Routes   map[core.Env]ProxyRoutes `json:"routes"`
}

// UIApp by name, nil when unknown.
func (b *Base) UIApp(name string) *UIApp {
	for i := range b.UIs {
		if b.UIs[i].Name == name {
			return &b.UIs[i]
		}
	}
	return nil
}

// Service by name, nil when unknown.
func (b *Base) Service(name string) *Service {
	for i := range b.Services {
		if b.Services[i].Name == name {
			return &b.Services[i]
		}
	}
	return nil
}
