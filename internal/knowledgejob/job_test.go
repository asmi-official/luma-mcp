package knowledgejob

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"luma-mcp/internal/core"
	"luma-mcp/internal/repos"
)

// The test binary doubles as a fake `claude`: with FAKE_CLAUDE set it reads the
// instruction, writes a document and the source commit (mode "ok"), or fails ("fail").
func TestMain(m *testing.M) {
	if mode := os.Getenv("FAKE_CLAUDE"); mode != "" {
		os.Exit(fakeClaude(mode))
	}
	os.Exit(m.Run())
}

var setCommit = regexp.MustCompile(`Tulis dokumen ke (\S+) dan isi source_commits\.(\w+) di (\S+) dengan ([0-9a-f]+)\.`)

func fakeClaude(mode string) int {
	var instruction string
	for i, a := range os.Args {
		if a == "-p" && i+1 < len(os.Args) {
			instruction = os.Args[i+1]
		}
	}
	if mode == "fail" {
		// a half-done update: a file changed, then the run stops
		if m := setCommit.FindStringSubmatch(instruction); m != nil {
			_ = os.WriteFile(filepath.Join(m[1], "01-ringkasan.md"), []byte("# rusak\n"), 0o644)
		}
		fmt.Println(`{"is_error":true,"result":"API Error: boom"}`)
		return 1
	}
	m := setCommit.FindStringSubmatch(instruction)
	if m == nil {
		fmt.Println(`{"is_error":true,"result":"no instruction"}`)
		return 1
	}
	docs, env, meta, commit := m[1], m[2], m[3], m[4]
	_ = os.MkdirAll(docs, 0o755)
	_ = os.WriteFile(filepath.Join(docs, "01-ringkasan.md"), []byte("# Ringkasan dari "+commit+"\n"), 0o644)
	var raw map[string]any
	data, _ := os.ReadFile(meta)
	_ = json.Unmarshal(data, &raw)
	raw["source_commits"].(map[string]any)[env] = commit
	out, _ := json.Marshal(raw)
	_ = os.WriteFile(meta, out, 0o644)
	fmt.Println(`{"is_error":false,"result":"Ringkasan diperbarui.\n\nTemuan: tidak ada","total_cost_usd":0.01,"num_turns":3}`)
	return 0
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commit(t *testing.T, dir, file, text string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "-m", file)
	return git(t, dir, "rev-parse", "HEAD")
}

// setup: an upstream repo with two commits, and a knowledge base whose prod docs
// are of the first commit (uat and dev have none).
func setup(t *testing.T) (o Options, upstream, c1, c2 string) {
	t.Helper()
	tmp := t.TempDir()
	upstream = filepath.Join(tmp, "svc")
	if err := os.MkdirAll(upstream, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, upstream, "init", "-q", "-b", "main")
	c1 = commit(t, upstream, "main.go", "package main\n")
	c2 = commit(t, upstream, "main.go", "package main // v2\n")

	root := filepath.Join(tmp, "luma-mcp")
	kd := filepath.Join(root, "knowledge")
	meta := fmt.Sprintf(`{"title":"Svc","repo":%q,"environments":{"dev":{"branch":"main"},"uat":{"branch":"main"},"prod":{"branch":"main"}},
		"schemas":[],"upstreams":[],"source_commits":{"dev":null,"uat":null,"prod":%q}}`, filepath.ToSlash(upstream), c1)
	for path, text := range map[string]string{
		"services/svc/service.json":         meta,
		"services/svc/prod/01-ringkasan.md": "# Ringkasan dari " + c1 + "\n",
	} {
		p := filepath.Join(kd, filepath.FromSlash(path))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	o = Options{Root: root, KnowledgeDir: kd, ReposDir: filepath.Join(tmp, "repos"), Fetch: true, MaxWhole: -1,
		LogDir: filepath.Join(root, "logs"), Logf: func(string, ...any) {}}
	return o, upstream, c1, c2
}

func fakeRunner(t *testing.T, mode string, root string) *Runner {
	t.Helper()
	t.Setenv("FAKE_CLAUDE", mode)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return &Runner{Bin: exe, Timeout: time.Minute, Dir: root, onClaude: true}
}

func TestUpdateFromDiffThenCopies(t *testing.T) {
	o, _, _, c2 := setup(t)
	outcomes, err := Update(context.Background(), o, fakeRunner(t, "ok", o.Root))
	if err != nil {
		t.Fatal(err)
	}
	// prod first, then each env copies the one before it in the chain
	want := []string{"updated from the diff", "copied from prod: both run", "copied from uat: both run"}
	for i, w := range want {
		if !strings.Contains(outcomes[i].Result, w) || outcomes[i].Failed {
			t.Errorf("%s: %q, want %q", outcomes[i].Part, outcomes[i].Result, w)
		}
	}
	targets, _ := Targets(o.KnowledgeDir, nil)
	for _, env := range Chain {
		if w, _ := targets[0].Written(env); w != c2 {
			t.Errorf("%s source commit = %q, want %s", env, w, c2)
		}
		doc, _ := os.ReadFile(filepath.Join(targets[0].DocsDir(env), "01-ringkasan.md"))
		if !strings.Contains(string(doc), c2) {
			t.Errorf("%s doc not updated: %q", env, doc)
		}
	}
	if _, err := os.Stat(filepath.Join(o.LogDir, "svc.prod.md")); err != nil {
		t.Errorf("run report not written: %v", err)
	}

	// a second run has nothing to do
	again, _ := Update(context.Background(), o, fakeRunner(t, "fail", o.Root))
	for _, oc := range again {
		if !strings.HasPrefix(oc.Result, "up to date") {
			t.Errorf("second run %s: %q", oc.Part, oc.Result)
		}
	}
}

func TestFailedUpdateIsPutBack(t *testing.T) {
	o, _, c1, _ := setup(t)
	o.Envs = []core.Env{core.EnvProd}
	outcomes, err := Update(context.Background(), o, fakeRunner(t, "fail", o.Root))
	if err != nil {
		t.Fatal(err)
	}
	if !outcomes[0].Failed || !strings.Contains(outcomes[0].Result, "put back") {
		t.Fatalf("outcome = %+v", outcomes[0])
	}
	targets, _ := Targets(o.KnowledgeDir, nil)
	if w, _ := targets[0].Written(core.EnvProd); w != c1 {
		t.Errorf("source commit moved to %q", w)
	}
	doc, _ := os.ReadFile(filepath.Join(targets[0].DocsDir(core.EnvProd), "01-ringkasan.md"))
	if !strings.Contains(string(doc), c1) {
		t.Errorf("doc not put back: %q", doc)
	}
}

func TestDryRunAndStatus(t *testing.T) {
	o, _, _, _ := setup(t)
	o.DryRun = true
	outcomes, err := Update(context.Background(), o, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(outcomes[0].Result, "would update from") || !strings.Contains(outcomes[1].Result, "would") {
		t.Errorf("dry run = %+v", outcomes)
	}
	status, err := Status(o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status[0].Result, "behind: 1 commit") {
		t.Errorf("status = %+v", status[0])
	}
	if clone := repos.Clone(o.ReposDir, filepath.Join("x", "svc")); !strings.HasSuffix(clone, "svc") {
		t.Errorf("clone dir %s", clone)
	}
}
