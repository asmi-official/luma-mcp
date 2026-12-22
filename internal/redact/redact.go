// Package redact masks credentials and personal data before text reaches logs or answers.
package redact

import "regexp"

var rules = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9\-._~+/]+=*`), "Bearer [redacted]"},
	{regexp.MustCompile(`(?i)\b(password|passwd|pwd|secret|token|api[_-]?key|client[_-]?secret)(["']?\s*[:=]\s*["']?)[^\s"',}&]+`), "${1}${2}[redacted]"},
	{regexp.MustCompile(`\b[\w.+-]+@[\w-]+(\.[\w-]+)+\b`), "[email]"},
	{regexp.MustCompile(`\+?\d[\d -]{8,}\d`), "[number]"}, // phone, NIK, account numbers
}

// String returns s with known sensitive patterns replaced.
func String(s string) string {
	for _, r := range rules {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	return s
}
