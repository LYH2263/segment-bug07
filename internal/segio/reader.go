package segio

import "io"

// ReadExact reads exactly n bytes from r.
func ReadExact(r io.Reader, n int) ([]byte, error) {
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}
