package knowledge

import (
	"slices"
	"strings"
	"unicode"
)

// GlossaryDoc is platform/05-glosarium.md: the terms of the business and the other
// words people use for them. Search finds a section by any of them; the relation
// graph treats them as one thing. Its table: | Istilah | Sama dengan | Arti |, the
// second column separated by commas.
const GlossaryDoc = "05-glosarium"

type Term struct {
	Term    string   `json:"term"`
	Aliases []string `json:"aliases"`
	Meaning string   `json:"meaning"`
}

type Glossary struct {
	Terms []Term
	// forms: every form of a term by each of its forms (normalized): "cpo" -> [cpo, customer po, ...]
	forms map[string][]string
	// termOf: the term each form stands for (normalized): "customer po" -> "cpo"
	termOf map[string]string
	// phrases: the forms, longest first, for cutting a query
	phrases []string
}

func ParseGlossary(text string) *Glossary {
	g := &Glossary{forms: map[string][]string{}, termOf: map[string]string{}}
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, "|") || strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(line, "|")), "-") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		cells = cells[1 : len(cells)-1]
		get := func(i int) string {
			if i < len(cells) {
				return Cell(cells[i])
			}
			return ""
		}
		term := get(0)
		if term == "" || strings.EqualFold(term, "istilah") {
			continue
		}
		var aliases []string
		for a := range strings.SplitSeq(get(1), ",") {
			if a = strings.TrimSpace(a); a != "" && a != "-" {
				aliases = append(aliases, a)
			}
		}
		g.Terms = append(g.Terms, Term{Term: term, Aliases: aliases, Meaning: get(2)})
	}
	for _, t := range g.Terms {
		var forms []string
		for _, f := range append([]string{t.Term}, t.Aliases...) {
			if n := Normalize(f); !slices.Contains(forms, n) {
				forms = append(forms, n)
			}
		}
		for _, f := range forms {
			for _, other := range forms {
				if !slices.Contains(g.forms[f], other) {
					g.forms[f] = append(g.forms[f], other)
				}
			}
			if _, ok := g.termOf[f]; !ok {
				g.termOf[f] = Normalize(t.Term)
			}
		}
	}
	for f := range g.forms {
		g.phrases = append(g.phrases, f)
	}
	slices.SortFunc(g.phrases, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	return g
}

// TermOf is the term a normalized form stands for, or "".
func (g *Glossary) TermOf(form string) string { return g.termOf[form] }

// Term by its normalized name, nil when none.
func (g *Glossary) Term(normalized string) *Term {
	for i := range g.Terms {
		if Normalize(g.Terms[i].Term) == normalized {
			return &g.Terms[i]
		}
	}
	return nil
}

// stopwords say nothing about what to find ("kenapa SO saya di-hold" looks for "so" and "hold").
var stopwords = map[string]bool{
	"di": true, "ke": true, "dari": true, "yang": true, "dan": true, "atau": true, "ini": true, "itu": true,
	"saya": true, "aku": true, "kami": true, "apa": true, "kenapa": true, "mengapa": true, "gimana": true,
	"bagaimana": true, "untuk": true, "ada": true, "tidak": true, "gak": true, "nya": true, "dengan": true,
	"pada": true, "the": true, "of": true, "to": true, "is": true, "and": true, "or": true, "in": true,
}

func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// QueryGroups cuts a query into groups of words that mean the same: the glossary's
// phrases first (longest first), then single words. "cpo ditolak" ->
// [[cpo, customer po, ...], [ditolak]].
func (g *Glossary) QueryGroups(query string) [][]string {
	rest := " " + strings.Join(words(Normalize(query)), " ") + " "
	var groups [][]string
	for _, phrase := range g.phrases {
		at := strings.Index(rest, " "+phrase+" ")
		if at < 0 {
			continue
		}
		groups = append(groups, g.forms[phrase])
		rest = rest[:at] + " " + rest[at+len(phrase)+1:]
	}
	for _, w := range words(rest) {
		if len([]rune(w)) >= 2 && !stopwords[w] {
			groups = append(groups, []string{w})
		}
	}
	return groups
}
