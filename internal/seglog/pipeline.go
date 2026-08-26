package seglog

import (
	"context"

	"github.com/LYH2263/go-segment/internal/segio"
	"github.com/LYH2263/go-segment/internal/wal"
)

// Pipeline orchestrates WAL append, segment seal and index staging.
type Pipeline struct {
	pool      *segio.Pool
	walSync   wal.SyncMode
	segSize   int64
	stages    *Stages
	segments  []SegmentState
	nextSegID uint64
}

// SegmentState tracks one sealed segment in memory.
type SegmentState struct {
	ID       uint64
	MinKey   string
	MaxKey   string
	ByteSize int64
	Records  int
	Level    int
	Data     []byte
	Index    map[string]int64
}

// New creates a pipeline with default stage wiring.
func New() *Pipeline {
	p := &Pipeline{
		pool:    segio.NewPool(),
		walSync: wal.SyncEvery,
		segSize: 4 << 20,
	}
	p.stages = NewStages(p)
	return p
}

func (p *Pipeline) SetPool(pool *segio.Pool) {
	if pool != nil {
		p.pool = pool
	}
}

func (p *Pipeline) SetWalSync(mode wal.SyncMode) {
	p.walSync = mode
}

func (p *Pipeline) SetSegmentSize(n int64) {
	if n > 0 {
		p.segSize = n
	}
}

func (p *Pipeline) StageCount() int { return 4 }

// AppendResult is the output of a flushed append session.
type AppendResult struct {
	SegmentID uint64
	MinKey    string
	MaxKey    string
	ByteSize  int64
	Records   int
	Level     int
}

// AppendSession is an active WAL append session.
type AppendSession struct {
	pipe    *Pipeline
	stream  string
	buf     []byte
	off     int64
	recs    int
	minKey  string
	maxKey  string
	wal     *wal.Writer
	segID   uint64
}

// NewAppendSession starts an append session for stream.
func (p *Pipeline) NewAppendSession(stream string) (*AppendSession, error) {
	p.nextSegID++
	w := wal.NewWriter(p.walSync)
	return &AppendSession{
		pipe:   p,
		stream: stream,
		buf:    make([]byte, 0, 4096),
		wal:    w,
		segID:  p.nextSegID,
	}, nil
}

// Append feeds one record through WAL append stages.
func (s *AppendSession) Append(ctx context.Context, key string, payload []byte) error {
	return s.pipe.stages.AppendRecord(ctx, s, key, payload)
}

// Flush seals the segment and registers it with the pipeline.
func (s *AppendSession) Flush(ctx context.Context) (*AppendResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.pipe.stages.FlushSegment(ctx, s)
}

// Segments returns a snapshot of sealed segments.
func (p *Pipeline) Segments() []SegmentState {
	out := make([]SegmentState, len(p.segments))
	copy(out, p.segments)
	return out
}

// RegisterSegment adds a sealed segment to the pipeline catalog.
func (p *Pipeline) RegisterSegment(st SegmentState) {
	p.segments = append(p.segments, st)
}

// ReadSegmentBytes loads raw bytes for segment id at offset.
func (p *Pipeline) ReadSegmentBytes(id uint64, off int64, size int) ([]byte, error) {
	for _, seg := range p.segments {
		if seg.ID != id {
			continue
		}
		if off < 0 || int(off)+size > len(seg.Data) {
			return nil, ErrSegmentBounds
		}
		return append([]byte(nil), seg.Data[off:int(off)+size]...), nil
	}
	return nil, ErrSegmentNotFound
}
