package index

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/LYH2263/go-segment/internal/record"
	"github.com/LYH2263/go-segment/internal/seglog"
)

// Reader resolves keys through segment index layers.
type Reader struct {
	pipe *seglog.Pipeline
	tree *BTree
}

// NewReader creates an index reader bound to a pipeline.
func NewReader(pipe *seglog.Pipeline) *Reader {
	return &Reader{pipe: pipe, tree: NewBTree()}
}

// Get loads the payload for key across segment indexes.
func (r *Reader) Get(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	segs := r.pipe.Segments()
	for i := len(segs) - 1; i >= 0; i-- {
		seg := segs[i]
		off, ok := seg.Index[key]
		if !ok {
			continue
		}
		raw, err := r.readAt(seg, off)
		if err != nil {
			return nil, err
		}
		return raw, nil
	}
	return nil, fmt.Errorf("index: key %q not found", key)
}

func (r *Reader) readAt(seg seglog.SegmentState, off int64) ([]byte, error) {
	base := 8 + int(off)
	if off < 0 || base >= len(seg.Data) {
		return nil, fmt.Errorf("index: offset out of range")
	}
	h, _, err := record.DecodeHeader(seg.Data[base:])
	if err != nil {
		return nil, err
	}
	klen := len(h.Key)
	payloadOff := base + 4 + klen + 4
	if payloadOff+h.Size > len(seg.Data) {
		return nil, fmt.Errorf("index: truncated record")
	}
	return append([]byte(nil), seg.Data[payloadOff:payloadOff+h.Size]...), nil
}

// Scan walks keys in [start, end).
func (r *Reader) Scan(ctx context.Context, start, end string, fn func(key string, r io.Reader) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	segs := r.pipe.Segments()
	seen := map[string]struct{}{}
	for i := len(segs) - 1; i >= 0; i-- {
		seg := segs[i]
		for k := range seg.Index {
			if k < start || k >= end {
				continue
			}
			if _, dup := seen[k]; dup {
				continue
			}
			seen[k] = struct{}{}
			if err := ctx.Err(); err != nil {
				return err
			}
			val, err := r.Get(ctx, k)
			if err != nil {
				return err
			}
			if err := fn(k, strings.NewReader(string(val))); err != nil {
				return err
			}
		}
	}
	return nil
}

// Snapshot captures a point-in-time index view.
func (r *Reader) Snapshot(ctx context.Context) (*Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return BuildSnapshot(r.pipe)
}
