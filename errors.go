package segment

import "errors"

var (
	ErrClosed       = errors.New("segment: store closed")
	ErrInvalidKey   = errors.New("segment: invalid key")
	ErrEmptySegment = errors.New("segment: empty segment")
	ErrCorruptWAL   = errors.New("segment: corrupt wal record")
	ErrDiskFull     = errors.New("segment: disk full")
	ErrPartialRead  = errors.New("segment: partial segment read")
	ErrIndexMiss    = errors.New("segment: index miss")
	ErrMergeAbort   = errors.New("segment: merge aborted")
)
