package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// What containers.json may allow per container.
const (
	actionLogs     = "logs"
	actionRestart  = "restart"
	actionRollback = "rollback"
)

const (
	maxLogLines = 500
	maxLogBytes = 60_000
)

var (
	containerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)
	imageTag      = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
	sinceValue    = regexp.MustCompile(`^[0-9]{1,4}[smh]$`)
	envTagLine    = regexp.MustCompile(`(?m)^IMAGE_TAG=.*$`)
)

// userError is a refusal the caller can act on; other errors are reported without detail.
type userError struct{ message string }

func (e userError) Error() string { return e.message }

func refuse(format string, args ...any) error { return userError{fmt.Sprintf(format, args...)} }

// agent runs on the host as root. It never runs a command line it was given: requests only pick a container from
// containers.json, a tag that exists on this VPS, and a line count.
type agent struct {
	containersFile string
	lockFile       string
	healthTimeout  time.Duration
	poll           time.Duration
	docker         func(ctx context.Context, args ...string) (string, error)

	mu  sync.Mutex
	job *job
}

// job is a restart or rollback. They outlive one HTTP request, because a proxy may cut a call after 60 seconds.
type job struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	Container string    `json:"container"`
	StartedAt time.Time `json:"started_at"`
	Status    string    `json:"status"` // running, succeeded, failed
	Message   string    `json:"message"`
	done      chan struct{}
}

func runDocker(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	// compose reads IMAGE_TAG and the like from the .env of the app's folder, never from this service
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=/root"}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func runAgent(ctx context.Context) error {
	a := &agent{
		containersFile: envOr("VPS_MCP_CONTAINERS", "/etc/vps-mcp/containers.json"),
		lockFile:       envOr("VPS_MCP_DEPLOY_LOCK", "/tmp/luma-deploy.lock"),
		healthTimeout:  150 * time.Second,
		poll:           3 * time.Second,
		docker:         runDocker,
	}
	if _, err := a.allowed(); err != nil {
		return err
	}
	socket := envOr("VPS_MCP_SOCKET", "/var/lib/vps-mcp/run/agent.sock")
	if err := os.Remove(socket); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	// only root and the uid of the serve container may connect
	uid, err := strconv.Atoi(envOr("VPS_MCP_SERVE_UID", "65532"))
	if err != nil {
		return err
	}
	if err := errors.Join(os.Chmod(socket, 0o600), os.Chown(socket, uid, uid)); err != nil {
		return err
	}
	server := &http.Server{Handler: a.routes(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	slog.Info("agent ready", "socket", socket)
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (a *agent) routes() http.Handler {
	mux := http.NewServeMux()
	handle := func(pattern string, fn func(r *http.Request) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			result, err := fn(r)
			slog.Info("request", "path", r.URL.Path, "query", r.URL.RawQuery, "err", err)
			w.Header().Set("Content-Type", "application/json")
			if err != nil {
				message, status := "the agent failed, see journalctl -u vps-mcp-agent on the VPS", http.StatusInternalServerError
				if refused, ok := errors.AsType[userError](err); ok {
					message, status = refused.message, http.StatusBadRequest
				}
				w.WriteHeader(status)
				result = map[string]string{"error": message}
			}
			_ = json.NewEncoder(w).Encode(result)
		})
	}
	handle("GET /status", func(r *http.Request) (any, error) { return a.status(r.Context()) })
	handle("GET /containers", func(r *http.Request) (any, error) { return a.containers(r.Context()) })
	handle("GET /logs", func(r *http.Request) (any, error) {
		q := r.URL.Query()
		return a.logs(r.Context(), q.Get("container"), q.Get("lines"), q.Get("since"))
	})
	handle("GET /versions", func(r *http.Request) (any, error) {
		return a.versions(r.Context(), r.URL.Query().Get("container"))
	})
	handle("GET /job", func(*http.Request) (any, error) { return a.lastJob() })
	handle("POST /restart", func(r *http.Request) (any, error) {
		name := r.URL.Query().Get("container")
		return a.start(r.Context(), actionRestart, name, func(ctx context.Context) (string, error) {
			return a.restart(ctx, name)
		})
	})
	handle("POST /rollback", func(r *http.Request) (any, error) {
		name, tag := r.URL.Query().Get("container"), r.URL.Query().Get("tag")
		if !imageTag.MatchString(tag) {
			return nil, refuse("invalid version %q", tag)
		}
		return a.start(r.Context(), actionRollback, name, func(ctx context.Context) (string, error) {
			return a.rollback(ctx, name, tag)
		})
	})
	return mux
}

// allowed reads containers.json on every request, so an edit on the VPS applies at once.
func (a *agent) allowed() (map[string][]string, error) {
	raw, err := os.ReadFile(a.containersFile)
	if err != nil {
		return nil, err
	}
	var containers map[string][]string
	if err := json.Unmarshal(raw, &containers); err != nil {
		return nil, fmt.Errorf("%s: %w", a.containersFile, err)
	}
	return containers, nil
}

func (a *agent) check(name, action string) error {
	if !containerName.MatchString(name) {
		return refuse("invalid container name %q", name)
	}
	containers, err := a.allowed()
	if err != nil {
		return err
	}
	if !slices.Contains(containers[name], action) {
		return refuse("%s is not allowed for container %q; the owner decides this in %s on the VPS", action, name, a.containersFile)
	}
	return nil
}

type hostStatus struct {
	Uptime      string `json:"uptime"`
	Load        string `json:"load_1_5_15m"`
	MemTotalMB  int    `json:"memory_total_mb"`
	MemFreeMB   int    `json:"memory_available_mb"`
	SwapTotalMB int    `json:"swap_total_mb"`
	SwapFreeMB  int    `json:"swap_free_mb"`
	DiskTotalGB int    `json:"disk_total_gb"`
	DiskFreeGB  int    `json:"disk_free_gb"`
	Docker      string `json:"docker_disk_usage"`
}

func (a *agent) status(ctx context.Context) (*hostStatus, error) {
	s := &hostStatus{}
	if raw, err := os.ReadFile("/proc/uptime"); err == nil {
		seconds, _ := strconv.ParseFloat(first(strings.Fields(string(raw))), 64)
		s.Uptime = (time.Duration(seconds) * time.Second).String()
	}
	if raw, err := os.ReadFile("/proc/loadavg"); err == nil {
		fields := strings.Fields(string(raw))
		s.Load = strings.Join(fields[:min(3, len(fields))], " ")
	}
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		mb := parseMeminfo(string(raw))
		s.MemTotalMB, s.MemFreeMB = mb["MemTotal"], mb["MemAvailable"]
		s.SwapTotalMB, s.SwapFreeMB = mb["SwapTotal"], mb["SwapFree"]
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs("/", &fs); err == nil {
		const gb = 1 << 30
		s.DiskTotalGB = int(fs.Blocks * uint64(fs.Bsize) / gb)
		s.DiskFreeGB = int(fs.Bavail * uint64(fs.Bsize) / gb)
	}
	out, err := a.docker(ctx, "system", "df", "--format", "{{.Type}}: {{.Size}} (reclaimable {{.Reclaimable}})")
	if err != nil {
		return nil, fmt.Errorf("docker system df: %w: %s", err, out)
	}
	s.Docker = strings.TrimSpace(out)
	return s, nil
}

func parseMeminfo(text string) map[string]int {
	mb := map[string]int{}
	for line := range strings.Lines(text) {
		key, value, _ := strings.Cut(line, ":")
		kb, _ := strconv.Atoi(first(strings.Fields(value)))
		mb[key] = kb / 1024
	}
	return mb
}

type containerRow struct {
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Image   string   `json:"image"`
	Memory  string   `json:"memory,omitempty"`
	CPU     string   `json:"cpu,omitempty"`
	Allowed []string `json:"allowed_actions"`
}

func (a *agent) containers(ctx context.Context) ([]containerRow, error) {
	allowed, err := a.allowed()
	if err != nil {
		return nil, err
	}
	out, err := a.docker(ctx, "ps", "--all", "--format", "{{.Names}}\t{{.Status}}\t{{.Image}}")
	if err != nil {
		return nil, fmt.Errorf("docker ps: %w: %s", err, out)
	}
	usage := map[string][]string{}
	if stats, err := a.docker(ctx, "stats", "--no-stream", "--format", "{{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}"); err == nil {
		for line := range strings.Lines(stats) {
			if f := strings.Split(strings.TrimSpace(line), "\t"); len(f) == 3 {
				usage[f[0]] = f[1:]
			}
		}
	}
	rows := []containerRow{}
	for line := range strings.Lines(out) {
		f := strings.Split(strings.TrimSpace(line), "\t")
		if len(f) != 3 {
			continue
		}
		row := containerRow{Name: f[0], Status: f[1], Image: f[2], Allowed: allowed[f[0]]}
		if u := usage[row.Name]; u != nil {
			row.Memory, row.CPU = u[0], u[1]
		}
		if row.Allowed == nil {
			row.Allowed = []string{}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (a *agent) logs(ctx context.Context, name, lines, since string) (map[string]string, error) {
	if err := a.check(name, actionLogs); err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(lines)
	if err != nil || n < 1 || n > maxLogLines {
		return nil, refuse("lines must be 1 to %d", maxLogLines)
	}
	args := []string{"logs", "--timestamps", "--tail", strconv.Itoa(n)}
	if since != "" {
		if !sinceValue.MatchString(since) {
			return nil, refuse("since must look like 30m, 2h or 90s")
		}
		args = append(args, "--since", since)
	}
	out, err := a.docker(ctx, append(args, name)...)
	if err != nil {
		return nil, refuse("no logs for %q: is the container there?", name)
	}
	out = redact(out)
	if len(out) > maxLogBytes {
		out = "[older lines cut]\n" + strings.ToValidUTF8(out[len(out)-maxLogBytes:], "")
	}
	return map[string]string{"logs": out}, nil
}

// app is what a compose container says about itself.
type app struct {
	repository, tag       string
	project, dir, configs string
}

func (a *agent) inspectApp(ctx context.Context, name string) (*app, error) {
	const format = `{{.Config.Image}}` +
		"\t" + `{{index .Config.Labels "com.docker.compose.project"}}` +
		"\t" + `{{index .Config.Labels "com.docker.compose.project.working_dir"}}` +
		"\t" + `{{index .Config.Labels "com.docker.compose.project.config_files"}}`
	out, err := a.docker(ctx, "inspect", "--type", "container", "--format", format, name)
	if err != nil {
		return nil, refuse("container %q does not exist on this VPS", name)
	}
	f := strings.Split(strings.TrimSpace(out), "\t")
	if len(f) != 4 || f[1] == "" || f[2] == "" || f[3] == "" {
		return nil, refuse("container %q was not started by docker compose, so it has no versions to roll back", name)
	}
	colon := strings.LastIndex(f[0], ":")
	if colon < 0 || strings.Contains(f[0], "@") || strings.Contains(f[0][colon:], "/") {
		return nil, refuse("container %q does not run a tagged image", name)
	}
	return &app{repository: f[0][:colon], tag: f[0][colon+1:], project: f[1], dir: f[2], configs: f[3]}, nil
}

type versionList struct {
	Current   string   `json:"current"`
	Available []string `json:"available"`
}

func (a *agent) versions(ctx context.Context, name string) (*versionList, error) {
	if err := a.check(name, actionRollback); err != nil {
		return nil, err
	}
	target, err := a.inspectApp(ctx, name)
	if err != nil {
		return nil, err
	}
	out, err := a.docker(ctx, "image", "ls", target.repository, "--format", "{{.Tag}}\t{{.CreatedAt}}")
	if err != nil {
		return nil, fmt.Errorf("docker image ls: %w: %s", err, out)
	}
	list := &versionList{Current: target.tag, Available: []string{}}
	for line := range strings.Lines(out) {
		if tag, created, _ := strings.Cut(strings.TrimSpace(line), "\t"); tag != "<none>" && tag != "" {
			list.Available = append(list.Available, tag+" (built "+created+")")
		}
	}
	return list, nil
}

// start runs one restart or rollback at a time and waits a little, so quick ones answer right away.
func (a *agent) start(ctx context.Context, action, name string, run func(context.Context) (string, error)) (*job, error) {
	if err := a.check(name, action); err != nil {
		return nil, err
	}
	a.mu.Lock()
	if a.job != nil && a.job.Status == "running" {
		a.mu.Unlock()
		return nil, refuse("a %s of %q is still running, check action_status first", a.job.Action, a.job.Container)
	}
	j := &job{ID: strconv.FormatInt(time.Now().UnixMilli(), 36), Action: action, Container: name, StartedAt: time.Now().UTC(),
		Status: "running", Message: "still running, check action_status", done: make(chan struct{})}
	a.job = j
	a.mu.Unlock()

	go func() {
		// not the request's context: a dropped connection must not stop a rollback half way
		jobCtx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		message, err := run(jobCtx)
		status := "succeeded"
		if err != nil {
			status, message = "failed", err.Error()
		}
		slog.Info("action finished", "id", j.ID, "action", action, "container", name, "status", status, "message", message)
		a.mu.Lock()
		j.Status, j.Message = status, message
		a.mu.Unlock()
		close(j.done)
	}()

	select {
	case <-j.done:
	case <-time.After(40 * time.Second):
	case <-ctx.Done():
	}
	return a.lastJob()
}

func (a *agent) lastJob() (*job, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.job == nil {
		return nil, refuse("no restart or rollback has run since the agent started")
	}
	snapshot := *a.job
	return &snapshot, nil
}

// lockDeploys takes the lock deploy.sh uses, so a restart or rollback never runs in the middle of a deploy.
func (a *agent) lockDeploys() (func(), error) {
	f, err := os.OpenFile(a.lockFile, os.O_RDONLY, 0)
	if errors.Is(err, os.ErrNotExist) {
		if f, err = os.OpenFile(a.lockFile, os.O_RDONLY|os.O_CREATE|os.O_EXCL, 0o666); err == nil {
			err = f.Chmod(0o666) // the umask must not keep another deploy user out
		}
	}
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, refuse("a deploy is running on the VPS, try again when it is done")
	}
	return func() { _ = f.Close() }, nil
}

func (a *agent) restart(ctx context.Context, name string) (string, error) {
	unlock, err := a.lockDeploys()
	if err != nil {
		return "", err
	}
	defer unlock()
	if out, err := a.docker(ctx, "restart", name); err != nil {
		return "", fmt.Errorf("docker restart failed: %s", redact(strings.TrimSpace(out)))
	}
	if err := a.waitHealthy(ctx, name); err != nil {
		return "", fmt.Errorf("%s was restarted but %w", name, err)
	}
	return name + " was restarted and is healthy", nil
}

// rollback switches the whole compose project of the container to an image that is already on this VPS, by the
// IMAGE_TAG in the .env the deploy wrote. It returns to the current version when the chosen one is not healthy.
func (a *agent) rollback(ctx context.Context, name, tag string) (string, error) {
	unlock, err := a.lockDeploys()
	if err != nil {
		return "", err
	}
	defer unlock()
	target, err := a.inspectApp(ctx, name)
	if err != nil {
		return "", err
	}
	if tag == target.tag {
		return "", refuse("%s already runs %s", name, tag)
	}
	if _, err := a.docker(ctx, "image", "inspect", "--format", "{{.Id}}", target.repository+":"+tag); err != nil {
		return "", refuse("version %s of %s is not on this VPS, see list_versions", tag, name)
	}
	envFile := filepath.Join(target.dir, ".env")
	before, err := os.ReadFile(envFile)
	if err != nil {
		return "", refuse("%s has no .env with IMAGE_TAG next to its docker-compose.yml", name)
	}
	if !envTagLine.Match(before) {
		return "", refuse("the .env of %s has no IMAGE_TAG", name)
	}

	switchTo := func(env []byte) error {
		// WriteFile keeps the owner and mode of the existing file
		if err := os.WriteFile(envFile, env, 0o600); err != nil {
			return err
		}
		args := []string{"compose", "--project-name", target.project, "--project-directory", target.dir}
		for file := range strings.SplitSeq(target.configs, ",") {
			args = append(args, "--file", file)
		}
		if out, err := a.docker(ctx, append(args, "up", "--detach", "--no-build", "--pull", "never")...); err != nil {
			return fmt.Errorf("docker compose up failed: %s", redact(strings.TrimSpace(out)))
		}
		return a.waitHealthy(ctx, name)
	}

	failed := switchTo(envTagLine.ReplaceAllLiteral(before, []byte("IMAGE_TAG="+tag)))
	if failed == nil {
		return fmt.Sprintf("%s went from %s to %s and is healthy. The database was not changed. The next deploy replaces this version.", name, target.tag, tag), nil
	}
	current := envTagLine.ReplaceAllLiteral(before, []byte("IMAGE_TAG="+target.tag))
	if err := switchTo(current); err != nil {
		return "", fmt.Errorf("version %s failed (%w) AND going back to %s failed (%w): the VPS needs a look now", tag, failed, target.tag, err)
	}
	return "", fmt.Errorf("version %s failed (%w); %s runs again and is healthy", tag, failed, target.tag)
}

// waitHealthy waits for the healthcheck. A container without one has to stay up for a few polls.
func (a *agent) waitHealthy(ctx context.Context, name string) error {
	const steadyPolls = 4
	deadline := time.Now().Add(a.healthTimeout)
	steady, last := 0, "missing"
	for time.Now().Before(deadline) {
		out, err := a.docker(ctx, "inspect", "--type", "container", "--format",
			"{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}", name)
		if err == nil {
			last = strings.TrimSpace(out)
		}
		switch {
		case last == "running healthy":
			return nil
		case strings.HasSuffix(last, " unhealthy"): // also while a crashing container is "restarting"
			return errors.New("is not healthy")
		case last == "running none":
			if steady++; steady >= steadyPolls {
				return nil
			}
		default:
			steady = 0
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(a.poll):
		}
	}
	return fmt.Errorf("did not become healthy in %s (%s)", a.healthTimeout, last)
}
