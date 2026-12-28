package data

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/tool"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type modelIn struct {
	Service string   `json:"service,omitempty" jsonschema:"e.g. luma-backend-projek"`
	Cube    string   `json:"cube,omitempty" jsonschema:"one cube with all its members, e.g. purchases; without it, the list of cubes"`
	Cubes   []string `json:"cubes,omitempty" jsonschema:"several cubes at once with all their members, at most 5, e.g. purchases, products, karyawans"`
	tool.EnvArg
}

// maxCubes keeps one answer under what a chat client keeps of a tool result (Middleware AI: 4000 tokens).
const maxCubes = 5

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
	asked := slices.Clone(in.Cubes)
	if in.Cube != "" && !slices.Contains(asked, in.Cube) {
		asked = append(asked, in.Cube)
	}
	if len(asked) > maxCubes {
		return nil, core.Errorf("at most %d cubes at once: take the ones the question needs, then the others in another call", maxCubes)
	}
	var chosen []cubeMeta
	for _, c := range all {
		if (in.Service == "" || c.Meta.Service == in.Service) && (len(asked) == 0 || slices.Contains(asked, c.Name)) {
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
	// without a cube: an index. Every member of every cube is far over what a chat client keeps of one tool result
	// (Middleware AI cuts it at 4000 tokens), and the cubes at the end, karyawans among them, were lost
	if len(asked) == 0 {
		type indexCube struct {
			Cube     string   `json:"cube"`
			Title    string   `json:"title,omitempty"`
			Topics   string   `json:"topics,omitempty"`
			Measures []string `json:"measures"`
		}
		index := make([]indexCube, 0, len(chosen))
		for _, c := range chosen {
			measures := make([]string, 0, len(c.Measures))
			for _, x := range c.Measures {
				measures = append(measures, x.Name)
			}
			index = append(index, indexCube{c.Name, c.Title, c.Meta.Topics, measures})
		}
		out := map[string]any{
			"env": env, "today": today(), "cubes": index, "docs": docs,
			"next": "when ready_queries cover the question, data_query right away; else data_model with cubes: every one the question needs, in one call, for their measures, dimensions and segments; then data_query",
		}
		if rc.Audience == core.User {
			out["how_to_answer"] = ownerGuide
			ready, err := recipesFor(chosen)
			if err != nil {
				return nil, err
			}
			if len(ready) > 0 {
				out["ready_queries"], out["ready_queries_note"] = ready, recipesNote
			}
		}
		// compact, without indentation: the list has to stay under a client's limit as cubes are added
		list, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		return tool.Text(string(list)), nil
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
	if len(asked) == 1 {
		return tool.JSON(map[string]any{"env": env, "docs": docs, "other_cubes": others, "cubes": cubes})
	}
	// several cubes: one compact line each and nothing around them, to stay small
	var b strings.Builder
	fmt.Fprintf(&b, "env: %s\n", env)
	for _, name := range asked {
		if !slices.ContainsFunc(chosen, func(c cubeMeta) bool { return c.Name == name }) {
			fmt.Fprintf(&b, "no cube %s: see the list (data_model without arguments)\n", name)
		}
	}
	for _, c := range cubes {
		line, err := json.Marshal(c)
		if err != nil {
			return nil, err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return tool.Text(b.String()), nil
}
