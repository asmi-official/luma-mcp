package routes

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Express reads an Express app: src/index.ts mounts routers with app.use(prefix,
// router); each router file declares router.<method>(path, ...middleware, handler)
// and may mount more routers. router.use(mw) applies to the routes after it.
func Express(dir string) ([]Route, error) {
	entry := filepath.Join(dir, "src", "index.ts")
	var out []Route
	if err := expressFile(entry, "", nil, &out, map[string]bool{}); err != nil {
		return nil, err
	}
	sortRoutes(out)
	return out, nil
}

var (
	importLine  = regexp.MustCompile(`import\s+(\w+)(?:\s*,\s*\{[^}]*\})?\s+from\s+['"]([^'"]+)['"]`)
	routerDecl  = regexp.MustCompile(`(?:const|let)\s+(\w+)\s*=\s*(?:express\.)?Router\([^)]*\)`)
	appDecl     = regexp.MustCompile(`(?:const|let)\s+(\w+)\s*=\s*express\(\)`)
	stringToken = regexp.MustCompile("^\\s*['\"`]([^'\"`]*)['\"`]\\s*$")
)

// expressChecks names what a middleware checks; middleware not listed (upload
// parsers and the like) is not an access check.
var expressChecks = map[string]string{"authenticate": "login"}

func expressFile(path, prefix string, inherited []string, out *[]Route, seen map[string]bool) error {
	if seen[path+"|"+prefix] {
		return nil
	}
	seen[path+"|"+prefix] = true
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	src := stripComments(string(data))

	imports := map[string]string{}
	for _, m := range importLine.FindAllStringSubmatch(src, -1) {
		if strings.HasPrefix(m[2], ".") {
			imports[m[1]] = resolveTS(filepath.Dir(path), m[2])
		}
	}
	receivers := map[string]bool{}
	for _, m := range routerDecl.FindAllStringSubmatch(src, -1) {
		receivers[m[1]] = true
	}
	for _, m := range appDecl.FindAllStringSubmatch(src, -1) {
		receivers[m[1]] = true
	}

	checks := inherited
	for _, call := range calls(src, receivers) {
		args := splitArgs(call.args)
		switch call.method {
		case "use":
			if len(args) == 0 {
				continue
			}
			if m := stringToken.FindStringSubmatch(args[0]); m != nil {
				// a mounted router (or static files: not a route we know)
				for _, a := range args[1:] {
					name := strings.TrimSpace(a)
					if file, ok := imports[name]; ok {
						if err := expressFile(file, normalize(prefix, m[1]), checksOf(args[1:len(args)-1], checks), out, seen); err != nil {
							return fmt.Errorf("%s: %w", filepath.Base(path), err)
						}
					}
				}
				continue
			}
			checks = checksOf(args, checks)
		case "get", "post", "put", "patch", "delete", "all":
			if len(args) < 2 {
				continue
			}
			m := stringToken.FindStringSubmatch(args[0])
			if m == nil {
				continue
			}
			full := normalize(prefix, m[1])
			method := strings.ToUpper(call.method)
			if method == "ALL" {
				method = "ANY"
			}
			*out = append(*out, Route{Method: method, Path: full, Group: groupOf(full), Checks: checksOf(args[1:len(args)-1], checks)})
		}
	}
	return nil
}

func checksOf(middleware []string, checks []string) []string {
	for _, mw := range middleware {
		name := strings.TrimSpace(mw)
		if i := strings.IndexAny(name, "(."); i >= 0 {
			name = name[:i]
		}
		checks = addCheck(checks, expressChecks[name])
	}
	if checks == nil {
		return []string{}
	}
	return checks
}

func resolveTS(dir, spec string) string {
	base := filepath.Join(dir, spec)
	for _, cand := range []string{base + ".ts", base + ".js", filepath.Join(base, "index.ts"), base} {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	return base + ".ts"
}

type routerCall struct {
	method string
	args   string
}

// calls finds <receiver>.<method>( ... ) with balanced parentheses, in source order.
func calls(src string, receivers map[string]bool) []routerCall {
	var out []routerCall
	re := regexp.MustCompile(`\b(\w+)\s*\.\s*(use|get|post|put|patch|delete|all)\s*\(`)
	for _, loc := range re.FindAllStringSubmatchIndex(src, -1) {
		if !receivers[src[loc[2]:loc[3]]] {
			continue
		}
		start := loc[1]
		depth, i := 1, start
		for ; i < len(src) && depth > 0; i++ {
			switch src[i] {
			case '(':
				depth++
			case ')':
				depth--
			case '\'', '"', '`':
				q := src[i]
				for i++; i < len(src) && src[i] != q; i++ {
					if src[i] == '\\' {
						i++
					}
				}
			}
		}
		out = append(out, routerCall{method: src[loc[4]:loc[5]], args: src[start : i-1]})
	}
	return out
}

// splitArgs splits at top-level commas.
func splitArgs(s string) []string {
	var (
		out   []string
		depth int
		start int
	)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '\'', '"', '`':
			q := s[i]
			for i++; i < len(s) && s[i] != q; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if rest := strings.TrimSpace(s[start:]); rest != "" {
		out = append(out, rest)
	}
	return out
}

var (
	blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineComment  = regexp.MustCompile(`(?m)^\s*//.*$`)
)

func stripComments(s string) string {
	return lineComment.ReplaceAllString(blockComment.ReplaceAllString(s, ""), "")
}
