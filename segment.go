package segment

import (
	"sync"
	"sync/atomic"

	"github.com/LYH2263/go-segment/internal/compact"
	"github.com/LYH2263/go-segment/internal/index"
	"github.com/LYH2263/go-segment/internal/segio"
	"github.com/LYH2263/go-segment/internal/seglog"
	"github.com/LYH2263/go-segment/internal/wal"
)

// Store coordinates segment log pipelines, WAL append and index reads.
type Store struct {
	pipe    *seglog.Pipeline
	pool    *segio.Pool
	walSync wal.SyncMode
	segSize int64
	compact *compact.Compactor
	index   *index.Reader

	mu     sync.RWMutex
	closed atomic.Bool
	stats  Stats
}

// New constructs a Store with default dependencies.
func New(opts ...Option) *Store {
	s := &Store{
		pipe:    seglog.New(),
		pool:    segio.NewPool(),
		walSync: wal.SyncEvery,
		segSize: 4 << 20,
	}
	for _, o := range opts {
		o(s)
	}
	s.pipe.SetPool(s.pool)
	s.pipe.SetWalSync(s.walSync)
	s.pipe.SetSegmentSize(s.segSize)
	s.compact = compact.New(s.pipe)
	s.index = index.NewReader(s.pipe)
	return s
}

// Close stops accepting new work.
func (s *Store) Close() error {
	if !s.closed.CompareAndSwap(false, true) {
		return nil
	}
	return nil
}

// Pipeline exposes the underlying orchestrator for diagnostics.
func (s *Store) Pipeline() *seglog.Pipeline {
	return s.pipe
}

// Compactor returns the segment merge engine bound to this store.
func (s *Store) Compactor() *Compactor {
	return &Compactor{store: s, inner: s.compact}
}

// IndexReader returns the index lookup facade.
func (s *Store) IndexReader() *IndexLookup {
	return &IndexLookup{store: s, inner: s.index}
}
