// Command luma-index reads the knowledge base and rebuilds the PostgreSQL index
// from it. Running servers pick up the new index without a restart. It also checks
// the Cube model (semantic/cubes) when it is there: both are written by people and
// by the AI, and both are checked before they are used.
//
//	luma-index -check    # read and check only, no database (use in CI on every PR)
//	luma-index           # check, migrate, and replace the index
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"luma-mcp/internal/config"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/semantic"
	"luma-mcp/internal/store"
)

func main() {
	check := flag.Bool("check", false, "read and check the knowledge base without touching the database")
	dir := flag.String("dir", "", "knowledge directory (default LUMA_KNOWLEDGE_DIR or ./knowledge)")
	flag.Parse()

	if err := run(*check, *dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(check bool, dir string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if dir == "" {
		dir = cfg.KnowledgeDir
	}

	base, warnings, err := knowledge.Load(dir)
	if err != nil {
		return fmt.Errorf("knowledge base %s cannot be read:\n%w", dir, err)
	}
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	docs, services, routeEnvs := base.Counts()
	fmt.Printf("%s: %d documents, %d services, proxy routes for %d/3 environments\n", dir, docs, services, routeEnvs)
	if err := checkSemantic(cfg.SemanticDir); err != nil {
		return err
	}
	if check {
		return nil
	}

	if err := cfg.RequireDatabase(); err != nil {
		return err
	}
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}
	sections, err := st.ReplaceAll(ctx, base)
	if err != nil {
		return err
	}
	v, err := st.Version(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("index rebuilt: %d sections, version %d\n", sections, v)
	return nil
}

// checkSemantic holds the Cube model to its conventions. A folder without it (the
// server's image carries knowledge only) is skipped.
func checkSemantic(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}
	m, err := semantic.Load(dir)
	if err != nil {
		return fmt.Errorf("semantic model %s cannot be read:\n%w", dir, err)
	}
	if problems := m.Check(); len(problems) > 0 {
		return fmt.Errorf("semantic model %s breaks its conventions:\n%w", dir, errors.Join(problems...))
	}
	fmt.Printf("%s: cubes per environment: %s\n", dir, m.Counts())
	return nil
}
