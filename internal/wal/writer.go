package wal

import (
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

// SyncMode controls WAL durability.
type SyncMode string

const (
	SyncEvery SyncMode = "every"
	SyncBatch SyncMode = "batch"
	SyncNone  SyncMode = "none"
)

// Record is one WAL entry.
type Record struct {
	Seq     uint64
	Key     string
	Payload []byte
}

// Writer appends records to an in-memory WAL buffer with optional sync.
type Writer struct {
	mode   SyncMode
	buf    []byte
	seq    uint64
	synced uint64
}

// NewWriter creates a WAL writer.
func NewWriter(mode SyncMode) *Writer {
	return &Writer{mode: mode}
}

// Append serializes and appends one record.
//
// The context is honored before the buffer is mutated: a canceled context
// aborts the append without touching w.buf or advancing w.seq, so a stream
// that the client cancels mid-flight stops growing the WAL rather than
// persisting records that were queued after the cancellation.
func (w *Writer) Append(ctx context.Context, rec Record) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(rec.Key) == 0 {
		return fmt.Errorf("wal: empty key")
	}
	w.seq++
	body := encodeRecord(rec)
	w.buf = append(w.buf, body...)
	if w.mode == SyncEvery {
		w.synced = w.seq
	}
	return nil
}

func encodeRecord(rec Record) []byte {
	kb := []byte(rec.Key)
	pb := rec.Payload
	out := make([]byte, 8+4+len(kb)+4+len(pb)+4)
	off := 0
	binary.BigEndian.PutUint64(out[off:], rec.Seq)
	off += 8
	binary.BigEndian.PutUint32(out[off:], uint32(len(kb)))
	off += 4
	copy(out[off:], kb)
	off += len(kb)
	binary.BigEndian.PutUint32(out[off:], uint32(len(pb)))
	off += 4
	copy(out[off:], pb)
	off += len(pb)
	crc := crc32.ChecksumIEEE(out[:off])
	binary.BigEndian.PutUint32(out[off:], crc)
	return out
}

// Bytes returns accumulated WAL bytes.
func (w *Writer) Bytes() []byte {
	return append([]byte(nil), w.buf...)
}
