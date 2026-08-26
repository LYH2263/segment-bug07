package wal

import "errors"

var (
	ErrDiskFull   = errors.New("wal: disk full")
	ErrCorrupt    = errors.New("wal: corrupt record")
	ErrSyncFailed = errors.New("wal: sync failed")
)
