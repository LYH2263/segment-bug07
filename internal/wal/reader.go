package wal

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

// Replay scans WAL bytes and invokes fn for each record.
func Replay(data []byte, fn func(Record) error) error {
	i := 0
	for i < len(data) {
		if i+8 > len(data) {
			return fmt.Errorf("wal: truncated header")
		}
		seq := binary.BigEndian.Uint64(data[i:])
		i += 8
		if i+4 > len(data) {
			return fmt.Errorf("wal: truncated key len")
		}
		klen := int(binary.BigEndian.Uint32(data[i:]))
		i += 4
		if i+klen > len(data) {
			return fmt.Errorf("wal: truncated key")
		}
		key := string(data[i : i+klen])
		i += klen
		if i+4 > len(data) {
			return fmt.Errorf("wal: truncated payload len")
		}
		plen := int(binary.BigEndian.Uint32(data[i:]))
		i += 4
		if i+plen+4 > len(data) {
			return fmt.Errorf("wal: truncated payload")
		}
		payload := append([]byte(nil), data[i:i+plen]...)
		i += plen
		stored := binary.BigEndian.Uint32(data[i:])
		i += 4
		base := data[i-plen-4-klen-4-8 : i-4]
		if crc32.ChecksumIEEE(base) != stored {
			return fmt.Errorf("wal: crc mismatch seq=%d", seq)
		}
		if err := fn(Record{Seq: seq, Key: key, Payload: payload}); err != nil {
			return err
		}
	}
	return nil
}
