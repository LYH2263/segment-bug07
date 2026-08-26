package segment

import (
	"github.com/LYH2263/go-segment/internal/segio"
	"github.com/LYH2263/go-segment/internal/wal"
)

// Option configures a Store.
type Option func(*Store)

// WithBufferPool overrides the byte buffer pool.
func WithBufferPool(p *segio.Pool) Option {
	return func(s *Store) {
		s.pool = p
	}
}

// WithWalSync overrides WAL fsync policy.
func WithWalSync(mode wal.SyncMode) Option {
	return func(s *Store) {
		s.walSync = mode
	}
}

// WithSegmentSize sets target segment byte size before compaction.
func WithSegmentSize(n int64) Option {
	return func(s *Store) {
		if n > 0 {
			s.segSize = n
		}
	}
}
