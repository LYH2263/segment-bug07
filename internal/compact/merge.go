package compact

import (
	"context"
	"encoding/binary"
	"fmt"
	"sort"

	"github.com/LYH2263/go-segment/internal/record"
	"github.com/LYH2263/go-segment/internal/seglog"
)

// mergedSegment is the in-memory output of MergeSegments.
type mergedSegment struct {
	ID       uint64
	MinKey   string
	MaxKey   string
	ByteSize int64
	Records  int
	Data     []byte
	Index    map[string]int64
}

type segKV struct {
	key string
	val []byte
}

// MergeSegments combines multiple segment states into one sorted segment.
func MergeSegments(ctx context.Context, segs []seglog.SegmentState) (*mergedSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(segs) == 0 {
		return nil, fmt.Errorf("compact: empty merge input")
	}
	var all []segKV
	minK, maxK := segs[0].MinKey, segs[0].MaxKey
	for _, seg := range segs {
		if seg.MinKey < minK {
			minK = seg.MinKey
		}
		if seg.MaxKey > maxK {
			maxK = seg.MaxKey
		}
		recs, err := scanSegment(seg.Data)
		if err != nil {
			return nil, err
		}
		all = append(all, recs...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].key < all[j].key })
	var buf []byte
	idx := make(map[string]int64)
	for _, item := range all {
		enc, err := record.Encode(item.key, item.val)
		if err != nil {
			return nil, err
		}
		idx[item.key] = int64(len(buf))
		buf = append(buf, enc...)
	}
	hdr := make([]byte, 8)
	binary.BigEndian.PutUint64(hdr, uint64(len(all)))
	data := append(hdr, buf...)
	return &mergedSegment{
		ID: segs[0].ID + 1000, MinKey: minK, MaxKey: maxK,
		ByteSize: int64(len(data)), Records: len(all), Data: data, Index: idx,
	}, nil
}

func scanSegment(data []byte) ([]segKV, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("compact: segment header too short")
	}
	body := data[8:]
	var out []segKV
	for i := 0; i < len(body); {
		h, n, err := record.DecodeHeader(body[i:])
		if err != nil {
			return nil, err
		}
		payloadOff := i + 4 + len(h.Key) + 4
		out = append(out, segKV{key: h.Key, val: append([]byte(nil), body[payloadOff:payloadOff+h.Size]...)})
		i += n
	}
	return out, nil
}
