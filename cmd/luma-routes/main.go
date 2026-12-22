// Command luma-routes writes knowledge/proxy/<env>/<app>/<service>.json (app =
// the system of the service, "app" in its service.json) from the code of every
// service in knowledge/services: the routes each backend declares (Express
// or Gin), the path the web apps call, and the access checks. luma-knowledge
// update runs it too.
//
//	luma-routes            # fetch each repo, read the branch each env runs, write the files
//	luma-routes -offline   # use the clones as they are
package main

import (
	"flag"
	"fmt"
	"os"

	"luma-mcp/internal/config"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/repos"
	"luma-mcp/internal/routes"
)

func main() {
	offline := flag.Bool("offline", false, "do not clone or fetch; read the clones as they are")
	dir := flag.String("dir", "", "knowledge directory (default LUMA_KNOWLEDGE_DIR or ./knowledge)")
	flag.Parse()
	if err := run(*dir, *offline); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir string, offline bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if dir == "" {
		dir = cfg.KnowledgeDir
	}
	base, _, err := knowledge.Load(dir)
	if err != nil {
		return err
	}
	return routes.Generate(base, dir, repos.Dir(), !offline, func(format string, args ...any) {
		fmt.Printf(format+"\n", args...)
	})
}
