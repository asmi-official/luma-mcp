package servicecontext

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"luma-mcp/internal/knowledge"
	"luma-mcp/internal/store"
)

// Index is what the module reads: the snapshot of the knowledge base, its
// version, and full-text search over its sections (the store).
type Index interface {
	Searcher
	Version(ctx context.Context) (int64, error)
	Snapshot(ctx context.Context) (*knowledge.Base, int64, error)
}

// Source hands out the Catalog of the current index version. It checks the
// version at most once per checkEvery, so a luma-index run reaches running
// servers without a restart.
type Source struct {
	index      Index
	only       []string
	checkEvery time.Duration
	log        *slog.Logger

	mu      sync.Mutex
	catalog *Catalog
	version int64
	checked time.Time
}

func NewSource(index Index, only []string, checkEvery time.Duration, log *slog.Logger) *Source {
	return &Source{index: index, only: only, checkEvery: checkEvery, log: log}
}

// Catalog of the newest index. When the index cannot be read, the last good
// catalog keeps serving.
func (s *Source) Catalog(ctx context.Context) (*Catalog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.catalog != nil && time.Since(s.checked) < s.checkEvery {
		return s.catalog, nil
	}
	v, err := s.index.Version(ctx)
	if err != nil {
		if s.catalog != nil {
			s.log.Warn("knowledge index version check failed; serving the last version", "err", err)
			return s.catalog, nil
		}
		return nil, err
	}
	s.checked = time.Now()
	if s.catalog != nil && v == s.version {
		return s.catalog, nil
	}
	if v == 0 {
		return nil, store.ErrNoIndex
	}
	base, v, err := s.index.Snapshot(ctx)
	if err != nil {
		if s.catalog != nil {
			s.log.Warn("knowledge index reload failed; serving the last version", "err", err)
			return s.catalog, nil
		}
		return nil, err
	}
	c, err := NewCatalog(base, s.only, s.index)
	if err != nil {
		return nil, err
	}
	if s.catalog != nil {
		s.log.Info("knowledge index reloaded", "from", s.version, "to", v)
	}
	s.catalog, s.version = c, v
	return c, nil
}
