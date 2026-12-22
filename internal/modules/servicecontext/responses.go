package servicecontext

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"luma-mcp/internal/core"
)

const maxMatches = 15

var (
	// keys of a response body that carry what went wrong
	messageKey = regexp.MustCompile(`(?i)^(message|msg|error|errors|detail|details|description|reason|title)$`)
	codeKey    = regexp.MustCompile(`(?i)^(code|error_code|errcode|status_code)$`)
	// a printf verb in a message written as in the code (%s, %d, %v, %.2f)
	verb    = regexp.MustCompile(`%[-+# 0-9.]*[sdvtfqxXw]`)
	quoted  = regexp.MustCompile("`([^`]{8,})`|\"([^\"]{8,})\"")
	httpish = regexp.MustCompile(`^[1-5]\d\d$`)
)

type template struct {
	service, doc, line, text string
	pattern                  *regexp.Regexp
	// weight: characters of the template that are not verbs; the longer, the more telling a match
	weight int
}

// templatesOf: every message the documents of an environment quote (in backticks
// or double quotes, 8 characters or more), as a pattern matching it with its verbs
// filled in. Built on first use.
func (c *Catalog) templatesOf(env core.Env) []template {
	c.mu.Lock()
	defer c.mu.Unlock()
	if t, ok := c.templates[env]; ok {
		return t
	}
	var out []template
	for _, s := range c.enabled {
		docs := s.Envs[env].Docs
		for _, doc := range docs.Names() {
			for line := range strings.SplitSeq(docs[doc], "\n") {
				for _, m := range quoted.FindAllStringSubmatch(line, -1) {
					q := m[1]
					if q == "" {
						q = m[2]
					}
					q = strings.Trim(q, `"`)
					parts := verb.Split(q, -1)
					for i := range parts {
						parts[i] = regexp.QuoteMeta(parts[i])
					}
					p, err := regexp.Compile("(?i)^" + strings.Join(parts, ".+?") + "$")
					if err != nil {
						continue
					}
					out = append(out, template{service: s.Name, doc: doc, line: strings.TrimSpace(line), text: q,
						pattern: p, weight: len(verb.ReplaceAllString(q, ""))})
				}
			}
		}
	}
	c.templates[env] = out
	return out
}

type readFromResponse struct {
	JSON     bool     `json:"json"`
	Messages []string `json:"messages"`
	Codes    []string `json:"codes"`
}

// extract: the strings under message-like keys and the codes, from the JSON of a
// pasted response; the lines of the text when it is not JSON.
func extract(pasted string) readFromResponse {
	var messages, codes []string
	add := func(list *[]string, v string) {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(*list, v) {
			*list = append(*list, v)
		}
	}
	var walk func(v any, key string)
	walk = func(v any, key string) {
		switch x := v.(type) {
		case string:
			if strings.TrimSpace(x) == "" {
				return
			}
			if codeKey.MatchString(key) {
				add(&codes, x)
			} else if messageKey.MatchString(key) || key == "" {
				add(&messages, x)
			}
		case float64:
			if codeKey.MatchString(key) {
				add(&codes, fmt.Sprint(x))
			}
		case []any:
			k := ""
			if messageKey.MatchString(key) {
				k = key
			}
			for _, e := range x {
				walk(e, k)
			}
		case map[string]any:
			for k, e := range x {
				walk(e, k)
			}
		}
	}

	isJSON := false
	if start, end := strings.Index(pasted, "{"), strings.LastIndex(pasted, "}"); start >= 0 && end > start {
		var v any
		if json.Unmarshal([]byte(pasted[start:end+1]), &v) == nil {
			walk(v, "root")
			isJSON = true
		}
	}
	if !isJSON || len(messages) == 0 {
		for l := range strings.SplitSeq(pasted, "\n") {
			if l = strings.TrimSpace(l); len(l) >= 8 {
				add(&messages, l)
			}
		}
	}
	slices.Sort(codes)
	return readFromResponse{JSON: isJSON, Messages: orEmpty(messages), Codes: orEmpty(codes)}
}

// matches: the whole message in the template's pattern, a long template inside a
// longer message (an error wrapped by another service), or a long message inside
// a template written with more around it.
func (t template) matches(message string) bool {
	if t.pattern.MatchString(message) {
		return true
	}
	if t.weight < 15 || verb.MatchString(t.text) {
		return false
	}
	tl, ml := strings.ToLower(t.text), strings.ToLower(message)
	return strings.Contains(ml, tl) || (len(ml) >= 15 && strings.Contains(tl, ml))
}

// isBusinessCode: a code of the business (401010, SO_HOLD), not an HTTP status.
func isBusinessCode(code string) bool { return len(code) >= 3 && !httpish.MatchString(code) }

type responseMatch struct {
	Service string `json:"service"`
	Doc     string `json:"doc"`
	Matched string `json:"matched,omitempty"`
	Line    string `json:"line"`
}

type explainResult struct {
	Env              core.Env         `json:"env"`
	ReadFromResponse readFromResponse `json:"read_from_response"`
	Matches          []responseMatch  `json:"matches"`
	LinesWithCode    []responseMatch  `json:"lines_with_code"`
	Related          []searchHit      `json:"related"`
	Route            any              `json:"route"`
	Next             string           `json:"next"`
}

func (c *Catalog) ExplainResponse(ctx context.Context, response, path, method string, env core.Env) (explainResult, error) {
	pasted := strings.TrimSpace(response)
	if pasted == "" {
		return explainResult{}, core.Errorf("response is empty: paste the body of the response or the error text")
	}
	read := extract(pasted)
	all := c.templatesOf(env)

	var found []template
	for _, t := range all {
		if slices.ContainsFunc(read.Messages, t.matches) || slices.Contains(read.Codes, t.text) {
			found = append(found, t)
		}
	}
	// the error catalog first (it explains for users), then the most specific templates
	slices.SortStableFunc(found, func(a, b template) int {
		ca, cb := a.doc == "04-katalog-error", b.doc == "04-katalog-error"
		if ca != cb {
			if ca {
				return -1
			}
			return 1
		}
		return b.weight - a.weight
	})
	out := explainResult{Env: env, ReadFromResponse: read, Matches: []responseMatch{}, LinesWithCode: []responseMatch{}, Related: []searchHit{}}
	seen := map[string]bool{}
	for _, t := range found {
		key := t.service + "|" + t.doc + "|" + t.line
		if seen[key] {
			continue
		}
		seen[key] = true
		out.Matches = append(out.Matches, responseMatch{Service: t.service, Doc: t.doc, Matched: t.text, Line: t.line})
		if len(out.Matches) >= maxMatches {
			break
		}
	}

	// lines naming the codes (e.g. 401010) where no message matched them
	var lookup []*regexp.Regexp
	for _, code := range read.Codes {
		if isBusinessCode(code) {
			lookup = append(lookup, regexp.MustCompile(`\b`+regexp.QuoteMeta(code)+`\b`))
		}
	}
	if len(lookup) > 0 {
		for _, t := range all {
			if slices.ContainsFunc(lookup, func(re *regexp.Regexp) bool { return re.MatchString(t.line) }) {
				out.LinesWithCode = append(out.LinesWithCode, responseMatch{Service: t.service, Doc: t.doc, Line: t.line})
				if len(out.LinesWithCode) >= maxMatches {
					break
				}
			}
		}
	}

	// nothing quoted matched: the sections holding the words of the messages
	if len(out.Matches) == 0 && len(out.LinesWithCode) == 0 && len(read.Messages) > 0 {
		if r, err := c.Search(ctx, strings.Join(read.Messages, " "), "", 5, env); err == nil {
			out.Related = r.Hits
		}
	}

	if path != "" {
		if r, err := c.TraceRoute(path, method, env); err != nil {
			out.Route = map[string]string{"error": err.Error()}
		} else {
			out.Route = r
		}
	}

	if len(out.Matches) > 0 {
		out.Next = "Read the use case of the best match (read_service_doc) for its Kasus and Respons, and 04-katalog-error for what it means to the user."
	} else {
		out.Next = "No documented message matched: the error may come from another service, the proxy, or code without knowledge yet; ask for the URL (path) of the request."
	}
	return out, nil
}
