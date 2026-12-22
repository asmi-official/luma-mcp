// Package routes reads the HTTP routes a backend declares in its code, so the
// API map in knowledge/proxy/<env>/<app>/<service>.json is made by a script, not typed by hand.
// Express (TypeScript) and Gin (Go) are supported.
package routes

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Route is one endpoint: its method, its full path with parameters as {name},
// the group it was mounted under, and the access checks applied to it.
type Route struct {
	Method string
	Path   string
	Group  string
	Checks []string
}

// Extract detects the framework of the repo at dir and reads its routes.
func Extract(dir string) ([]Route, string, error) {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		r, err := Gin(dir)
		return r, "gin", err
	}
	if _, err := os.Stat(filepath.Join(dir, "package.json")); err == nil {
		r, err := Express(dir)
		return r, "express", err
	}
	return nil, "", nil
}

var (
	colonParam    = regexp.MustCompile(`:(\w+)`)
	wildcardParam = regexp.MustCompile(`\*(\w+)`)
)

// normalize joins prefix and path, writes parameters as {name} and a wildcard as
// {*name}, and drops a trailing slash.
func normalize(prefix, path string) string {
	full := strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
	full = colonParam.ReplaceAllString(full, "{$1}")
	full = wildcardParam.ReplaceAllString(full, "{*$1}")
	if len(full) > 1 {
		full = strings.TrimRight(full, "/")
	}
	return full
}

// groupOf is the first path segment after /api (or the first segment).
func groupOf(path string) string {
	segs := strings.Split(strings.Trim(path, "/"), "/")
	if len(segs) > 1 && segs[0] == "api" {
		return segs[1]
	}
	return segs[0]
}

func sortRoutes(rs []Route) {
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Group != rs[j].Group {
			return rs[i].Group < rs[j].Group
		}
		return rs[i].Path < rs[j].Path
	})
}

func addCheck(checks []string, c string) []string {
	if c == "" {
		return checks
	}
	for _, x := range checks {
		if x == c {
			return checks
		}
	}
	return append(append([]string(nil), checks...), c)
}
