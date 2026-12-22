// Command luma-knowledge keeps knowledge/ up to what each environment runs, writing
// the documents with Claude Code headless (claude -p) from the code of each repo.
//
//	luma-knowledge status [target ...]                  which documents are behind their branch
//	luma-knowledge update [flags] [target ...]          update / copy / write what is behind
//
// A target is a service (folder in knowledge/services) or a web app (ui/<app>); none = all.
// Flags of update:
//
//	-env prod,uat,dev   only these environments (prod first: the others copy from it)
//	-full               write whole even when documents exist
//	-dry-run            only say what would run
//	-offline            use the clones as they are (no fetch)
//	-index              rebuild the PostgreSQL index afterwards (servers reload within 30 s)
//	-pr                 commit to a new branch and open a pull request (needs a clean tree, an origin and gh)
//
// Settings (env or .env): KNOWLEDGE_MODEL, KNOWLEDGE_TIMEOUT_MIN (60), KNOWLEDGE_MAX_FULL (whole writes per run),
// KNOWLEDGE_MAX_BUDGET_USD (caps a whole write), KNOWLEDGE_CLAUDE_BIN, KNOWLEDGE_ROUTER_BASE_URL/_TOKEN/_MODEL
// (an Anthropic-compatible router tried first, e.g. 9Router), LUMA_REPOS_DIR.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"luma-mcp/internal/config"
	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/knowledgejob"
	"luma-mcp/internal/repos"
	"luma-mcp/internal/routes"
	"luma-mcp/internal/store"
)

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "status" && os.Args[1] != "update") {
		fmt.Fprintln(os.Stderr, "usage: luma-knowledge status|update [flags] [target ...]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	envFlag := fs.String("env", "", "environments, comma separated (default prod,uat,dev)")
	full := fs.Bool("full", false, "write whole even when documents exist")
	dryRun := fs.Bool("dry-run", false, "only say what would run")
	offline := fs.Bool("offline", false, "do not fetch the repos")
	index := fs.Bool("index", false, "rebuild the PostgreSQL index afterwards")
	pr := fs.Bool("pr", false, "commit to a new branch and open a pull request")
	_ = fs.Parse(os.Args[2:])

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, cmd, *envFlag, *full, *dryRun, *offline, *index, *pr, fs.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd, envFlag string, full, dryRun, offline, index, pr bool, only []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	knowledgeDir, err := filepath.Abs(cfg.KnowledgeDir)
	if err != nil {
		return err
	}
	root := filepath.Dir(knowledgeDir)
	var envs []core.Env
	for _, e := range strings.Split(envFlag, ",") {
		if e = strings.TrimSpace(e); e == "" {
			continue
		}
		env, ok := core.ParseEnv(e)
		if !ok {
			return fmt.Errorf("-env: %q is not dev, uat or prod", e)
		}
		envs = append(envs, env)
	}
	maxWhole := -1
	if v := os.Getenv("KNOWLEDGE_MAX_FULL"); v != "" {
		if _, err := fmt.Sscan(v, &maxWhole); err != nil || maxWhole < 0 {
			return fmt.Errorf("KNOWLEDGE_MAX_FULL=%q: want a whole number, 0 or more", v)
		}
	}
	o := knowledgejob.Options{
		Root: root, KnowledgeDir: knowledgeDir, ReposDir: repos.Dir(), Only: only, Envs: envs,
		Full: full, DryRun: dryRun, Fetch: !offline, MaxWhole: maxWhole,
		LogDir: filepath.Join(root, "logs", "knowledge", knowledgejob.Today()),
		Logf:   func(f string, a ...any) { fmt.Printf(f+"\n", a...) },
	}

	if cmd == "status" {
		outcomes, err := knowledgejob.Status(o)
		if err != nil {
			return err
		}
		print(outcomes)
		return nil
	}

	base := ""
	if pr && !dryRun {
		if base, err = prepareRepo(root); err != nil {
			return err
		}
	}
	var runner *knowledgejob.Runner
	if !dryRun {
		runner = knowledgejob.RunnerFromEnv(root)
		if _, err := exec.LookPath(runner.Bin); err != nil {
			return fmt.Errorf("%s not found: install Claude Code and log in (or set KNOWLEDGE_CLAUDE_BIN)", runner.Bin)
		}
	}
	started := time.Now()
	outcomes, err := knowledgejob.Update(ctx, o, runner)
	if err != nil {
		return err
	}
	if dryRun {
		print(outcomes)
		return nil
	}

	// facts read by a script, then the whole base checked
	b, _, err := knowledge.Load(knowledgeDir)
	if err == nil {
		err = routes.Generate(b, knowledgeDir, o.ReposDir, false, func(string, ...any) {})
	}
	outcomes = append(outcomes, knowledgejob.Outcome{Part: "proxy/routes", Result: resultOf(err, "regenerated")})
	b, warnings, err := knowledge.Load(knowledgeDir)
	check := resultOf(err, "knowledge base reads clean")
	if err == nil && len(warnings) > 0 {
		check = "reads, with warnings: " + strings.Join(warnings, "; ")
	}
	outcomes = append(outcomes, knowledgejob.Outcome{Part: "check", Result: check, Failed: err != nil})

	if index && err == nil {
		outcomes = append(outcomes, knowledgejob.Outcome{Part: "index", Result: resultOf(rebuildIndex(ctx, cfg, b), "rebuilt")})
	}
	summary := writeSummary(o.LogDir, started, outcomes)
	print(outcomes)
	fmt.Println("summary:", summary)
	if pr {
		return openPR(root, base, summary)
	}
	return nil
}

func resultOf(err error, ok string) string {
	if err != nil {
		return "failed: " + err.Error()
	}
	return ok
}

func print(outcomes []knowledgejob.Outcome) {
	for _, o := range outcomes {
		mark := "  "
		if o.Failed {
			mark = "! "
		}
		fmt.Printf("%s%-40s %s\n", mark, o.Part, o.Result)
	}
}

func writeSummary(logDir string, started time.Time, outcomes []knowledgejob.Outcome) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Knowledge update %s\n\nStarted %s, took %s.\n\n| Part | Result |\n|---|---|\n",
		knowledgejob.Today(), started.Format(time.RFC3339), time.Since(started).Round(time.Second))
	for _, o := range outcomes {
		fmt.Fprintf(&b, "| %s | %s |\n", o.Part, strings.ReplaceAll(o.Result, "|", "/"))
	}
	b.WriteString("\nSecurity findings, if any, are in the per-run reports (section \"Temuan\"); they are not written to knowledge/.\n")
	path := filepath.Join(logDir, "summary.md")
	_ = os.MkdirAll(logDir, 0o755)
	_ = os.WriteFile(path, []byte(b.String()), 0o644)
	return path
}

func rebuildIndex(ctx context.Context, cfg config.Config, b *knowledge.Base) error {
	if err := cfg.RequireDatabase(); err != nil {
		return err
	}
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}
	_, err = st.ReplaceAll(ctx, b)
	return err
}

// prepareRepo checks what -pr needs before anything is written, and returns the current branch.
func prepareRepo(root string) (string, error) {
	if _, err := repos.Output(root, "remote", "get-url", "origin"); err != nil {
		return "", errors.New("-pr needs a git remote named origin")
	}
	if _, err := exec.LookPath("gh"); err != nil {
		return "", errors.New("-pr needs the GitHub CLI (gh), logged in")
	}
	status, err := repos.Output(root, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if status != "" {
		return "", errors.New("-pr needs a clean working tree: commit or stash first")
	}
	return repos.Output(root, "branch", "--show-current")
}

// openPR commits what the run changed in knowledge/ to a new branch and opens a pull request.
func openPR(root, base, summary string) error {
	changed, err := repos.Output(root, "status", "--porcelain", "--", "knowledge")
	if err != nil {
		return err
	}
	if changed == "" {
		fmt.Println("nothing changed in knowledge/: no pull request")
		return nil
	}
	branch := "knowledge/update-" + time.Now().Format("2006-01-02-1504")
	title := "knowledge: update " + knowledgejob.Today()
	steps := [][]string{
		{"checkout", "-q", "-b", branch},
		{"add", "--", "knowledge"},
		{"commit", "-q", "-m", title},
		{"push", "-q", "-u", "origin", branch},
	}
	for _, s := range steps {
		if err := repos.Git(root, s...); err != nil {
			return fmt.Errorf("git %s: %w", s[0], err)
		}
	}
	gh := exec.Command("gh", "pr", "create", "--base", base, "--head", branch, "--title", title, "--body-file", summary)
	gh.Dir, gh.Stdout, gh.Stderr = root, os.Stdout, os.Stderr
	if err := gh.Run(); err != nil {
		return fmt.Errorf("gh pr create: %w", err)
	}
	return repos.Git(root, "checkout", "-q", base)
}
