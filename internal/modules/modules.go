// Package modules lists every module of the server.
//
// A module is a package under internal/modules returning a core.Module: its tools (registered with internal/tool),
// its part of the instructions per audience, and its own settings (read in the package, e.g. data.LoadSettings).
// Adding one is that package plus one entry in All. See "Menambah modul" in README.md.
package modules

import (
	"context"
	"errors"
	"log/slog"

	"luma-mcp/internal/core"
	"luma-mcp/internal/modules/data"
	"luma-mcp/internal/modules/servicecontext"
)

// Deps is what the server builds once at start and hands to the modules that need it.
type Deps struct {
	Log *slog.Logger
	// Knowledge is the knowledge index (hot reloaded), for modules that answer from it or point at its documents.
	Knowledge *servicecontext.Source
}

// All builds every module, in the order their tools and instructions appear. A module whose settings are wrong fails
// the start, with every such mistake listed.
func All(d Deps) ([]core.Module, error) {
	var errs []error
	must := func(m core.Module, err error) core.Module {
		errs = append(errs, err)
		return m
	}
	all := []core.Module{
		servicecontext.New(d.Knowledge, d.Log),
		must(newData(d)),
	}
	return all, errors.Join(errs...)
}

func newData(d Deps) (core.Module, error) {
	s, err := data.LoadSettings()
	return data.New(s, d.docNames, d.Log), err
}

// docNames are the knowledge documents of a service, so a module can point at what to read next.
func (d Deps) docNames(ctx context.Context, service string, env core.Env) []string {
	c, err := d.Knowledge.Catalog(ctx)
	if err != nil {
		return nil
	}
	return c.DocNames(service, env)
}
