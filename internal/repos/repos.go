// Package repos keeps the clones of the code repos the knowledge is written from,
// one folder per repo under LUMA_REPOS_DIR (default ~/.cache/luma-mcp/repos).
package repos

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Dir is the clones folder: LUMA_REPOS_DIR, else ~/.cache/luma-mcp/repos.
func Dir() string {
	if d := os.Getenv("LUMA_REPOS_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "luma-mcp", "repos")
}

// Clone is where a repo URL is cloned: <Dir>/<repo name>.
func Clone(reposDir, repoURL string) string {
	return filepath.Join(reposDir, strings.TrimSuffix(path.Base(repoURL), ".git"))
}

// Checkout makes the clone of repoURL show the tip of origin/<branch> and returns
// its folder and commit. With fetch false nothing is downloaded: the clone must exist
// and the branch is taken from what was fetched before.
func Checkout(reposDir, repoURL, branch string, fetch bool) (dir, head string, err error) {
	dir = Clone(reposDir, repoURL)
	if _, statErr := os.Stat(dir); errors.Is(statErr, os.ErrNotExist) {
		if !fetch {
			return "", "", fmt.Errorf("no clone at %s (run with fetching on)", dir)
		}
		if err := os.MkdirAll(reposDir, 0o755); err != nil {
			return "", "", err
		}
		if err := Git("", "clone", "-q", repoURL, dir); err != nil {
			return "", "", err
		}
	}
	if fetch {
		if err := Git(dir, "fetch", "-q", "origin"); err != nil {
			return "", "", err
		}
	}
	if err := Git(dir, "checkout", "-q", "-f", "-B", branch, "origin/"+branch); err != nil {
		return "", "", err
	}
	head, err = Output(dir, "rev-parse", "HEAD")
	return dir, head, err
}

// CommitsSince counts the commits from..HEAD; -1 when from is not in the clone.
func CommitsSince(dir, from string) int {
	out, err := Output(dir, "rev-list", "--count", from+"..HEAD")
	if err != nil {
		return -1
	}
	n, err := strconv.Atoi(out)
	if err != nil {
		return -1
	}
	return n
}

// Git runs git (in dir when not empty), with its errors on stderr.
func Git(dir string, args ...string) error {
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", args...)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Output runs git in dir and returns its trimmed output.
func Output(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}
