package compact

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-segment/internal/seglog"
)

// Compactor merges segment logs across levels.
type Compactor struct {
	pipe *seglog.Pipeline
}

// New creates a compactor bound to a pipeline.
func New(pipe *seglog.Pipeline) *Compactor {
	return &Compactor{pipe: pipe}
}

// MergeResult describes one compaction output.
type MergeResult struct {
	SegmentID uint64
	MinKey    string
	MaxKey    string
	ByteSize  int64
	Records   int
	Level     int
}

// Run executes compaction for segments at level.
func (c *Compactor) Run(ctx context.Context, level int) (*MergeResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ids, err := c.Plan(level)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	segs := c.collect(ids)
	if len(segs) == 0 {
		return nil, fmt.Errorf("compact: no segments for plan")
	}
	merged, err := MergeSegments(ctx, segs)
	if err != nil {
		return nil, err
	}
	st := seglog.SegmentState{
		ID: merged.ID, MinKey: merged.MinKey, MaxKey: merged.MaxKey,
		ByteSize: merged.ByteSize, Records: merged.Records, Level: level + 1,
		Data: merged.Data, Index: merged.Index,
	}
	c.pipe.RegisterSegment(st)
	return &MergeResult{
		SegmentID: st.ID, MinKey: st.MinKey, MaxKey: st.MaxKey,
		ByteSize: st.ByteSize, Records: st.Records, Level: st.Level,
	}, nil
}

func (c *Compactor) collect(ids []uint64) []seglog.SegmentState {
	all := c.pipe.Segments()
	var out []seglog.SegmentState
	need := make(map[uint64]struct{}, len(ids))
	for _, id := range ids {
		need[id] = struct{}{}
	}
	for _, s := range all {
		if _, ok := need[s.ID]; ok {
			out = append(out, s)
		}
	}
	return out
}

// Plan selects segment IDs at level eligible for merge.
func (c *Compactor) Plan(level int) ([]uint64, error) {
	var ids []uint64
	for _, s := range c.pipe.Segments() {
		if s.Level == level {
			ids = append(ids, s.ID)
		}
	}
	if len(ids) < 2 {
		return nil, nil
	}
	return ids[:2], nil
}
