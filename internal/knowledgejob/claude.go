package knowledgejob

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"luma-mcp/internal/config"
)

// Router is an Anthropic-compatible endpoint (e.g. 9Router) the runs go through
// first: KNOWLEDGE_ROUTER_BASE_URL, KNOWLEDGE_ROUTER_TOKEN, KNOWLEDGE_ROUTER_MODEL.
type Router struct{ URL, Token, Model string }

// Runner runs Claude Code headless for one write. Through the router first when
// set; once the router hits its limit or fails, every later run goes through
// Claude (the claude login of this machine, or ANTHROPIC_API_KEY).
type Runner struct {
	Bin       string        // KNOWLEDGE_CLAUDE_BIN, default "claude"
	Model     string        // KNOWLEDGE_MODEL
	BudgetUSD string        // KNOWLEDGE_MAX_BUDGET_USD: caps whole writes only
	Timeout   time.Duration // KNOWLEDGE_TIMEOUT_MIN, default 60
	Router    *Router
	Dir       string // cwd: the luma-mcp root

	onClaude bool
	// LimitHit is set when Claude itself hit its usage limit: later runs would fail the same way.
	LimitHit bool
}

// RunnerFromEnv reads the KNOWLEDGE_* settings.
func RunnerFromEnv(dir string) *Runner {
	r := &Runner{Bin: config.String("KNOWLEDGE_CLAUDE_BIN", "claude"), Model: os.Getenv("KNOWLEDGE_MODEL"),
		BudgetUSD: os.Getenv("KNOWLEDGE_MAX_BUDGET_USD"), Timeout: 60 * time.Minute, Dir: dir}
	if m := os.Getenv("KNOWLEDGE_TIMEOUT_MIN"); m != "" {
		var n int
		if _, err := fmt.Sscan(m, &n); err == nil && n > 0 {
			r.Timeout = time.Duration(n) * time.Minute
		}
	}
	url, token, model := os.Getenv("KNOWLEDGE_ROUTER_BASE_URL"), os.Getenv("KNOWLEDGE_ROUTER_TOKEN"), os.Getenv("KNOWLEDGE_ROUTER_MODEL")
	if url != "" && token != "" && model != "" {
		r.Router = &Router{URL: url, Token: token, Model: model}
	}
	r.onClaude = r.Router == nil
	return r
}

// Result of one run.
type Result struct {
	OK      bool
	Report  string // the run's final message (or raw output)
	Via     string
	CostUSD float64
	Turns   int
	Minutes int
}

var (
	limitText  = regexp.MustCompile(`(?i)hit your .*limit|session limit|usage limit|rate limit|credit balance is too low`)
	routerDown = regexp.MustCompile(`(?i)API Error|Model is unavailable|no longer supported|start a new session`)
)

// tools Claude may use without asking: read anything, write in this repo
// (acceptEdits), and run git in the checkouts. No MCP server at all.
const tools = "Read,Grep,Glob,Edit,Write,Bash(git:*)"

// Run executes the instruction with addDir (the code checkout) readable. whole marks
// a whole write (the only kind the budget caps).
func (r *Runner) Run(ctx context.Context, instruction, addDir string, whole bool) Result {
	res := r.once(ctx, instruction, addDir, whole)
	if !res.OK && !r.onClaude && (limitText.MatchString(res.Report) || routerDown.MatchString(res.Report)) {
		r.onClaude = true
		again := r.once(ctx, instruction, addDir, whole)
		again.Via = res.Via + " failed, then " + again.Via
		return again
	}
	if !res.OK && r.onClaude && limitText.MatchString(res.Report) {
		r.LimitHit = true
	}
	return res
}

func (r *Runner) once(ctx context.Context, instruction, addDir string, whole bool) Result {
	router := r.Router
	if r.onClaude {
		router = nil
	}
	args := []string{"-p", instruction, "--permission-mode", "acceptEdits", "--add-dir", addDir,
		"--strict-mcp-config", "--allowedTools", tools, "--output-format", "json"}
	model := r.Model
	if router != nil {
		model = router.Model
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	if whole && router == nil && r.BudgetUSD != "" {
		args = append(args, "--max-budget-usd", r.BudgetUSD)
	}
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.Bin, args...)
	cmd.Dir = r.Dir
	cmd.Stdin = nil
	if router != nil {
		cmd.Env = routerEnv(*router)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	start := time.Now()
	err := cmd.Run()

	via := "Claude"
	if router != nil {
		via = "router " + router.Model
	}
	res := Result{Via: via, Minutes: int(time.Since(start).Minutes())}
	var out struct {
		IsError bool    `json:"is_error"`
		Result  string  `json:"result"`
		Cost    float64 `json:"total_cost_usd"`
		Turns   int     `json:"num_turns"`
	}
	parsed := json.Unmarshal(stdout.Bytes(), &out) == nil
	res.Report = out.Result
	if !parsed {
		res.Report = stdout.String()
	}
	if s := strings.TrimSpace(stderr.String()); s != "" {
		res.Report += "\n\n---\nstderr:\n" + s
	}
	if ctx.Err() == context.DeadlineExceeded {
		res.Report += fmt.Sprintf("\n\nstopped after %s", r.Timeout)
	}
	res.CostUSD, res.Turns = out.Cost, out.Turns
	res.OK = err == nil && parsed && !out.IsError
	return res
}

// routerEnv points Claude Code at the router: its token as a bearer token, its model
// for every model Claude Code asks for, nothing sent anywhere else.
func routerEnv(r Router) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ANTHROPIC_API_KEY=") {
			env = append(env, kv)
		}
	}
	return append(env,
		"ANTHROPIC_BASE_URL="+r.URL,
		"ANTHROPIC_AUTH_TOKEN="+r.Token,
		"ANTHROPIC_DEFAULT_OPUS_MODEL="+r.Model,
		"ANTHROPIC_DEFAULT_SONNET_MODEL="+r.Model,
		"ANTHROPIC_DEFAULT_HAIKU_MODEL="+r.Model,
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
	)
}
