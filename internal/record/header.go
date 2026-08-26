package record

import "fmt"

// Header is the fixed prefix of an encoded segment record.
type Header struct {
	Key    string
	Size   int
}

const HeaderSize = 4 + 4 // key len + payload len placeholders in decode path

// Validate checks header fields.
func (h Header) Validate() error {
	if h.Key == "" {
		return fmt.Errorf("record: empty key")
	}
	if h.Size < 0 {
		return fmt.Errorf("record: negative size")
	}
	return nil
}
