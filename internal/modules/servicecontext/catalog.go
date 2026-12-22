package servicecontext

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/store"
)

// What search_service_docs and the graph call the platform and UI documents.
const (
	Platform = store.OwnerPlatform
	UI       = store.OwnerUI
)

const (
	summaryLength = 400
	snippetLength = 1200
)

// Catalog answers from one version of the knowledge base. It is immutable apart
// from the per-environment caches it builds on first use.
type Catalog struct {
	base     *knowledge.Base
	enabled  []knowledge.Service
	glossary *knowledge.Glossary
	search   Searcher

	mu        sync.Mutex
	graphs    map[core.Env]*graph
	templates map[core.Env][]template
}

// Searcher is the full-text search over sections (the store).
type Searcher interface {
	Search(ctx context.Context, p store.SearchParams) ([]store.SearchHit, error)
}

// NewCatalog serves the services named in only (all when empty); unknown names are an error.
func NewCatalog(b *knowledge.Base, only []string, search Searcher) (*Catalog, error) {
	enabled := b.Services
	if len(only) > 0 {
		var unknown []string
		for _, name := range only {
			if b.Service(name) == nil {
				unknown = append(unknown, name)
			}
		}
		if len(unknown) > 0 {
			return nil, core.Errorf("CONTEXT_SERVICES: no service %s in the index; services: %s",
				strings.Join(unknown, ", "), strings.Join(serviceNames(b.Services), ", "))
		}
		enabled = slices.DeleteFunc(slices.Clone(b.Services), func(s knowledge.Service) bool { return !slices.Contains(only, s.Name) })
	}
	return &Catalog{
		base:      b,
		enabled:   enabled,
		glossary:  knowledge.ParseGlossary(b.Platform[knowledge.GlossaryDoc]),
		search:    search,
		graphs:    map[core.Env]*graph{},
		templates: map[core.Env][]template{},
	}, nil
}

func serviceNames(ss []knowledge.Service) []string {
	names := make([]string, len(ss))
	for i, s := range ss {
		names[i] = s.Name
	}
	return names
}

func (c *Catalog) service(name string) (*knowledge.Service, error) {
	for i := range c.enabled {
		if c.enabled[i].Name == name {
			return &c.enabled[i], nil
		}
	}
	return nil, core.Errorf("no service %s; services: %s", name, strings.Join(serviceNames(c.enabled), ", "))
}

func readFrom(owner string, docs knowledge.Docs, doc, missing string) (string, error) {
	if text, ok := docs[doc]; ok {
		return text, nil
	}
	if len(docs) == 0 {
		return "", core.Errorf("%s", missing)
	}
	return "", core.Errorf("%s has no document %s; documents: %s", owner, doc, strings.Join(docs.Names(), ", "))
}

func (c *Catalog) ReadDoc(name, doc string, env core.Env) (string, error) {
	s, err := c.service(name)
	if err != nil {
		return "", err
	}
	docs := s.Envs[env].Docs
	var missing string
	if s.Environments[env] == nil {
		missing = name + " is not deployed to " + string(env)
	} else {
		missing = name + " has no documents for " + string(env) + " yet"
		var written []string
		for _, e := range core.Envs {
			if len(s.Envs[e].Docs) > 0 {
				written = append(written, string(e))
			}
		}
		if len(written) > 0 {
			missing += " (written for: " + strings.Join(written, ", ") + ")"
		}
	}
	return readFrom(name+" ("+string(env)+")", docs, doc, missing)
}

// DocNames are the documents of a service for one environment (none when there is
// no such service): what to read next about data of that service.
func (c *Catalog) DocNames(name string, env core.Env) []string {
	s, err := c.service(name)
	if err != nil {
		return nil
	}
	return s.Envs[env].Docs.Names()
}

func (c *Catalog) ReadPlatformDoc(doc string) (string, error) {
	return readFrom(Platform, c.base.Platform, doc, "no platform documents yet")
}

// uiApp is the web app a call names; with only one app, the name may be left out.
// "ui/<app>" is accepted too.
func (c *Catalog) uiApp(name string) (*knowledge.UIApp, error) {
	name = strings.TrimPrefix(name, UI+"/")
	if name == "" || name == UI {
		if len(c.base.UIs) == 1 {
			return &c.base.UIs[0], nil
		}
		if len(c.base.UIs) == 0 {
			return nil, core.Errorf("no web app documents yet")
		}
		return nil, core.Errorf("name the web app: %s", strings.Join(c.uiAppNames(), ", "))
	}
	if app := c.base.UIApp(name); app != nil {
		return app, nil
	}
	return nil, core.Errorf("no web app %s; apps: %s", name, strings.Join(c.uiAppNames(), ", "))
}

func (c *Catalog) uiAppNames() []string {
	names := make([]string, len(c.base.UIs))
	for i, a := range c.base.UIs {
		names[i] = a.Name
	}
	return names
}

func (c *Catalog) ReadUIDoc(appName, doc string, env core.Env) (string, error) {
	app, err := c.uiApp(appName)
	if err != nil {
		return "", err
	}
	return readFrom(store.UIOwner(app.Name)+" ("+string(env)+")", app.Envs[env].Docs, doc,
		"no documents of the web app "+app.Name+" for "+string(env)+" yet")
}

type uiAppDocs struct {
	App   string   `json:"app"`
	Title string   `json:"title"`
	Docs  []string `json:"docs"`
}

func (c *Catalog) uiApps(env core.Env) []uiAppDocs {
	out := []uiAppDocs{}
	for _, a := range c.base.UIs {
		out = append(out, uiAppDocs{App: a.Name, Title: a.Title, Docs: a.Envs[env].Docs.Names()})
	}
	return out
}

var blankLine = regexp.MustCompile(`\n\s*\n`)

// summaryOf is the first paragraph of the overview (01-ringkasan, or the first document).
func summaryOf(docs knowledge.Docs) string {
	overview, ok := docs["01-ringkasan"]
	if !ok {
		if names := docs.Names(); len(names) > 0 {
			overview = docs[names[0]]
		}
	}
	for _, p := range blankLine.Split(overview, -1) {
		if t := strings.TrimSpace(p); t != "" && !strings.HasPrefix(t, "#") {
			return cut(strings.Join(strings.Fields(t), " "), summaryLength)
		}
	}
	return ""
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// serviceOf is the service behind a proxy group: by its upstream host, else by the
// group's host in PROD or UAT (DEV points at cluster IPs).
func (c *Catalog) serviceOf(group, host string) string {
	byHost := func(h string) string {
		if h == "" {
			return ""
		}
		for _, s := range c.base.Services {
			if slices.Contains(s.Upstreams, h) {
				return s.Name
			}
		}
		return ""
	}
	elsewhere := func(e core.Env) string {
		for _, g := range c.base.Routes[e].Groups {
			if g.Group == group && len(g.Upstreams) > 0 {
				return g.Upstreams[0]
			}
		}
		return ""
	}
	for _, h := range []string{host, elsewhere(core.EnvProd), elsewhere(core.EnvUAT)} {
		if name := byHost(h); name != "" {
			return name
		}
	}
	return ""
}

func firstUpstream(g knowledge.ProxyGroup) string {
	if len(g.Upstreams) > 0 {
		return g.Upstreams[0]
	}
	return ""
}

type serviceBrief struct {
	Service string   `json:"service"`
	Title   string   `json:"title"`
	Summary *string  `json:"summary"`
	Docs    []string `json:"docs"`
}

type briefList struct {
	Env                 core.Env       `json:"env"`
	PlatformDocs        []string       `json:"platform_docs"`
	UIApps              []uiAppDocs    `json:"ui_apps"`
	Services            []serviceBrief `json:"services"`
	ServicesWithoutDocs []string       `json:"services_without_docs"`
}

// ListServicesBrief is what a business user's assistant needs to choose where to
// read: the documented services in full, the others by name.
func (c *Catalog) ListServicesBrief(env core.Env) briefList {
	out := briefList{Env: env, PlatformDocs: c.base.Platform.Names(), UIApps: c.uiApps(env),
		Services: []serviceBrief{}, ServicesWithoutDocs: []string{}}
	for _, s := range c.enabled {
		docs := s.Envs[env].Docs
		if len(docs) == 0 {
			out.ServicesWithoutDocs = append(out.ServicesWithoutDocs, s.Name+": "+s.Title)
			continue
		}
		out.Services = append(out.Services, serviceBrief{Service: s.Name, Title: s.Title, Summary: nonEmpty(summaryOf(docs)), Docs: docs.Names()})
	}
	return out
}

type serviceFull struct {
	Service        string     `json:"service"`
	Title          string     `json:"title"`
	Runs           string     `json:"runs"`
	Summary        *string    `json:"summary"`
	Docs           []string   `json:"docs"`
	SourceCommit   *string    `json:"source_commit"`
	DocumentedEnvs []core.Env `json:"documented_envs"`
	Schemas        []string   `json:"schemas"`
	ProxyEndpoints int        `json:"proxy_endpoints"`
}

type upstreamCount struct {
	Host      string `json:"host"`
	Endpoints int    `json:"endpoints"`
}

type fullList struct {
	Env                      core.Env                `json:"env"`
	PlatformDocs             []string                `json:"platform_docs"`
	UIApps                   []uiAppDocs             `json:"ui_apps"`
	Proxy                    []knowledge.ProxySource `json:"proxy"`
	Services                 []serviceFull           `json:"services"`
	ProxyUpstreamsWithoutKnw []upstreamCount         `json:"proxy_upstreams_without_knowledge"`
}

func (c *Catalog) ListServices(env core.Env) fullList {
	endpoints := map[string]int{}
	var unmapped []upstreamCount
	for _, g := range c.base.Routes[env].Groups {
		host := firstUpstream(g)
		if svc := c.serviceOf(g.Group, host); svc != "" {
			endpoints[svc] += len(g.Endpoints)
			continue
		}
		key := host
		if key == "" {
			key = g.Group
		}
		i := slices.IndexFunc(unmapped, func(u upstreamCount) bool { return u.Host == key })
		if i < 0 {
			unmapped = append(unmapped, upstreamCount{Host: key})
			i = len(unmapped) - 1
		}
		unmapped[i].Endpoints += len(g.Endpoints)
	}
	out := fullList{Env: env, PlatformDocs: c.base.Platform.Names(), UIApps: c.uiApps(env),
		Proxy: c.base.Routes[env].Sources, Services: []serviceFull{}, ProxyUpstreamsWithoutKnw: orEmpty(unmapped)}
	for _, s := range c.enabled {
		documented := []core.Env{}
		for _, e := range core.Envs {
			if len(s.Envs[e].Docs) > 0 {
				documented = append(documented, e)
			}
		}
		out.Services = append(out.Services, serviceFull{
			Service: s.Name, Title: s.Title, Runs: s.Environments[env].Label(),
			Summary: nonEmpty(summaryOf(s.Envs[env].Docs)), Docs: s.Envs[env].Docs.Names(),
			SourceCommit: s.Envs[env].Commit, DocumentedEnvs: documented, Schemas: s.Schemas,
			ProxyEndpoints: endpoints[s.Name],
		})
	}
	return out
}

type searchHit struct {
	Service      string `json:"service"`
	Doc          string `json:"doc"`
	Heading      string `json:"heading"`
	MatchedWords string `json:"matched_words"`
	Text         string `json:"text"`
}

type searchResult struct {
	Env  core.Env    `json:"env"`
	Hits []searchHit `json:"hits"`
}

// Search returns the sections holding the most of the query's words first, then the
// best ranked. A glossary word matches any of its forms: "CPO" finds "Customer PO".
func (c *Catalog) Search(ctx context.Context, query, owner string, limit int, env core.Env) (searchResult, error) {
	var uiOwners []string
	for _, a := range c.base.UIs {
		uiOwners = append(uiOwners, store.UIOwner(a.Name))
	}
	var owners []string
	switch {
	case owner == Platform:
		owners = []string{Platform}
	case owner == UI:
		owners = uiOwners
		if len(owners) == 0 {
			return searchResult{}, core.Errorf("no web app documents yet")
		}
	case strings.HasPrefix(owner, UI+"/"):
		app, err := c.uiApp(owner)
		if err != nil {
			return searchResult{}, err
		}
		owners = []string{store.UIOwner(app.Name)}
	case owner != "":
		if _, err := c.service(owner); err != nil {
			return searchResult{}, err
		}
		owners = []string{owner}
	case len(c.enabled) != len(c.base.Services):
		owners = append(append([]string{Platform}, uiOwners...), serviceNames(c.enabled)...)
	}
	groups := c.glossary.QueryGroups(query)
	if len(groups) == 0 {
		return searchResult{}, core.Errorf("query needs a word of two characters or more")
	}
	hits, err := c.search.Search(ctx, store.SearchParams{
		Env: env, Groups: groups, Owners: owners, Limit: limit,
		Exclude: []string{Platform + "/" + knowledge.GlossaryDoc},
	})
	if err != nil {
		return searchResult{}, err
	}
	out := searchResult{Env: env, Hits: []searchHit{}}
	for _, h := range hits {
		out.Hits = append(out.Hits, searchHit{
			Service: h.Owner, Doc: h.Doc, Heading: h.Heading,
			MatchedWords: itoa(h.Matched) + "/" + itoa(len(groups)),
			Text:         cut(h.Body, snippetLength),
		})
	}
	return out, nil
}

type changedSection struct {
	Doc     string `json:"doc"`
	Heading string `json:"heading"`
	From    string `json:"from"`
	To      string `json:"to"`
}

type envCommit struct {
	Env    core.Env `json:"env"`
	Commit *string  `json:"commit"`
}

type comparison struct {
	Name            string           `json:"name"`
	From            envCommit        `json:"from"`
	To              envCommit        `json:"to"`
	DocsOnlyInTo    []string         `json:"docs_only_in_to"`
	DocsOnlyInFrom  []string         `json:"docs_only_in_from"`
	ChangedSections []changedSection `json:"changed_sections"`
	More            int              `json:"more"`
}

// CompareEnvs is what changes for a service (or the web app) from one environment
// to another: documents added or removed, and the sections whose text differs.
func (c *Catalog) CompareEnvs(name string, from, to core.Env, limit int) (comparison, error) {
	pick := func(e core.Env) (knowledge.EnvDocs, error) {
		if name == UI || strings.HasPrefix(name, UI+"/") {
			app, err := c.uiApp(name)
			if err != nil {
				return knowledge.EnvDocs{}, err
			}
			return app.Envs[e].EnvDocs, nil
		}
		s, err := c.service(name)
		if err != nil {
			return knowledge.EnvDocs{}, err
		}
		return s.Envs[e], nil
	}
	a, err := pick(from)
	if err != nil {
		return comparison{}, err
	}
	b, _ := pick(to)
	if len(a.Docs) == 0 || len(b.Docs) == 0 {
		return comparison{}, core.Errorf("%s needs documents in both %s and %s to compare", name, from, to)
	}
	out := comparison{Name: name, From: envCommit{from, a.Commit}, To: envCommit{to, b.Commit},
		DocsOnlyInTo: []string{}, DocsOnlyInFrom: []string{}, ChangedSections: []changedSection{}}
	var changed []changedSection
	for _, doc := range b.Docs.Names() {
		before, ok := a.Docs[doc]
		if !ok {
			out.DocsOnlyInTo = append(out.DocsOnlyInTo, doc)
			continue
		}
		x, y := byHeading(doc, before), byHeading(doc, b.Docs[doc])
		for _, h := range headingsOf(doc, before, b.Docs[doc]) {
			if x[h] == y[h] {
				continue
			}
			changed = append(changed, changedSection{Doc: doc, Heading: h, From: cutOrMissing(x, h), To: cutOrMissing(y, h)})
		}
	}
	for _, doc := range a.Docs.Names() {
		if _, ok := b.Docs[doc]; !ok {
			out.DocsOnlyInFrom = append(out.DocsOnlyInFrom, doc)
		}
	}
	if len(changed) > limit {
		out.More = len(changed) - limit
		changed = changed[:limit]
	}
	out.ChangedSections = orEmpty(changed)
	return out, nil
}

func byHeading(doc, text string) map[string]string {
	m := map[string]string{}
	for _, s := range knowledge.SectionsOf(doc, text) {
		m[s.Heading] = s.Text
	}
	return m
}

func headingsOf(doc string, texts ...string) []string {
	var hs []string
	for _, t := range texts {
		for _, s := range knowledge.SectionsOf(doc, t) {
			if !slices.Contains(hs, s.Heading) {
				hs = append(hs, s.Heading)
			}
		}
	}
	return hs
}

func cutOrMissing(m map[string]string, h string) string {
	if t, ok := m[h]; ok {
		return cut(t, snippetLength)
	}
	return "(tidak ada)"
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
