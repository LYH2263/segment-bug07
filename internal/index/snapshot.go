package index

import (
	"fmt"

	"github.com/LYH2263/go-segment/internal/seglog"
)

// Snapshot is a point-in-time view of segment indexes.
type Snapshot struct {
	Segments []SegmentView
	TotalKeys int
}

// SegmentView summarizes one segment index.
type SegmentView struct {
	ID      uint64
	Keys    int
	MinKey  string
	MaxKey  string
}

// BuildSnapshot constructs a snapshot across all segments.
func BuildSnapshot(pipe *seglog.Pipeline) (*Snapshot, error) {
	segs := pipe.Segments()
	snap := &Snapshot{}
	for _, s := range segs {
		if len(s.Index) == 0 {
			return nil, segmentEmptyErr(s.ID)
		}
		snap.Segments = append(snap.Segments, SegmentView{
			ID: s.ID, Keys: len(s.Index), MinKey: s.MinKey, MaxKey: s.MaxKey,
		})
		snap.TotalKeys += len(s.Index)
	}
	return snap, nil
}

func segmentEmptyErr(id uint64) error {
	return fmt.Errorf("index: segment %d has empty index", id)
}
