package knowledge

import (
	"regexp"
	"strings"
)

// Kind is one of the four kinds of relation (after Mark Burgess, "semantic spacetime").
// Any relation, named in the words of the business, is one of them and reads both ways.
type Kind string

const (
	Alur       Kind = "alur"       // one thing leads to another: a step, a call, a status change
	Berisi     Kind = "berisi"     // one thing holds another: a menu its screens, a service its data
	Menyatakan Kind = "menyatakan" // one thing says something about another: a rule, where it is set, who handles it
	Mirip      Kind = "mirip"      // two names for the same or a comparable thing
)

// Relations are the relation names documents may use, by kind. A name not listed
// is kept as Menyatakan and reported by luma-index so it can be added here or renamed.
var Relations = map[string]Kind{
	"lalu":                    Alur,
	"menghasilkan":            Alur,
	"memanggil":               Alur,
	"diteruskan ke":           Alur,
	"mengirim ke":             Alur,
	"mengirim notifikasi ke":  Alur,
	"membaca dari":            Alur,
	"mengubah status menjadi": Alur,
	"membuka":                 Alur,
	"berisi":                  Berisi,
	"menyimpan data di":       Berisi,
	"membutuhkan":             Menyatakan,
	"ditolak bila":            Menyatakan,
	"diatur di":               Menyatakan,
	"ditangani oleh":          Menyatakan,
	"berarti":                 Menyatakan,
	"muncul saat":             Menyatakan,
	"dicek oleh":              Menyatakan,
	"sama dengan":             Mirip,
	"mirip":                   Mirip,
	"dibedakan dengan":        Mirip,
}

// reversed names are written the other way round: "B bagian dari A" is "A berisi B".
var reversed = map[string]string{"bagian dari": "berisi", "dipanggil oleh": "memanggil"}

type Edge struct {
	From     string `json:"from"`
	Relation string `json:"relation"`
	Kind     Kind   `json:"kind"`
	To       string `json:"to"`
	// Source is where it was read: <service>/<doc>, ui/<doc>, platform/<doc>, proxy, service.json.
	Source string `json:"source"`
}

var spaces = regexp.MustCompile(`\s+`)

// Normalize is how names and query words are compared: lower case, one space
// between words, no backticks.
func Normalize(text string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(strings.ToLower(strings.ReplaceAll(text, "`", "")), " "))
}

// Cell is a table cell or relation part without backticks.
func Cell(text string) string { return strings.TrimSpace(strings.ReplaceAll(text, "`", "")) }

var fence = regexp.MustCompile("^\\s*```\\s*(\\S*)")

// RelationsOf reads the ```relasi blocks of a document: one "<from> | <relation> | <to>"
// per line. Unknown relation names are recorded in unknown (when not nil) by source.
func RelationsOf(text, source string, unknown map[string][]string) []Edge {
	var edges []Edge
	inBlock := false
	for line := range strings.SplitSeq(text, "\n") {
		if m := fence.FindStringSubmatch(line); m != nil {
			inBlock = !inBlock && m[1] == "relasi"
			continue
		}
		trimmed := strings.TrimSpace(line)
		if !inBlock || trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			continue
		}
		from, relation, to := Cell(parts[0]), Normalize(parts[1]), Cell(parts[2])
		if from == "" || relation == "" || to == "" {
			continue
		}
		if r, ok := reversed[relation]; ok {
			from, relation, to = to, r, from
		}
		kind, ok := Relations[relation]
		if !ok {
			if unknown != nil {
				unknown[relation] = append(unknown[relation], source)
			}
			kind = Menyatakan
		}
		edges = append(edges, Edge{From: from, Relation: relation, Kind: kind, To: to, Source: source})
	}
	return edges
}
