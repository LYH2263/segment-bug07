package seglog

import (
	"context"
	"encoding/binary"
	"fmt"

	"github.com/LYH2263/go-segment/internal/record"
	"github.com/LYH2263/go-segment/internal/wal"
)

// Stages wires WAL append and segment seal steps.
type Stages struct {
	pipe *Pipeline
}

// NewStages binds stages to a pipeline.
func NewStages(p *Pipeline) *Stages {
	return &Stages{pipe: p}
}

// AppendRecord executes WAL append for one key/value record.
func (s *Stages) AppendRecord(ctx context.Context, sess *AppendSession, key string, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rec := wal.Record{Seq: uint64(sess.recs + 1), Key: key, Payload: payload}
	if err := sess.wal.Append(ctx, rec); err != nil {
		return err
	}
	enc, err := record.Encode(key, payload)
	if err != nil {
		return err
	}
	sess.buf = append(sess.buf, enc...)
	sess.off += int64(len(enc))
	sess.recs++
	if sess.minKey == "" || key < sess.minKey {
		sess.minKey = key
	}
	if key > sess.maxKey {
		sess.maxKey = key
	}
	return nil
}

// FlushSegment seals buffered records into a registered segment.
func (s *Stages) FlushSegment(ctx context.Context, sess *AppendSession) (*AppendResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if sess.recs == 0 {
		return nil, fmt.Errorf("seglog: empty append session")
	}
	idx := make(map[string]int64)
	off := int64(0)
	for i := 0; i < len(sess.buf); {
		h, n, err := record.DecodeHeader(sess.buf[i:])
		if err != nil {
			return nil, err
		}
		idx[h.Key] = off
		off += int64(n)
		i += n
	}
	hdr := make([]byte, 8)
	binary.BigEndian.PutUint64(hdr, uint64(sess.recs))
	data := append(hdr, sess.buf...)
	st := SegmentState{
		ID: sess.segID, MinKey: sess.minKey, MaxKey: sess.maxKey,
		ByteSize: int64(len(data)), Records: sess.recs, Level: 0,
		Data: data, Index: idx,
	}
	s.pipe.RegisterSegment(st)
	return &AppendResult{
		SegmentID: st.ID, MinKey: st.MinKey, MaxKey: st.MaxKey,
		ByteSize: st.ByteSize, Records: st.Records, Level: st.Level,
	}, nil
}
