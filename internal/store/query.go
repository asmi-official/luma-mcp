package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"

	"github.com/jackc/pgx/v5"
)

// ErrNoIndex means luma-index has not run against this database yet.
var ErrNoIndex = errors.New("the knowledge index is empty: run luma-index")

// Version of the index, 0 when there is none. Cheap: servers poll it to reload.
func (s *Store) Version(ctx context.Context) (int64, error) {
	var v int64
	err := s.pool.QueryRow(ctx, `SELECT version FROM kb_snapshot WHERE id = 1`).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return v, err
}

// Snapshot is the knowledge base at a version.
func (s *Store) Snapshot(ctx context.Context) (*knowledge.Base, int64, error) {
	var (
		v   int64
		raw []byte
	)
	err := s.pool.QueryRow(ctx, `SELECT version, base FROM kb_snapshot WHERE id = 1`).Scan(&v, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, ErrNoIndex
	}
	if err != nil {
		return nil, 0, err
	}
	var b knowledge.Base
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, 0, err
	}
	return &b, v, nil
}

type SearchParams struct {
	Env core.Env
	// Groups of words that mean the same (knowledge.Glossary.QueryGroups). A section
	// matching more groups ranks first, then by full-text rank.
	Groups [][]string
	// Owners limits to these owners (platform, ui, service names); empty: all.
	Owners []string
	// Exclude is "owner/doc" never returned (the glossary: how search understands words, not an answer).
	Exclude []string
	Limit   int
}

type SearchHit struct {
	Owner   string
	Doc     string
	Heading string
	Body    string
	Matched int
}

// Search finds the sections of one environment (plus platform) matching the most groups.
func (s *Store) Search(ctx context.Context, p SearchParams) ([]SearchHit, error) {
	var queries []string
	for _, g := range p.Groups {
		if q := groupQuery(g); q != "" {
			queries = append(queries, q)
		}
	}
	if len(queries) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		WITH g AS (
			SELECT to_tsquery('indonesian', q) AS q FROM unnest($1::text[]) AS t(q)
		)
		SELECT s.owner, s.doc, s.heading, s.body,
		       count(*) AS matched, sum(ts_rank_cd(s.tsv, g.q)) AS score
		FROM kb_sections s JOIN g ON s.tsv @@ g.q
		WHERE s.env IN ('', $2)
		  AND (cardinality($3::text[]) = 0 OR s.owner = ANY($3))
		  AND NOT (s.owner || '/' || s.doc = ANY($4::text[]))
		GROUP BY s.env, s.owner, s.doc, s.ord
		ORDER BY matched DESC, score DESC, s.owner, s.doc, s.ord
		LIMIT $5`,
		queries, string(p.Env), nonNil(p.Owners), nonNil(p.Exclude), p.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (SearchHit, error) {
		var (
			h     SearchHit
			score float32
		)
		err := r.Scan(&h.Owner, &h.Doc, &h.Heading, &h.Body, &h.Matched, &score)
		return h, err
	})
}

// groupQuery is a tsquery matching any form of a group; a form of several words
// is a phrase ("customer po" -> customer <-> po).
func groupQuery(forms []string) string {
	var alts []string
	for _, f := range forms {
		ws := strings.FieldsFunc(f, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if len(ws) == 0 {
			continue
		}
		alts = append(alts, "("+strings.Join(ws, " <-> ")+")")
	}
	return strings.Join(alts, " | ")
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
