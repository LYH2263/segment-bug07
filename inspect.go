package segment

import (
	"encoding/json"

	"github.com/LYH2263/go-segment/internal/seglog"
)

// InspectDump returns JSON diagnostics for the segment pipeline.
func (s *Store) InspectDump() ([]byte, error) {
	snap := seglog.InspectSnapshot{
		SegmentSize: s.segSize,
		WalSync:     string(s.walSync),
		StageCount:  s.pipe.StageCount(),
	}
	return json.Marshal(snap)
}
