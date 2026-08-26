package seglog

import "errors"

var (
	ErrSegmentNotFound = errors.New("seglog: segment not found")
	ErrSegmentBounds   = errors.New("seglog: segment out of bounds")
)
