package record

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const MaxKeyLen = 512

var ErrKeyTooLong = errors.New("record: key too long")

// Encode serializes key and payload into a length-prefixed record.
func Encode(key string, payload []byte) ([]byte, error) {
	if key == "" {
		return nil, fmt.Errorf("record: empty key")
	}
	if len(key) > MaxKeyLen {
		return nil, ErrKeyTooLong
	}
	kb := []byte(key)
	out := make([]byte, 4+len(kb)+4+len(payload))
	off := 0
	binary.BigEndian.PutUint32(out[off:], uint32(len(kb)))
	off += 4
	copy(out[off:], kb)
	off += len(kb)
	binary.BigEndian.PutUint32(out[off:], uint32(len(payload)))
	off += 4
	copy(out[off:], payload)
	return out, nil
}

// DecodeHeader parses the header from encoded bytes.
func DecodeHeader(b []byte) (Header, int, error) {
	if len(b) < 8 {
		return Header{}, 0, fmt.Errorf("record: too short")
	}
	klen := int(binary.BigEndian.Uint32(b[0:4]))
	if len(b) < 4+klen+4 {
		return Header{}, 0, fmt.Errorf("record: truncated key")
	}
	key := string(b[4 : 4+klen])
	plen := int(binary.BigEndian.Uint32(b[4+klen : 4+klen+4]))
	total := 4 + klen + 4 + plen
	if len(b) < total {
		return Header{}, 0, fmt.Errorf("record: truncated payload")
	}
	return Header{Key: key, Size: plen}, total, nil
}
