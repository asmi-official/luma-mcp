package data

import (
	"context"
	"slices"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/tool"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type modelIn struct {
	Service string `json:"service,omitempty" jsonschema:"e.g. luma-backend-projek"`
	Cube    string `json:"cube,omitempty" jsonschema:"one cube with all its members, e.g. purchases; without it, the list of cubes"`
	tool.EnvArg
}

type brief struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

func briefs(ms []member) []brief {
	out := make([]brief, 0, len(ms))
	for _, x := range ms {
		t := x.ShortTitle
		if t == "" {
			t = x.Title
		}
		out = append(out, brief{x.Name, t, x.Type, x.Description})
	}
	return out
}

func (m *Module) model(ctx context.Context, rc core.RequestContext, in modelIn) (*mcp.CallToolResult, error) {
	env, err := envFor(rc, in.RequestedEnv())
	if err != nil {
		return nil, err
	}
	all, err := m.client.meta(ctx, rc, env)
	if err != nil {
		return nil, err
	}
	// a user never sees the developer-only cubes (cube.js refuses their queries anyway)
	if rc.Audience == core.User {
		all = slices.DeleteFunc(all, func(c cubeMeta) bool { return c.Meta.DeveloperOnly })
	}
	var chosen []cubeMeta
	for _, c := range all {
		if (in.Service == "" || c.Meta.Service == in.Service) && (in.Cube == "" || c.Name == in.Cube) {
			chosen = append(chosen, c)
		}
	}
	if len(chosen) == 0 {
		var services []string
		for _, c := range all {
			if c.Meta.Service != "" && !slices.Contains(services, c.Meta.Service) {
				services = append(services, c.Meta.Service)
			}
		}
		if len(services) == 0 {
			return nil, core.Errorf("no cube for that; the semantic layer has no cubes for %s", env)
		}
		return nil, core.Errorf("no cube for that; services with cubes: %s", strings.Join(services, ", "))
	}

	type docsOf struct {
		Service string   `json:"service"`
		Docs    []string `json:"docs"`
	}
	type otherCube struct {
		Cube    string `json:"cube"`
		Title   string `json:"title,omitempty"`
		Service string `json:"service,omitempty"`
	}
	type cubeOut struct {
		Cube        string  `json:"cube"`
		Title       string  `json:"title,omitempty"`
		Description string  `json:"description,omitempty"`
		Service     string  `json:"service,omitempty"`
		Measures    []brief `json:"measures"`
		Dimensions  []brief `json:"dimensions"`
		Segments    []brief `json:"segments"`
	}
	var services []string
	for _, c := range chosen {
		if c.Meta.Service != "" && !slices.Contains(services, c.Meta.Service) {
			services = append(services, c.Meta.Service)
		}
	}
	docs := []docsOf{}
	for _, svc := range services {
		var names []string
		if m.docs != nil {
			names = m.docs(ctx, svc, env)
		}
		docs = append(docs, docsOf{svc, orEmpty(names)})
	}
	// without one cube: an index. Every member of every cube is far over what a chat client keeps of one tool result
	// (Middleware AI cuts it at 4000 tokens), and the cubes at the end, karyawans among them, were lost
	if in.Cube == "" {
		type indexCube struct {
			Cube     string   `json:"cube"`
			Title    string   `json:"title,omitempty"`
			Measures []string `json:"measures"`
		}
		index := make([]indexCube, 0, len(chosen))
		for _, c := range chosen {
			measures := make([]string, 0, len(c.Measures))
			for _, x := range c.Measures {
				measures = append(measures, x.Name)
			}
			index = append(index, indexCube{c.Name, c.Title, measures})
		}
		return tool.JSON(map[string]any{
			"env": env, "cubes": index, "docs": docs,
			"next": "data_model with one of these cubes for its measures, dimensions and segments, then data_query",
		})
	}
	// the rest of those services' cubes, so asking for one cube does not hide e.g. the lines of a document
	others := []otherCube{}
	for _, c := range all {
		if slices.Contains(services, c.Meta.Service) && !slices.ContainsFunc(chosen, func(x cubeMeta) bool { return x.Name == c.Name }) {
			others = append(others, otherCube{c.Name, c.Title, c.Meta.Service})
		}
	}
	cubes := make([]cubeOut, 0, len(chosen))
	for _, c := range chosen {
		cubes = append(cubes, cubeOut{c.Name, c.Title, c.Description, c.Meta.Service,
			briefs(c.Measures), briefs(c.Dimensions), briefs(c.Segments)})
	}
	return tool.JSON(map[string]any{"env": env, "docs": docs, "other_cubes": others, "cubes": cubes})
}
