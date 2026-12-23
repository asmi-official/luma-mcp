package main

import "regexp"

// Logs leave the VPS, so what looks like a credential is masked by the agent before anything else sees it.
var redactions = []struct {
	pattern *regexp.Regexp
	with    string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(-----END [A-Z ]*PRIVATE KEY-----|$)`), "[masked key]"},
	{regexp.MustCompile(`eyJ[\w-]{8,}\.[\w-]+\.[\w-]*`), "[masked token]"},
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[\w.~+/=-]{8,}`), "$1 [masked]"},
	{regexp.MustCompile(`\b(msk_|sk-|ghp_|ghs_|github_pat_|AIza|GOCSPX-|(?:SB-)?Mid-server-)[\w-]{8,}`), "$1[masked]"},
	{regexp.MustCompile(`(://[^:/\s@]+:)[^@\s]+@`), "$1[masked]@"},
	{regexp.MustCompile(`(?i)([\w-]*(?:password|passwd|secret|token|api[_-]?key|authorization|cookie)["']?\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s,;&}]+)`), "$1[masked]"},
}

func redact(text string) string {
	for _, r := range redactions {
		text = r.pattern.ReplaceAllString(text, r.with)
	}
	return text
}
