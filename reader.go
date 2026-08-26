package segment

import (
	"context"
	"io"

	"github.com/LYH2263/go-segment/internal/index"
)

// IndexLookup reads indexed records across merged segments.
type IndexLookup struct {
	store *Store
	inner *index.Reader
}

// Get fetches payload bytes for key via the index reader pipeline.
func (l *IndexLookup) Get(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return l.inner.Get(ctx, key)
}

// Scan walks keys in [start, end) through segment index layers.
func (l *IndexLookup) Scan(ctx context.Context, start, end string, fn func(key string, r io.Reader) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return l.inner.Scan(ctx, start, end, fn)
}

// Snapshot returns a point-in-time index view.
func (l *IndexLookup) Snapshot(ctx context.Context) (*index.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return l.inner.Snapshot(ctx)
}
