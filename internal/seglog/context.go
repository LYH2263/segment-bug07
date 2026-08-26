package seglog

import "context"

// InspectSnapshot is exported for diagnostics JSON.
type InspectSnapshot struct {
	SegmentSize int64  `json:"segment_size"`
	WalSync     string `json:"wal_sync"`
	StageCount  int    `json:"stage_count"`
}

// WithAppendDeadline wraps ctx with an optional deadline for append stages.
func WithAppendDeadline(ctx context.Context, fn func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(ctx)
}
