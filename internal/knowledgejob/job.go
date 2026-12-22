package knowledgejob

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"luma-mcp/internal/core"
	"luma-mcp/internal/repos"
)

// Options of one run.
type Options struct {
	Root         string     // the luma-mcp repo root (cwd of the Claude runs)
	KnowledgeDir string     // Root/knowledge
	ReposDir     string     // where the code repos are cloned
	Only         []string   // targets to do; empty = all
	Envs         []core.Env // envs to do, in Chain order; empty = all
	Full         bool       // write whole even when documents exist
	DryRun       bool       // only say what would run
	Fetch        bool       // fetch the repos (false: use the clones as they are)
	MaxWhole     int        // whole writes this run may start; <0 = no cap
	LogDir       string     // logs/knowledge/<date>
	Logf         func(format string, args ...any)
}

// Outcome of one target in one env.
type Outcome struct {
	Part   string // "<target> <env>"
	Result string
	Failed bool
}

func (o Options) envs() []core.Env {
	if len(o.Envs) == 0 {
		return Chain
	}
	return slices.DeleteFunc(slices.Clone(Chain), func(e core.Env) bool { return !slices.Contains(o.Envs, e) })
}

// states reads what a target has in every env.
func states(t Target) (map[core.Env]State, error) {
	out := map[core.Env]State{}
	for _, e := range Chain {
		written, err := t.Written(e)
		if err != nil {
			return nil, err
		}
		out[e] = State{Deployed: t.Rules[e] != nil, HasDocs: HasDocs(t.DocsDir(e)), Written: written}
	}
	return out, nil
}

// checkout puts the target's clone at the branch env runs and returns folder and commit.
func checkout(o Options, t Target, env core.Env, fetched map[string]bool) (string, string, error) {
	rule := t.Rules[env]
	if rule.Branch == "" {
		return "", "", fmt.Errorf("%s: only branch rules are supported", rule.Label())
	}
	fetch := o.Fetch && !fetched[t.Repo]
	dir, head, err := repos.Checkout(o.ReposDir, t.Repo, rule.Branch, fetch)
	if err == nil && fetch {
		fetched[t.Repo] = true
	}
	return dir, head, err
}

// Status reports, per target and env, whether the documents are of the commit the env runs.
func Status(o Options) ([]Outcome, error) {
	targets, err := Targets(o.KnowledgeDir, o.Only)
	if err != nil {
		return nil, err
	}
	fetched := map[string]bool{}
	var out []Outcome
	for _, t := range targets {
		st, err := states(t)
		if err != nil {
			return nil, err
		}
		for _, env := range o.envs() {
			part := t.Name + " " + string(env)
			if !st[env].Deployed {
				out = append(out, Outcome{Part: part, Result: "not deployed"})
				continue
			}
			dir, head, err := checkout(o, t, env, fetched)
			if err != nil {
				out = append(out, Outcome{Part: part, Result: "failed: " + err.Error(), Failed: true})
				continue
			}
			unlimited := -1
			step := Decide(env, head, st, false, &unlimited)
			result := string(step.Kind)
			switch step.Kind {
			case UpToDate:
				result = "up to date (" + t.Rules[env].Label() + ", " + short(head) + ")"
			case FromDiff:
				result = fmt.Sprintf("behind: %d commit(s) since %s, now %s", repos.CommitsSince(dir, step.From), short(step.From), short(head))
			case Copy:
				result = "no documents; would copy " + string(step.Seed) + " (same commit)"
			case SeedUpdate:
				result = "no documents; would copy " + string(step.Seed) + " and update from the diff"
			case Full, Resume:
				result = "no finished documents; would write whole"
			}
			out = append(out, Outcome{Part: part, Result: result})
		}
	}
	return out, nil
}

// Update brings the documents up to what each env runs.
func Update(ctx context.Context, o Options, runner *Runner) ([]Outcome, error) {
	targets, err := Targets(o.KnowledgeDir, o.Only)
	if err != nil {
		return nil, err
	}
	if !o.DryRun {
		if err := os.MkdirAll(o.LogDir, 0o755); err != nil {
			return nil, err
		}
	}
	fetched := map[string]bool{}
	wholeLeft := o.MaxWhole
	var out []Outcome
	for _, t := range targets {
		for _, env := range o.envs() {
			if runner != nil && runner.LimitHit {
				out = append(out, Outcome{Part: t.Name + " " + string(env), Result: "skipped: Claude usage limit hit earlier in this run"})
				continue
			}
			out = append(out, o.step(ctx, t, env, fetched, &wholeLeft, runner))
		}
	}
	return out, nil
}

func (o Options) step(ctx context.Context, t Target, env core.Env, fetched map[string]bool, wholeLeft *int, runner *Runner) Outcome {
	part := t.Name + " " + string(env)
	fail := func(err error) Outcome { return Outcome{Part: part, Result: "failed: " + err.Error(), Failed: true} }
	st, err := states(t)
	if err != nil {
		return fail(err)
	}
	if !st[env].Deployed {
		return Outcome{Part: part, Result: "not deployed to this environment"}
	}
	dir, head, err := checkout(o, t, env, fetched)
	if err != nil {
		return fail(err)
	}
	step := Decide(env, head, st, o.Full, wholeLeft)
	label := t.Rules[env].Label() + ", " + short(head)
	switch step.Kind {
	case UpToDate:
		return Outcome{Part: part, Result: "up to date (" + label + ")"}
	case Waiting:
		return Outcome{Part: part, Result: "waiting: this run's whole writes (KNOWLEDGE_MAX_FULL) are taken; a later run writes it"}
	}
	if o.DryRun {
		return Outcome{Part: part, Result: "would " + describe(step) + " at " + label}
	}

	docs := t.DocsDir(env)
	snap, err := snapshot(t, docs)
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(snap.dir)

	if step.Kind == Copy || step.Kind == SeedUpdate {
		if err := os.RemoveAll(docs); err != nil {
			return fail(err)
		}
		if err := copyDir(t.DocsDir(step.Seed), docs); err != nil {
			return fail(err)
		}
		if step.Kind == Copy {
			if err := t.SetWritten(env, head); err != nil {
				return fail(err)
			}
			return Outcome{Part: part, Result: "copied from " + string(step.Seed) + ": both run " + short(head)}
		}
	}

	o.Logf("%s: %s at %s ...", part, describe(step), label)
	whole := step.Kind == Full || step.Kind == Resume
	res := runner.Run(ctx, instruction(o, t, env, dir, head, step), dir, whole)
	logPath := filepath.Join(o.LogDir, strings.ReplaceAll(t.Name, "/", "-")+"."+string(env)+".md")
	_ = os.WriteFile(logPath, []byte(res.Report+"\n"), 0o644)
	cost := ""
	if res.CostUSD > 0 {
		cost = fmt.Sprintf(", $%.2f, %d turns", res.CostUSD, res.Turns)
	}
	written, _ := t.Written(env)
	if res.OK && written == head {
		return Outcome{Part: part, Result: fmt.Sprintf("%s at %s in %d min%s, via %s — report: %s", done(step), label, res.Minutes, cost, res.Via, logPath)}
	}
	// a whole write keeps what it wrote (the next run carries it on); anything else is put back
	kept := ""
	if whole && HasDocs(docs) {
		kept = "; what it wrote is kept and carried on next run"
	} else if err := snap.restore(t, docs); err != nil {
		kept = "; restoring failed: " + err.Error()
	} else {
		kept = "; documents put back as they were"
	}
	last := strings.TrimSpace(res.Report)
	if i := strings.LastIndex(last, "\n"); i >= 0 {
		last = last[i+1:]
	}
	if len(last) > 200 {
		last = last[:200]
	}
	return Outcome{Part: part, Failed: true, Result: fmt.Sprintf("failed after %d min via %s (source commit not moved): %s%s — report: %s", res.Minutes, res.Via, last, kept, logPath)}
}

func describe(s Step) string {
	switch s.Kind {
	case FromDiff:
		return "update from " + short(s.From)
	case Resume:
		return "carry on a whole write"
	case Copy:
		return "copy from " + string(s.Seed)
	case SeedUpdate:
		return "copy from " + string(s.Seed) + " and update from " + short(s.From)
	case Full:
		return "write whole"
	}
	return string(s.Kind)
}

func done(s Step) string {
	switch s.Kind {
	case FromDiff:
		return "updated from the diff"
	case Resume:
		return "written whole, carried on"
	case SeedUpdate:
		return "copied from " + string(s.Seed) + " and updated"
	}
	return "written whole"
}

const unattended = "Ini dijalankan otomatis tanpa orang: jangan bertanya, jangan menjalankan go, luma-index, atau " +
	"script lain, dan jangan mengubah file di luar folder tujuan dan file meta yang disebut. Jangan menjalankan subagent " +
	"di background, dan jangan mengakhiri giliran sebelum semua file ditulis dan source_commits diisi."

func instruction(o Options, t Target, env core.Env, checkoutDir, head string, step Step) string {
	where := fmt.Sprintf("sudah di-checkout di %s (%s, commit %s): baca dari sana. Clone repo lain (mis. frontend) ada di %s.",
		filepath.ToSlash(checkoutDir), t.Rules[env].Label(), head, filepath.ToSlash(o.ReposDir))
	var mode string
	switch step.Kind {
	case Full:
		mode = "Mode: tulis penuh."
	case Resume:
		mode = "Mode: lanjutkan tulis penuh: penulisan sebelumnya terhenti dan hasilnya ada di folder tujuan; periksa yang " +
			"sudah ada terhadap kode sekarang, lalu lengkapi yang belum."
	case FromDiff:
		mode = fmt.Sprintf("Mode: update dari commit %s (%d commit sejak dokumen ditulis), lihat bagian \"Mode update\".",
			step.From, repos.CommitsSince(checkoutDir, step.From))
	case SeedUpdate:
		mode = fmt.Sprintf("Mode: update dari commit %s: dokumen di folder tujuan baru disalin dari environment %s "+
			"(ditulis dari commit tersebut); sesuaikan dengan git diff %s %s, lihat bagian \"Mode update\".",
			step.From, step.Seed, step.From, head)
	}
	docs := t.Rel(t.DocsDir(env)) + "/"
	meta := t.Rel(t.MetaFile)
	if t.UI {
		return fmt.Sprintf("Ikuti prompts/knowledge-ui.md untuk aplikasi web %s, environment %s. Repo frontend-nya %s "+
			"Tulis ke %s dan isi source_commits.%s di %s dengan %s. %s %s",
			strings.TrimPrefix(t.Name, "ui/"), env, where, docs, env, meta, head, mode, unattended)
	}
	return fmt.Sprintf("Ikuti prompts/knowledge-service.md untuk service %s, environment %s. Repo-nya %s "+
		"Tulis dokumen ke %s dan isi source_commits.%s di %s dengan %s. %s %s",
		t.Name, env, where, docs, env, meta, head, mode, unattended)
}

// snapshotDir holds a target's documents of one env and its meta file, to put them back after a failed run.
type snapshotDir struct {
	dir     string
	hadDocs bool
}

func snapshot(t Target, docs string) (snapshotDir, error) {
	tmp, err := os.MkdirTemp("", "luma-knowledge-")
	if err != nil {
		return snapshotDir{}, err
	}
	s := snapshotDir{dir: tmp}
	if _, err := os.Stat(docs); err == nil {
		s.hadDocs = true
		if err := copyDir(docs, filepath.Join(tmp, "docs")); err != nil {
			return s, err
		}
	}
	data, err := os.ReadFile(t.MetaFile)
	if err != nil {
		return s, err
	}
	return s, os.WriteFile(filepath.Join(tmp, "meta.json"), data, 0o644)
}

func (s snapshotDir) restore(t Target, docs string) error {
	if err := os.RemoveAll(docs); err != nil {
		return err
	}
	if s.hadDocs {
		if err := copyDir(filepath.Join(s.dir, "docs"), docs); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(filepath.Join(s.dir, "meta.json"))
	if err != nil {
		return err
	}
	return os.WriteFile(t.MetaFile, data, 0o644)
}

func short(commit string) string { return commit[:min(8, len(commit))] }

// Today is the folder name of a run's logs.
func Today() string { return time.Now().Format("2006-01-02") }
