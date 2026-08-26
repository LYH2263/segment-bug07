package segment

import (
	"context"

	"github.com/LYH2263/go-segment/internal/compact"
)

// Compactor triggers segment log compaction merges.
type Compactor struct {
	store *Store
	inner *compact.Compactor
}

// Run executes one compaction pass over eligible segments.
func (c *Compactor) Run(ctx context.Context, level int) (*SegmentMeta, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res, err := c.inner.Run(ctx, level)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	return &SegmentMeta{
		ID: res.SegmentID, MinKey: res.MinKey, MaxKey: res.MaxKey,
		ByteSize: res.ByteSize, Records: res.Records, Level: res.Level,
	}, nil
}

// Plan returns segment IDs selected for the next merge.
func (c *Compactor) Plan(level int) ([]uint64, error) {
	return c.inner.Plan(level)
}
