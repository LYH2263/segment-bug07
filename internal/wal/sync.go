package wal

// Synced returns how many records were durably synced.
func (w *Writer) Synced() uint64 { return w.synced }
