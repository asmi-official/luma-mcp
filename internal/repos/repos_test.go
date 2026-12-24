package repos

import (
	"os"
	"path/filepath"
	"testing"
)

// origin is a repo with v1.9.0 and v1.10.0 behind the tip of main.
func origin(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "app.git")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		if err := Git(dir, append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	git("init", "-q", "-b", "main")
	for _, tag := range []string{"v1.10.0", "v1.9.0", ""} {
		git("commit", "-q", "--allow-empty", "-m", "commit "+tag)
		if tag != "" {
			git("tag", tag)
		}
	}
	return dir
}

func TestCheckout(t *testing.T) {
	src, reposDir := origin(t), t.TempDir()
	for _, c := range []struct{ branch, tag, want string }{
		{"main", "", "main"},
		{"", "v*", "v1.10.0"}, // by version, not by name or date
		{"main", "", "main"},  // back from a detached tag
	} {
		want, err := Output(src, "rev-parse", c.want)
		if err != nil {
			t.Fatal(err)
		}
		_, head, err := Checkout(reposDir, src, c.branch, c.tag, true)
		if err != nil || head != want {
			t.Errorf("branch %q tag %q: got %s %v, want %s", c.branch, c.tag, head, err, want)
		}
	}
	for _, tag := range []string{"", "x*"} {
		if _, _, err := Checkout(reposDir, src, "", tag, true); err == nil {
			t.Errorf("tag %q: expected an error", tag)
		}
	}
}
