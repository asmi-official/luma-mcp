package knowledge

import (
	"regexp"
	"strings"
)

// Section is a document cut at its headings, so a search hit points at the part
// of a document that answers, not the whole of it.
type Section struct {
	Ord     int
	Heading string
	// Text includes the heading line.
	Text string
}

var headingLine = regexp.MustCompile(`^#{1,4}\s+(.*)$`)

// SectionsOf cuts text at #..#### headings outside code fences. Text before the
// first heading is a section headed with the doc name.
func SectionsOf(doc, text string) []Section {
	var (
		sections []Section
		heading  = doc
		lines    []string
		inFence  bool
	)
	flush := func() {
		body := strings.TrimSpace(strings.Join(lines, "\n"))
		if body != "" {
			sections = append(sections, Section{Ord: len(sections), Heading: heading, Text: body})
		}
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
		}
		if m := headingLine.FindStringSubmatch(line); m != nil && !inFence {
			flush()
			heading, lines = strings.TrimSpace(m[1]), []string{line}
			continue
		}
		lines = append(lines, line)
	}
	flush()
	return sections
}
