// Package servicecontext is the knowledge module: the services, the web app and the
// business they run, per environment. Ported from samb-dev-mcp's service-context.
package servicecontext

import (
	"context"
	"log/slog"

	"luma-mcp/internal/core"
	"luma-mcp/internal/tool"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Module struct {
	source *Source
	log    *slog.Logger
}

func New(source *Source, log *slog.Logger) *Module { return &Module{source: source, log: log} }

func (m *Module) Name() string { return "service-context" }
func (m *Module) Title() string {
	return "Knowledge of the services and their business (flows, APIs, validation, rules), per environment"
}
func (m *Module) Instructions(a core.Audience) string { return instructions(a) }

type (
	listServicesIn struct{ tool.EnvArg }
	readPlatformIn struct {
		Doc string `json:"doc" jsonschema:"document name without .md"`
	}
	readUIIn struct {
		App string `json:"app,omitempty" jsonschema:"the web app, as list_services names it in ui_apps; may be left out when there is only one"`
		Doc string `json:"doc,omitempty" jsonschema:"document name without .md; 00-menu when left out"`
		tool.EnvArg
	}
	readServiceIn struct {
		Service string `json:"service" jsonschema:"a service as list_services names it"`
		Doc     string `json:"doc,omitempty" jsonschema:"document name without .md, e.g. 04-katalog-error or usecase/po-buat; 01-ringkasan when left out"`
		tool.EnvArg
	}
	searchIn struct {
		Query   string `json:"query" jsonschema:"words to find, e.g. 'credit limit' or 'status Released'"`
		Service string `json:"service,omitempty" jsonschema:"only this service, or platform, or ui (every web app), or ui/<app>"`
		Limit   int    `json:"limit,omitempty" jsonschema:"1 to 30; 10 when left out"`
		tool.EnvArg
	}
	traceRouteIn struct {
		Path   string `json:"path" jsonschema:"the URL or path the UI calls, with real ids or {params}, or a path on the service"`
		Method string `json:"method,omitempty" jsonschema:"GET, POST, PUT, PATCH, DELETE; all when left out"`
		tool.EnvArg
	}
	exploreIn struct {
		Name  string `json:"name" jsonschema:"e.g. 'SO Generation', 'CPO', 'failed to convert UOM', 'POST /api/sales-orders/123/submit'"`
		Limit int    `json:"limit,omitempty" jsonschema:"1 to 200; 60 when left out"`
		tool.EnvArg
	}
	tracePathIn struct {
		From     string `json:"from"`
		To       string `json:"to"`
		MaxSteps int    `json:"max_steps,omitempty" jsonschema:"1 to 8; 6 when left out"`
		tool.EnvArg
	}
	listRoutesIn struct {
		Service  string `json:"service,omitempty"`
		Upstream string `json:"upstream,omitempty" jsonschema:"an upstream host, e.g. service-matrix-kecil"`
		Search   string `json:"search,omitempty"`
		Limit    int    `json:"limit,omitempty" jsonschema:"1 to 300; 100 when left out"`
		tool.EnvArg
	}
	explainIn struct {
		Response string `json:"response" jsonschema:"the response body or error text, as pasted"`
		Path     string `json:"path,omitempty" jsonschema:"the URL or path of the request, e.g. /api/sales-orders/123/submit"`
		Method   string `json:"method,omitempty"`
		tool.EnvArg
	}
	compareIn struct {
		Name  string `json:"name" jsonschema:"a service, or ui/<app> for a web app"`
		From  string `json:"from,omitempty" jsonschema:"dev, uat or prod; prod when left out"`
		To    string `json:"to,omitempty" jsonschema:"dev, uat or prod; uat when left out"`
		Limit int    `json:"limit,omitempty" jsonschema:"1 to 100; 30 when left out"`
	}
)

// handler answers one call for the environment it is about, from the current catalog.
type handler[In any] func(ctx context.Context, c *Catalog, in In, env core.Env) (*mcp.CallToolResult, error)

// addTool registers a tool of this module: the environment of the call (core.RequestContext.EnvFor) and the catalog
// of the current index version are resolved before h runs.
func addTool[In any](m *Module, s *mcp.Server, rc core.RequestContext, t *mcp.Tool, h handler[In]) {
	tool.Add(s, rc, m.log, t, func(ctx context.Context, in In) (*mcp.CallToolResult, error) {
		env, err := rc.EnvFor(tool.Requested(in))
		if err != nil {
			return nil, err
		}
		c, err := m.source.Catalog(ctx)
		if err != nil {
			return nil, err
		}
		return h(ctx, c, in, env)
	})
}

// docResult is a document as markdown, headed by its environment when it has one.
func docResult(text string, env core.Env) (*mcp.CallToolResult, error) {
	if env != "" {
		text = "<!-- env: " + string(env) + " -->\n" + text
	}
	return tool.Text(text), nil
}

func (m *Module) Register(s *mcp.Server, rc core.RequestContext) {
	addTool(m, s, rc, &mcp.Tool{
		Name:  "list_services",
		Title: "List services",
		Description: "For one environment: the platform and UI documents; every service with what that environment runs of it, its " +
			"summary, documents, the commit they were written from, its database schemas and how many proxy endpoints reach it; " +
			"and the proxy upstreams with no knowledge here. Start here.",
	}, func(_ context.Context, c *Catalog, _ listServicesIn, env core.Env) (*mcp.CallToolResult, error) {
		if rc.Audience == core.User {
			return tool.JSON(c.ListServicesBrief(env))
		}
		return tool.JSON(c.ListServices(env))
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:        "read_platform_doc",
		Title:       "Read a platform document",
		Description: "A document of the business across the services, as list_services names it in platform_docs.",
	}, func(_ context.Context, c *Catalog, in readPlatformIn, _ core.Env) (*mcp.CallToolResult, error) {
		text, err := c.ReadPlatformDoc(in.Doc)
		if err != nil {
			return nil, err
		}
		return docResult(text, "")
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "read_ui_doc",
		Title: "Read a document of the web app",
		Description: "A document of a web app the users work in, for one environment: 00-menu (every menu, its URL and permission) " +
			"or a menu area (screens, buttons and the API each calls, form rules, messages, how to use it). list_services " +
			"names the apps and their documents in ui_apps.",
	}, func(_ context.Context, c *Catalog, in readUIIn, env core.Env) (*mcp.CallToolResult, error) {
		doc := in.Doc
		if doc == "" {
			doc = "00-menu"
		}
		text, err := c.ReadUIDoc(in.App, doc, env)
		if err != nil {
			return nil, err
		}
		return docResult(text, env)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "read_service_doc",
		Title: "Read a service document",
		Description: "One document of a service in one environment: 01-ringkasan (with the list of use cases), 02-alur, 03-database, " +
			"04-katalog-error, or a use case as usecase/<name> (list_services lists them all).",
	}, func(_ context.Context, c *Catalog, in readServiceIn, env core.Env) (*mcp.CallToolResult, error) {
		doc := in.Doc
		if doc == "" {
			doc = "01-ringkasan"
		}
		text, err := c.ReadDoc(in.Service, doc, env)
		if err != nil {
			return nil, err
		}
		return docResult(text, env)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "search_service_docs",
		Title: "Search the documents",
		Description: "The parts (sections under a heading) of the platform, UI and service documents of one environment holding the " +
			"words of query, best first: for an error message, a status, a table, a field or a term. Knows the glossary's " +
			"synonyms ('PO customer' finds CPO).",
	}, func(ctx context.Context, c *Catalog, in searchIn, env core.Env) (*mcp.CallToolResult, error) {
		r, err := c.Search(ctx, in.Query, in.Service, tool.Limit(in.Limit, 10, 30), env)
		if err != nil {
			return nil, err
		}
		return tool.JSON(r)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "trace_route",
		Title: "Trace an API",
		Description: "Where an API the UI calls goes in one environment: give the URL or path (/api/sales-orders/123/items, with real " +
			"ids or {params}), or a path on the service. Returns per matching endpoint the proxy group, the service, the path " +
			"there, the permission the proxy checks, the screens calling it and the lines of the service's use cases about it.",
	}, func(_ context.Context, c *Catalog, in traceRouteIn, env core.Env) (*mcp.CallToolResult, error) {
		r, err := c.TraceRoute(in.Path, in.Method, env)
		if err != nil {
			return nil, err
		}
		return tool.JSON(r)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "explore",
		Title: "Explore what is related",
		Description: "Everything related to one thing of the business in one environment, by kind (alur: what leads to or follows " +
			"it; berisi: what holds it or it holds; menyatakan: rules, requirements, where it is set, who handles it; " +
			"mirip: other names for it), each with the document it comes from. Give a menu, document, status, error " +
			"message, API (METHOD /api/...), service or term; other names it could mean are listed too.",
	}, func(_ context.Context, c *Catalog, in exploreIn, env core.Env) (*mcp.CallToolResult, error) {
		r, err := c.Explore(in.Name, env, tool.Limit(in.Limit, 60, 200))
		if err != nil {
			return nil, err
		}
		return tool.JSON(r)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "trace_path",
		Title: "Trace the way between two things",
		Description: "The shortest ways from one thing to another through the relations of one environment (either direction), " +
			"step by step with the document of each step: e.g. from 'CPO' to 'Invoice' (the flow), from an error to the " +
			"menu where its data is set, from a menu to the service behind it.",
	}, func(_ context.Context, c *Catalog, in tracePathIn, env core.Env) (*mcp.CallToolResult, error) {
		r, err := c.TracePath(in.From, in.To, env, tool.Limit(in.MaxSteps, 6, 8))
		if err != nil {
			return nil, err
		}
		return tool.JSON(r)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "list_routes",
		Title: "List APIs",
		Description: "The APIs of service-proxy in one environment: those reaching a service (service) or an upstream host without " +
			"knowledge (upstream), or whose group, path, target or scope holds search (e.g. 'retur', 'invoice:create').",
	}, func(_ context.Context, c *Catalog, in listRoutesIn, env core.Env) (*mcp.CallToolResult, error) {
		r, err := c.ListRoutes(in.Service, in.Upstream, in.Search, tool.Limit(in.Limit, 100, 300), env)
		if err != nil {
			return nil, err
		}
		return tool.JSON(r)
	})

	addTool(m, s, rc, &mcp.Tool{
		Name:  "explain_response",
		Title: "Explain a response",
		Description: "Finds where an API response or error message comes from: paste the body as copied from the browser (Inspect → " +
			"Network → Response) or the error text the user saw, and the URL if known. Reads the message and code fields of " +
			"the JSON and matches them against every message the documents of the environment quote (with %s/%d filled " +
			"in), the error catalog first; with path, also traces the API.",
	}, func(ctx context.Context, c *Catalog, in explainIn, env core.Env) (*mcp.CallToolResult, error) {
		r, err := c.ExplainResponse(ctx, in.Response, in.Path, in.Method, env)
		if err != nil {
			return nil, err
		}
		return tool.JSON(r)
	})

	if rc.Audience == core.Developer {
		addTool(m, s, rc, &mcp.Tool{
			Name:  "compare_envs",
			Title: "Compare environments",
			Description: "What changes for a service (or ui, the web app) between two environments: documents only in one, and the " +
				"sections whose text differs, as each has them. E.g. from prod to uat: what is in UAT and not yet in PROD.",
		}, func(_ context.Context, c *Catalog, in compareIn, _ core.Env) (*mcp.CallToolResult, error) {
			from, to := core.EnvProd, core.EnvUAT
			var ok bool
			if in.From != "" {
				if from, ok = core.ParseEnv(in.From); !ok {
					return nil, core.Errorf("from %q: want dev, uat or prod", in.From)
				}
			}
			if in.To != "" {
				if to, ok = core.ParseEnv(in.To); !ok {
					return nil, core.Errorf("to %q: want dev, uat or prod", in.To)
				}
			}
			r, err := c.CompareEnvs(in.Name, from, to, tool.Limit(in.Limit, 30, 100))
			if err != nil {
				return nil, err
			}
			return tool.JSON(r)
		})
	}

	s.AddPrompt(&mcp.Prompt{
		Name:        "jelaskan_error",
		Title:       "Jelaskan error",
		Description: "Menjelaskan respons atau pesan error dari aplikasi dalam bahasa yang mudah dipahami",
		Arguments: []*mcp.PromptArgument{
			{Name: "respons", Description: "respons atau pesan error yang disalin dari browser/aplikasi", Required: true},
			{Name: "url", Description: "URL request, bila tahu (Inspect → Network → Headers)"},
		},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		args := req.Params.Arguments
		at := ""
		if u := args["url"]; u != "" {
			at = " saat memanggil " + u
		}
		text := "Saya dapat respons ini dari aplikasi" + at + ":\n\n" + args["respons"] + "\n\n" +
			"Tolong jelaskan dengan bahasa sederhana (saya bukan programmer): ini error apa, kenapa terjadi, apa yang " +
			"bisa saya lakukan, dan apakah ini perlu dilaporkan ke tim IT. Pakai explain_response."
		return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: text}}}}, nil
	})
}
