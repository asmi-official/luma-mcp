// Package server assembles an MCP server for one caller from the enabled modules.
package server

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"luma-mcp/internal/audit"
	"luma-mcp/internal/core"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Builder struct {
	modules      []core.Module
	instructions map[core.Audience]string
	version      string
	log          *slog.Logger
}

// New serves the modules named in only (all when empty); an unknown name is an error.
func New(all []core.Module, only []string, version string, log *slog.Logger) (*Builder, error) {
	modules := all
	if len(only) > 0 {
		var names, unknown []string
		for _, m := range all {
			names = append(names, m.Name())
		}
		for _, n := range only {
			if !slices.Contains(names, n) {
				unknown = append(unknown, n)
			}
		}
		if len(unknown) > 0 {
			return nil, fmt.Errorf("MCP_MODULES: no module %s; modules: %s", strings.Join(unknown, ", "), strings.Join(names, ", "))
		}
		modules = slices.DeleteFunc(slices.Clone(all), func(m core.Module) bool { return !slices.Contains(only, m.Name()) })
	}
	b := &Builder{modules: modules, version: version, log: log, instructions: map[core.Audience]string{}}
	for _, a := range []core.Audience{core.Developer, core.User} {
		b.instructions[a] = b.instructionsFor(a)
	}
	return b, nil
}

// instructionsFor has one section per module, so a client reads what each group of
// tools is for; a module with nothing for an audience has no section.
func (b *Builder) instructionsFor(a core.Audience) string {
	type section struct{ title, text string }
	var sections []section
	for _, m := range b.modules {
		if t := m.Instructions(a); t != "" {
			sections = append(sections, section{m.Title(), t})
		}
	}
	if len(sections) == 1 {
		return sections[0].text
	}
	var parts []string
	for _, s := range sections {
		parts = append(parts, "# "+s.title+"\n\n"+s.text)
	}
	return strings.Join(parts, "\n\n")
}

// Build is a server for who asks: the tools, schemas and instructions of their audience.
func (b *Builder) Build(rc core.RequestContext) *mcp.Server {
	s := mcp.NewServer(
		&mcp.Implementation{Name: "luma-mcp", Version: b.version},
		&mcp.ServerOptions{Instructions: b.instructions[rc.Audience], Logger: b.log},
	)
	s.AddReceivingMiddleware(audit.Middleware(b.log, rc))
	for _, m := range b.modules {
		m.Register(s, rc)
	}
	return s
}
