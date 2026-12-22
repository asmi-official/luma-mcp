package knowledgejob

import (
	"testing"

	"luma-mcp/internal/core"
)

func TestDecide(t *testing.T) {
	deployed := func(docs bool, written string) State { return State{Deployed: true, HasDocs: docs, Written: written} }
	cases := []struct {
		name   string
		env    core.Env
		head   string
		states map[core.Env]State
		full   bool
		left   int
		want   Step
	}{
		{"not deployed", core.EnvUAT, "h", map[core.Env]State{}, false, -1, Step{Kind: NotDeployed}},
		{"up to date", core.EnvProd, "h", map[core.Env]State{core.EnvProd: deployed(true, "h")}, false, -1, Step{Kind: UpToDate}},
		{"behind", core.EnvProd, "h2", map[core.Env]State{core.EnvProd: deployed(true, "h1")}, false, -1, Step{Kind: FromDiff, From: "h1"}},
		{"copy same commit", core.EnvUAT, "h", map[core.Env]State{core.EnvProd: deployed(true, "h"), core.EnvUAT: deployed(false, "")}, false, -1, Step{Kind: Copy, Seed: core.EnvProd}},
		{"copy then update", core.EnvDev, "h3", map[core.Env]State{core.EnvProd: deployed(true, "h1"), core.EnvUAT: deployed(true, "h2"), core.EnvDev: deployed(false, "")}, false, -1, Step{Kind: SeedUpdate, Seed: core.EnvUAT, From: "h2"}},
		{"seed from a later env", core.EnvProd, "h", map[core.Env]State{core.EnvProd: deployed(false, ""), core.EnvDev: deployed(true, "h")}, false, -1, Step{Kind: Copy, Seed: core.EnvDev}},
		{"half-written seed is skipped", core.EnvUAT, "h", map[core.Env]State{core.EnvProd: deployed(true, ""), core.EnvUAT: deployed(false, "")}, false, -1, Step{Kind: Full}},
		{"nothing anywhere", core.EnvProd, "h", map[core.Env]State{core.EnvProd: deployed(false, "")}, false, -1, Step{Kind: Full}},
		{"resume", core.EnvProd, "h", map[core.Env]State{core.EnvProd: deployed(true, "")}, false, -1, Step{Kind: Resume}},
		{"cap taken", core.EnvProd, "h", map[core.Env]State{core.EnvProd: deployed(false, "")}, false, 0, Step{Kind: Waiting}},
		{"full ignores docs", core.EnvProd, "h", map[core.Env]State{core.EnvProd: deployed(true, "h")}, true, 0, Step{Kind: Full}},
	}
	for _, c := range cases {
		left := c.left
		if got := Decide(c.env, c.head, c.states, c.full, &left); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestDecideCountsWholeWrites(t *testing.T) {
	left := 1
	empty := map[core.Env]State{core.EnvProd: {Deployed: true}}
	if s := Decide(core.EnvProd, "h", empty, false, &left); s.Kind != Full || left != 0 {
		t.Fatalf("first: %+v left %d", s, left)
	}
	if s := Decide(core.EnvProd, "h", empty, false, &left); s.Kind != Waiting {
		t.Errorf("second should wait: %+v", s)
	}
}
