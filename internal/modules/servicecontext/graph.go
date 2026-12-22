package servicecontext

import (
	"container/heap"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/store"
)

// The relations between the things of the business (menus, screens, buttons, APIs,
// services, use cases, statuses, errors, rules, master data, settings, teams), per
// environment, so an answer follows them instead of guessing how things connect.
// Where they come from:
//   - ```relasi blocks in the documents: <from> | <relation> | <to>
//   - the proxy routes: <METHOD> /api/... diteruskan ke <service>
//   - the menu table of ui/00-menu: <parent> berisi <menu>, <menu> membuka <URL>
//   - service.json: <service> menyimpan data di <schema>
//   - the glossary: every name of a term is one thing (CPO, Customer PO, PO customer)

type link struct {
	knowledge.Edge
	fromKey, toKey string
}

type graph struct {
	// names by key: the glossary's term for its forms, else the name as first written
	names  map[string]string
	byNode map[string][]*link
	keys   []string // every key, sorted, for stable resolution
	// routes: "method" and a path pattern per API key; templates: a pattern per
	// error key written with printf verbs (%s). Compiled once per graph.
	routes    map[string]routePattern
	templates map[string]*regexp.Regexp
}

type routePattern struct {
	method string
	path   *regexp.Regexp
}

var (
	routeKey   = regexp.MustCompile(`^(get|post|put|patch|delete) (/\S+)$`)
	routeParam = regexp.MustCompile(`\{[^}]+\}`)
	printfVerb = regexp.MustCompile(`%[sdvwq]`)
)

// keyOf is a thing's key: its normalized name, the glossary's term for any of its
// forms (Customer PO -> CPO), and for an API its route with the parameters unnamed
// and no trailing slash (PUT /api/x/{id}/ and PUT /api/x/{sales_order_id} are one).
func (c *Catalog) keyOf(name string) string {
	key := knowledge.Normalize(name)
	if routeKey.MatchString(key) {
		return strings.TrimSuffix(routeParam.ReplaceAllString(key, "{}"), "/")
	}
	if t := c.glossary.TermOf(key); t != "" {
		return t
	}
	return key
}

// menuEdges reads the menu table of ui/00-menu: | `Menu` | Induk | URL | Area | Permission | Ringkas |
func menuEdges(text, source string) []knowledge.Edge {
	var edges []knowledge.Edge
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 5 {
			continue
		}
		menu, parent, url := knowledge.Cell(cells[1]), knowledge.Cell(cells[2]), knowledge.Cell(cells[3])
		if menu == "" {
			continue
		}
		if parent != "" && parent != "-" {
			edges = append(edges, knowledge.Edge{From: parent, Relation: "berisi", Kind: knowledge.Berisi, To: menu, Source: source})
		}
		if strings.HasPrefix(url, "/") {
			edges = append(edges, knowledge.Edge{From: menu, Relation: "membuka", Kind: knowledge.Alur, To: url, Source: source})
		}
	}
	return edges
}

func (c *Catalog) graph(env core.Env) *graph {
	c.mu.Lock()
	defer c.mu.Unlock()
	if g, ok := c.graphs[env]; ok {
		return g
	}
	g := c.buildGraph(env)
	c.graphs[env] = g
	return g
}

func (c *Catalog) buildGraph(env core.Env) *graph {
	var edges []knowledge.Edge
	for _, doc := range c.base.Platform.Names() {
		edges = append(edges, knowledge.RelationsOf(c.base.Platform[doc], Platform+"/"+doc, nil)...)
	}
	for _, app := range c.base.UIs {
		uiDocs := app.Envs[env].Docs
		prefix := store.UIOwner(app.Name) + "/"
		for _, doc := range uiDocs.Names() {
			edges = append(edges, knowledge.RelationsOf(uiDocs[doc], prefix+doc, nil)...)
			if doc == "00-menu" {
				edges = append(edges, menuEdges(uiDocs[doc], prefix+doc)...)
			}
		}
	}
	for _, s := range c.enabled {
		docs := s.Envs[env].Docs
		for _, doc := range docs.Names() {
			edges = append(edges, knowledge.RelationsOf(docs[doc], s.Name+"/"+doc, nil)...)
		}
		for _, schema := range s.Schemas {
			edges = append(edges, knowledge.Edge{From: s.Name, Relation: "menyimpan data di", Kind: knowledge.Berisi, To: schema, Source: "service.json"})
		}
	}
	for _, grp := range c.base.Routes[env].Groups {
		target := c.serviceOf(grp.Group, firstUpstream(grp))
		if target == "" {
			if target = firstUpstream(grp); target == "" {
				target = grp.Group
			}
		}
		for _, e := range grp.Endpoints {
			edges = append(edges, knowledge.Edge{From: e.Method + " " + e.Path, Relation: "diteruskan ke", Kind: knowledge.Alur, To: target, Source: "proxy"})
		}
	}

	g := &graph{names: map[string]string{}, byNode: map[string][]*link{}}
	for _, t := range c.glossary.Terms {
		g.names[knowledge.Normalize(t.Term)] = t.Term
	}
	for _, e := range edges {
		l := &link{Edge: e, fromKey: c.keyOf(e.From), toKey: c.keyOf(e.To)}
		if l.fromKey == l.toKey { // two names of one thing say nothing more
			continue
		}
		for _, kn := range [][2]string{{l.fromKey, e.From}, {l.toKey, e.To}} {
			if _, ok := g.names[kn[0]]; !ok {
				g.names[kn[0]] = kn[1]
			}
			g.byNode[kn[0]] = append(g.byNode[kn[0]], l)
		}
	}
	g.routes, g.templates = map[string]routePattern{}, map[string]*regexp.Regexp{}
	for k := range g.byNode {
		g.keys = append(g.keys, k)
		if m := routeKey.FindStringSubmatch(k); m != nil {
			re := "^" + strings.ReplaceAll(regexp.QuoteMeta(m[2]), `\{\}`, "[^/]+") + "$"
			if p, err := regexp.Compile(re); err == nil {
				g.routes[k] = routePattern{method: m[1], path: p}
			}
		} else if printfVerb.MatchString(k) {
			parts := printfVerb.Split(k, -1)
			for i := range parts {
				parts[i] = regexp.QuoteMeta(parts[i])
			}
			if p, err := regexp.Compile(strings.Join(parts, ".+?")); err == nil {
				g.templates[k] = p
			}
		}
	}
	slices.Sort(g.keys)
	return g
}

// resolve is the nodes a name means, best first: the thing itself (any of its
// glossary names), an API path with real values matching its route ({id}), an
// error with its values filled matching its pattern (%s), then names containing it
// (most connected first).
func (c *Catalog) resolve(g *graph, name string, limit int) []string {
	key := c.keyOf(name)
	var found []string
	add := func(k string) {
		if _, ok := g.byNode[k]; ok && !slices.Contains(found, k) {
			found = append(found, k)
		}
	}
	add(key)
	route := routeKey.FindStringSubmatch(key)
	for _, k := range g.keys {
		if p, ok := g.routes[k]; ok {
			if route != nil && p.method == route[1] && p.path.MatchString(route[2]) {
				add(k)
			}
		} else if p, ok := g.templates[k]; ok && p.MatchString(key) {
			add(k)
		}
	}
	if len(found) < limit {
		var containing []string
		for _, k := range g.keys {
			if k != key && strings.Contains(k, key) {
				containing = append(containing, k)
			}
		}
		slices.SortStableFunc(containing, func(a, b string) int { return len(g.byNode[b]) - len(g.byNode[a]) })
		for _, k := range containing {
			if len(found) >= limit {
				break
			}
			add(k)
		}
	}
	if len(found) > limit {
		found = found[:limit]
	}
	return found
}

func line(e knowledge.Edge) string {
	return e.From + " —" + e.Relation + "→ " + e.To + "  [" + string(e.Kind) + "; " + e.Source + "]"
}

type exploreResult struct {
	Env          core.Env                    `json:"env"`
	Node         string                      `json:"node"`
	AlsoCalled   []string                    `json:"also_called,omitempty"`
	Meaning      string                      `json:"meaning,omitempty"`
	Relations    int                         `json:"relations"`
	Shown        int                         `json:"shown,omitempty"`
	ByKind       map[knowledge.Kind][]string `json:"by_kind"`
	OtherMatches []string                    `json:"other_matches"`
}

// Explore is one thing and everything related to it, by kind of relation.
func (c *Catalog) Explore(name string, env core.Env, limit int) (exploreResult, error) {
	g := c.graph(env)
	found := c.resolve(g, name, 8)
	if len(found) == 0 {
		return exploreResult{}, core.Errorf("nothing named like %q in the relations of %s; try search_service_docs, or another word for it", name, env)
	}
	best := found[0]
	edges := g.byNode[best]
	out := exploreResult{Env: env, Node: g.names[best], Relations: len(edges), ByKind: map[knowledge.Kind][]string{}, OtherMatches: []string{}}
	if len(edges) > limit {
		out.Shown = limit
		edges = edges[:limit]
	}
	for _, e := range edges {
		out.ByKind[e.Kind] = append(out.ByKind[e.Kind], line(e.Edge))
	}
	if t := c.glossary.Term(best); t != nil {
		out.AlsoCalled, out.Meaning = orEmpty(t.Aliases), t.Meaning
	}
	for _, k := range found[1:] {
		out.OtherMatches = append(out.OtherMatches, g.names[k])
	}
	return out, nil
}

// cost of a step: following the business (a flow, a rule, another name) is cheap;
// going up into a group and down to another member costs more, so it is taken only
// when nothing else connects them.
var cost = map[knowledge.Kind]float64{knowledge.Alur: 1, knowledge.Menyatakan: 1, knowledge.Mirip: 1, knowledge.Berisi: 1.5}

type pathResult struct {
	Env  core.Env `json:"env"`
	From string   `json:"from"`
	To   string   `json:"to"`
	Path []string `json:"path"`
	Note string   `json:"note,omitempty"`
}

// TracePath is the cheapest way from one thing to another through the relations,
// either direction, up to maxSteps steps.
func (c *Catalog) TracePath(fromName, toName string, env core.Env, maxSteps int) (pathResult, error) {
	g := c.graph(env)
	fromFound, toFound := c.resolve(g, fromName, 1), c.resolve(g, toName, 1)
	if len(fromFound) == 0 {
		return pathResult{}, core.Errorf("nothing named like %q in the relations of %s", fromName, env)
	}
	if len(toFound) == 0 {
		return pathResult{}, core.Errorf("nothing named like %q in the relations of %s", toName, env)
	}
	from, to := fromFound[0], toFound[0]
	out := pathResult{Env: env, From: g.names[from], To: g.names[to], Path: []string{}}
	if from == to {
		return out, nil
	}

	type state struct {
		cost  float64
		steps []*link
	}
	best := map[string]state{from: {}}
	pq := &queue{{key: from}}
	for pq.Len() > 0 {
		item := heap.Pop(pq).(qitem)
		here := best[item.key]
		if item.cost > here.cost { // stale entry
			continue
		}
		if item.key == to {
			break
		}
		if len(here.steps) >= maxSteps {
			continue
		}
		for _, e := range g.byNode[item.key] {
			other := e.toKey
			if other == item.key {
				other = e.fromKey
			}
			next := here.cost + cost[e.Kind]
			if s, ok := best[other]; ok && s.cost <= next {
				continue
			}
			best[other] = state{cost: next, steps: append(slices.Clone(here.steps), e)}
			heap.Push(pq, qitem{key: other, cost: next})
		}
	}
	found, ok := best[to]
	if !ok {
		out.Note = "no way within " + strconv.Itoa(maxSteps) + " steps: the documents may not write these relations yet"
		return out, nil
	}
	for _, e := range found.steps {
		out.Path = append(out.Path, line(e.Edge))
	}
	return out, nil
}

type qitem struct {
	key  string
	cost float64
}

type queue []qitem

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].cost != q[j].cost {
		return q[i].cost < q[j].cost
	}
	return q[i].key < q[j].key
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(qitem)) }
func (q *queue) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}

func itoa(n int) string { return strconv.Itoa(n) }
