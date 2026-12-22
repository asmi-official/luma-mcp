package knowledgejob

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"
)

// Target is a service (knowledge/services/<name>) or a web app (knowledge/ui/<app>,
// named "ui/<app>").
type Target struct {
	Name     string
	UI       bool
	Repo     string
	Rules    map[core.Env]*knowledge.EnvRule
	MetaFile string // service.json or ui.json
	root     string // knowledge dir
}

// DocsDir is the folder of its documents in env.
func (t Target) DocsDir(env core.Env) string {
	if t.UI {
		return filepath.Join(t.root, "ui", strings.TrimPrefix(t.Name, "ui/"), string(env))
	}
	return filepath.Join(t.root, "services", t.Name, string(env))
}

// Rel is a path relative to the luma-mcp root, slash-separated, for prompts.
func (t Target) Rel(path string) string {
	rel, err := filepath.Rel(filepath.Dir(t.root), path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

// Targets lists every service and web app under knowledgeDir, filtered by only
// (names as "<service>" or "ui/<app>"; empty = all).
func Targets(knowledgeDir string, only []string) ([]Target, error) {
	var out []Target
	add := func(t Target) {
		if len(only) == 0 || slices.Contains(only, t.Name) {
			out = append(out, t)
		}
	}
	services, _ := os.ReadDir(filepath.Join(knowledgeDir, "services"))
	for _, e := range services {
		if !e.IsDir() {
			continue
		}
		meta := filepath.Join(knowledgeDir, "services", e.Name(), "service.json")
		var m knowledge.ServiceMeta
		if err := readJSON(meta, &m); err != nil {
			return nil, err
		}
		add(Target{Name: e.Name(), Repo: m.Repo, Rules: m.Environments, MetaFile: meta, root: knowledgeDir})
	}
	apps, _ := os.ReadDir(filepath.Join(knowledgeDir, "ui"))
	for _, e := range apps {
		if !e.IsDir() {
			continue
		}
		meta := filepath.Join(knowledgeDir, "ui", e.Name(), "ui.json")
		var m knowledge.UIMeta
		if err := readJSON(meta, &m); err != nil {
			return nil, err
		}
		if len(m.Environments) == 0 {
			return nil, fmt.Errorf("%s has no environments (which branch each env runs)", filepath.ToSlash(meta))
		}
		add(Target{Name: "ui/" + e.Name(), UI: true, Repo: m.Repo, Rules: m.Environments, MetaFile: meta, root: knowledgeDir})
	}
	var names []string
	for _, t := range out {
		names = append(names, t.Name)
	}
	for _, n := range only {
		if !slices.Contains(names, n) {
			return nil, fmt.Errorf("no target %s (a folder in knowledge/services, or ui/<app>)", n)
		}
	}
	return out, nil
}

// Written is the source commit recorded for env in the meta file ("" = none).
func (t Target) Written(env core.Env) (string, error) {
	var m struct {
		SourceCommits map[core.Env]*string `json:"source_commits"`
	}
	if err := readJSON(t.MetaFile, &m); err != nil {
		return "", err
	}
	if c := m.SourceCommits[env]; c != nil {
		return *c, nil
	}
	return "", nil
}

// SetWritten records commit as the source of env's documents, keeping the rest of the file.
func (t Target) SetWritten(env core.Env, commit string) error {
	if t.UI {
		var m knowledge.UIMeta
		if err := readJSON(t.MetaFile, &m); err != nil {
			return err
		}
		if m.SourceCommits == nil {
			m.SourceCommits = map[core.Env]*string{}
		}
		m.SourceCommits[env] = &commit
		return writeJSON(t.MetaFile, m)
	}
	var m knowledge.ServiceMeta
	if err := readJSON(t.MetaFile, &m); err != nil {
		return err
	}
	if m.SourceCommits == nil {
		m.SourceCommits = map[core.Env]*string{}
	}
	m.SourceCommits[env] = &commit
	return writeJSON(t.MetaFile, m)
}

// HasDocs reports whether dir holds any document.
func HasDocs(dir string) bool { return countDocs(dir) > 0 }

func countDocs(dir string) int {
	n := 0
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			n++
		}
		return nil
	})
	return n
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", filepath.ToSlash(path), err)
	}
	return nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// copyDir copies src into dst (dst must not exist).
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, 0o644)
	})
}
