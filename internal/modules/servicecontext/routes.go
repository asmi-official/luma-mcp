package servicecontext

import (
	"regexp"
	"slices"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/store"
)

const maxDocLines = 10

type endpointRef struct {
	group    *knowledge.ProxyGroup
	endpoint *knowledge.ProxyEndpoint
}

func (c *Catalog) endpointsOf(env core.Env) []endpointRef {
	var out []endpointRef
	groups := c.base.Routes[env].Groups
	for i := range groups {
		for j := range groups[i].Endpoints {
			out = append(out, endpointRef{&groups[i], &groups[i].Endpoints[j]})
		}
	}
	return out
}

// isParam: a path parameter as service-proxy writes it ({id}) or as Echo routes do (:id).
func isParam(seg string) bool {
	return (strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}")) || strings.HasPrefix(seg, ":")
}

func segments(path string) []string { return strings.Split(strings.TrimRight(path, "/"), "/") }

// pathMatches: a path the user gives (with real ids or {params}) against a proxy
// template. A template parameter takes any segment; a path parameter only a parameter.
func pathMatches(template, path string) bool {
	t, p := segments(template), segments(path)
	wildcard := len(t) > 0 && strings.HasPrefix(t[len(t)-1], "{*")
	if wildcard {
		// {*rest} takes the rest of the path, one segment or more
		t = t[:len(t)-1]
		if len(p) <= len(t) {
			return false
		}
		p = p[:len(t)]
	} else if len(t) != len(p) {
		return false
	}
	for i, seg := range t {
		if isParam(seg) {
			continue
		}
		if isParam(p[i]) || !strings.EqualFold(seg, p[i]) {
			return false
		}
	}
	return true
}

// normalizedPath has every parameter as *: how documents and proxy targets are compared.
func normalizedPath(path string) string {
	segs := segments(path)
	for i, s := range segs {
		if isParam(s) {
			segs[i] = "*"
		}
	}
	return strings.Join(segs, "/")
}

var (
	pathInLine   = regexp.MustCompile(`/[\w\-{}:./]*`)
	methodInLine = regexp.MustCompile(`\b(GET|POST|PUT|PATCH|DELETE)\b`)
)

type docLine struct {
	Doc  string `json:"doc"`
	Line string `json:"line"`
}

// linesNaming: lines of documents naming a path; a line naming methods must name this one.
func linesNaming(docs knowledge.Docs, filter func(string) bool, method, path string) []docLine {
	wanted := normalizedPath(path)
	found := []docLine{}
	for _, doc := range docs.Names() {
		if filter != nil && !filter(doc) {
			continue
		}
		for line := range strings.SplitSeq(docs[doc], "\n") {
			methods := methodInLine.FindAllString(line, -1)
			if len(methods) > 0 && !slices.Contains(methods, method) {
				continue
			}
			for _, p := range pathInLine.FindAllString(line, -1) {
				if normalizedPath(p) == wanted {
					found = append(found, docLine{Doc: doc, Line: strings.TrimSpace(line)})
					if len(found) >= maxDocLines {
						return found
					}
					break
				}
			}
		}
	}
	return found
}

// isRouteDoc: the documents a route's target is looked up in.
func isRouteDoc(doc string) bool { return strings.HasPrefix(doc, "usecase/") || doc == "01-ringkasan" }

// permission is the access checks the route applies, as the routes file lists
// them in scopes (e.g. "login", "admin"); none means the route checks nothing itself.
func permission(_ *knowledge.ProxyGroup, e *knowledge.ProxyEndpoint) string {
	if len(e.Scopes) == 0 {
		return "no access check on the route"
	}
	return "requires " + strings.Join(e.Scopes, ", ")
}

type endpointDetail struct {
	App        string    `json:"app,omitempty"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	ProxyGroup string    `json:"proxy_group"`
	Upstream   *string   `json:"upstream"`
	Service    *string   `json:"service"`
	Target     string    `json:"target"`
	Permission string    `json:"permission"`
	InUI       []docLine `json:"in_ui"`
	InDocs     []docLine `json:"in_docs,omitempty"`
	Note       string    `json:"note,omitempty"`
}

func (c *Catalog) describe(ref endpointRef, env core.Env) endpointDetail {
	host := firstUpstream(*ref.group)
	svc := c.serviceOf(ref.group.Group, host)
	d := endpointDetail{
		App: ref.group.App, Method: ref.endpoint.Method, Path: ref.endpoint.Path, ProxyGroup: ref.group.Group,
		Upstream: nonEmpty(host), Service: nonEmpty(svc), Target: ref.endpoint.Target,
		Permission: permission(ref.group, ref.endpoint),
		InUI:       []docLine{},
	}
	for _, app := range c.base.UIs {
		for _, l := range linesNaming(app.Envs[env].Docs, nil, ref.endpoint.Method, ref.endpoint.Path) {
			if len(d.InUI) < maxDocLines {
				d.InUI = append(d.InUI, docLine{Doc: store.UIOwner(app.Name) + "/" + l.Doc, Line: l.Line})
			}
		}
	}
	if svc == "" {
		d.Note = "no knowledge of this upstream here (its repo is not in knowledge/services/)"
		return d
	}
	d.InDocs = []docLine{}
	if s, err := c.service(svc); err == nil {
		d.InDocs = linesNaming(s.Envs[env].Docs, isRouteDoc, ref.endpoint.Method, ref.endpoint.Target)
	}
	return d
}

type traceResult struct {
	Env       core.Env                `json:"env"`
	Sources   []knowledge.ProxySource `json:"sources"`
	MatchedBy string                  `json:"matched_by"`
	Endpoints []endpointDetail        `json:"endpoints"`
}

var urlHost = regexp.MustCompile(`^https?://[^/]+`)

// TraceRoute: a URL or path the UI calls (/api/...), or a path on the service, to
// the endpoints it can be.
func (c *Catalog) TraceRoute(input, method string, env core.Env) (traceResult, error) {
	routes := c.base.Routes[env]
	if len(routes.Groups) == 0 {
		return traceResult{}, core.Errorf("no proxy routes for %s yet", env)
	}
	path := urlHost.ReplaceAllString(strings.TrimSpace(input), "")
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	withAPI := path
	if !strings.HasPrefix(path, "/api/") {
		withAPI = "/api/" + strings.TrimPrefix(path, "/")
	}
	all := c.endpointsOf(env)
	sameMethod := func(r endpointRef) bool { return method == "" || r.endpoint.Method == strings.ToUpper(method) }

	var found []endpointRef
	matchedBy := "path"
	for _, r := range all {
		if sameMethod(r) && pathMatches(r.endpoint.Path, withAPI) {
			found = append(found, r)
		}
	}
	if len(found) == 0 {
		matchedBy = "target"
		for _, r := range all {
			if sameMethod(r) && pathMatches(r.endpoint.Target, path) {
				found = append(found, r)
			}
		}
	}
	if len(found) == 0 {
		return traceResult{}, core.Errorf("no endpoint of service-proxy in %s matches %s", env, strings.TrimSpace(method+" "+input))
	}
	out := traceResult{Env: env, Sources: routes.Sources, MatchedBy: matchedBy}
	for _, r := range found {
		out.Endpoints = append(out.Endpoints, c.describe(r, env))
	}
	return out, nil
}

type routeSummary struct {
	App        string  `json:"app,omitempty"`
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	ProxyGroup string  `json:"proxy_group"`
	Upstream   *string `json:"upstream"`
	Target     string  `json:"target"`
	Permission string  `json:"permission"`
}

type routeList struct {
	Env       core.Env                `json:"env"`
	Sources   []knowledge.ProxySource `json:"sources"`
	Total     int                     `json:"total"`
	Endpoints []routeSummary          `json:"endpoints"`
}

// ListRoutes: the APIs reaching a service or an upstream, or holding a word.
func (c *Catalog) ListRoutes(service, upstream, search string, limit int, env core.Env) (routeList, error) {
	if service != "" {
		if _, err := c.service(service); err != nil {
			return routeList{}, err
		}
	}
	search = strings.ToLower(search)
	var found []endpointRef
	for _, r := range c.endpointsOf(env) {
		host := firstUpstream(*r.group)
		if upstream != "" && host != upstream {
			continue
		}
		if service != "" && c.serviceOf(r.group.Group, host) != service {
			continue
		}
		if search != "" && !slices.ContainsFunc(append([]string{r.group.Group, r.endpoint.Path, r.endpoint.Target}, r.endpoint.Scopes...),
			func(v string) bool { return strings.Contains(strings.ToLower(v), search) }) {
			continue
		}
		found = append(found, r)
	}
	out := routeList{Env: env, Sources: c.base.Routes[env].Sources, Total: len(found), Endpoints: []routeSummary{}}
	for i, r := range found {
		if i >= limit {
			break
		}
		out.Endpoints = append(out.Endpoints, routeSummary{
			App: r.group.App, Method: r.endpoint.Method, Path: r.endpoint.Path, ProxyGroup: r.group.Group,
			Upstream: nonEmpty(firstUpstream(*r.group)), Target: r.endpoint.Target, Permission: permission(r.group, r.endpoint),
		})
	}
	return out, nil
}
