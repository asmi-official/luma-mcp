// Package knowledgejob keeps knowledge/ up to what each environment runs: per
// service and web app and per environment (prod, then uat, then dev), nothing when
// the documents are of the commit the env runs, an update from the diff when they
// are of an older one, a copy of the env before it (updated from the diff when the
// commits differ) when the env has none, and a whole write when no env has any.
// The writing is done by Claude Code headless (claude -p), following prompts/.
// A port of samb-dev-mcp's scripts/knowledge/update.ts.
package knowledgejob

import "luma-mcp/internal/core"

// Chain is the order envs are done in: each one starts from the one before it.
var Chain = []core.Env{core.EnvProd, core.EnvUAT, core.EnvDev}

// Kind of step for one target in one environment.
type Kind string

const (
	NotDeployed Kind = "not-deployed" // the env does not run the repo
	UpToDate    Kind = "up-to-date"   // documents of the commit the env runs
	FromDiff    Kind = "update"       // documents of an older commit: update from the diff
	Resume      Kind = "resume"       // documents without a source commit: a whole write cut short, carried on
	Copy        Kind = "copy"         // no documents; the seed env runs the same commit: copy, no AI
	SeedUpdate  Kind = "seed-update"  // no documents; copy the seed env's, then update from the diff
	Full        Kind = "full"         // no env has documents: write whole
	Waiting     Kind = "waiting"      // a whole write is needed but this run's cap is taken
)

// State is what a target has in one environment.
type State struct {
	Deployed bool
	HasDocs  bool
	Written  string // source commit of its documents; "" = none
}

// Step is the decision for one target in one environment.
type Step struct {
	Kind Kind
	From string   // FromDiff, SeedUpdate: the commit the documents describe
	Seed core.Env // Copy, SeedUpdate: the env copied from
}

// Decide what to do for env, given the commit it runs (head) and the states of
// every env (envs done earlier in the run already reflect their result). full
// forces a whole write. wholeLeft is how many whole writes the run may still
// start (Full and Resume use one); <0 means no cap.
func Decide(env core.Env, head string, states map[core.Env]State, full bool, wholeLeft *int) Step {
	st := states[env]
	if !st.Deployed {
		return Step{Kind: NotDeployed}
	}
	takeWhole := func(k Kind) Step {
		if !full && *wholeLeft == 0 {
			return Step{Kind: Waiting}
		}
		if *wholeLeft > 0 {
			*wholeLeft--
		}
		return Step{Kind: k}
	}
	if full {
		return takeWhole(Full)
	}
	if st.HasDocs && st.Written != "" {
		if st.Written == head {
			return Step{Kind: UpToDate}
		}
		return Step{Kind: FromDiff, From: st.Written}
	}
	if st.HasDocs {
		return takeWhole(Resume)
	}
	// nearest env with finished documents: the ones before it in the chain (closest
	// first), then the ones after
	at := 0
	for i, e := range Chain {
		if e == env {
			at = i
		}
	}
	var nearest []core.Env
	for i := at - 1; i >= 0; i-- {
		nearest = append(nearest, Chain[i])
	}
	nearest = append(nearest, Chain[at+1:]...)
	for _, e := range nearest {
		s := states[e]
		if s.HasDocs && s.Written != "" {
			if s.Written == head {
				return Step{Kind: Copy, Seed: e}
			}
			return Step{Kind: SeedUpdate, Seed: e, From: s.Written}
		}
	}
	return takeWhole(Full)
}
