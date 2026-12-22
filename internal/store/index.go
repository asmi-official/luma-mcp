package store

import (
	"context"
	"encoding/json"
	"fmt"

	"luma-mcp/internal/core"
	"luma-mcp/internal/knowledge"

	"github.com/jackc/pgx/v5"
)

// Owners of non-service documents in kb_sections: OwnerPlatform, and
// OwnerUI + "/" + app for each web app.
const (
	OwnerPlatform = "platform"
	OwnerUI       = "ui"
)

// UIOwner is the owner of a web app's documents.
func UIOwner(app string) string { return OwnerUI + "/" + app }

// ReplaceAll swaps the whole index for b in one transaction, so readers never see
// a half-built index, and bumps the version so running servers reload.
func (s *Store) ReplaceAll(ctx context.Context, b *knowledge.Base) (sections int, err error) {
	base, err := json.Marshal(b)
	if err != nil {
		return 0, err
	}
	rows := sectionRows(b)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `TRUNCATE kb_sections`); err != nil {
			return err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"kb_sections"},
			[]string{"env", "owner", "doc", "ord", "heading", "body"}, pgx.CopyFromRows(rows)); err != nil {
			return fmt.Errorf("index sections: %w", err)
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO kb_snapshot (id, version, base) VALUES (1, 1, $1)
			ON CONFLICT (id) DO UPDATE SET version = kb_snapshot.version + 1, indexed_at = now(), base = $1`, base)
		return err
	})
	return len(rows), err
}

func sectionRows(b *knowledge.Base) [][]any {
	var rows [][]any
	add := func(env, owner string, docs knowledge.Docs) {
		for _, name := range docs.Names() {
			for _, sec := range knowledge.SectionsOf(name, docs[name]) {
				rows = append(rows, []any{env, owner, name, sec.Ord, sec.Heading, sec.Text})
			}
		}
	}
	add("", OwnerPlatform, b.Platform)
	for _, env := range core.Envs {
		for _, app := range b.UIs {
			add(string(env), UIOwner(app.Name), app.Envs[env].Docs)
		}
		for _, svc := range b.Services {
			add(string(env), svc.Name, svc.Envs[env].Docs)
		}
	}
	return rows
}
