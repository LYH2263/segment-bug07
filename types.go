package segment

// SegmentMeta describes one on-disk segment file.
type SegmentMeta struct {
	ID       uint64
	MinKey   string
	MaxKey   string
	ByteSize int64
	Records  int
	Level    int
}

// IndexEntry maps a logical key to a byte offset inside a segment.
type IndexEntry struct {
	Key       string
	SegmentID uint64
	Offset    int64
	Size      int
	Seq       uint64
}

// WalRecord is the wire view of one WAL append.
type WalRecord struct {
	Seq     uint64
	Key     string
	Payload []byte
	CRC     uint32
}

// Stats exposes kit counters.
type Stats struct {
	Appended  int64
	Compacted int64
	BytesIn   int64
	BytesOut  int64
	Segments  int64
}
