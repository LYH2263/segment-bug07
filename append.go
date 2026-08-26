package segment

import (
	"context"

	"github.com/LYH2263/go-segment/internal/seglog"
)

// Appender streams key/value records through WAL append and segment staging.
type Appender struct {
	store *Store
	sess  *seglog.AppendSession
}

// NewAppender starts an append session for stream streamID.
func (s *Store) NewAppender(streamID string) (*Appender, error) {
	sess, err := s.pipe.NewAppendSession(streamID)
	if err != nil {
		return nil, err
	}
	return &Appender{store: s, sess: sess}, nil
}

// Append writes one record through the WAL append pipeline.
func (a *Appender) Append(ctx context.Context, key string, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return a.sess.Append(ctx, key, payload)
}

// Flush seals the active segment and returns metadata.
func (a *Appender) Flush(ctx context.Context) (*SegmentMeta, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res, err := a.sess.Flush(ctx)
	if err != nil {
		return nil, err
	}
	return &SegmentMeta{
		ID: res.SegmentID, MinKey: res.MinKey, MaxKey: res.MaxKey,
		ByteSize: res.ByteSize, Records: res.Records, Level: res.Level,
	}, nil
}
