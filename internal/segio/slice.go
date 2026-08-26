package segio

import (
	"fmt"
	"io"
)

// Slice is a growable byte slice for segment reads.
type Slice struct {
	buf []byte
}

// NewSlice creates an empty slice buffer.
func NewSlice() *Slice { return &Slice{} }

// ReadFromLimited reads up to limit bytes from r.
func (s *Slice) ReadFromLimited(r io.Reader, limit int) ([]byte, error) {
	s.buf = s.buf[:0]
	tmp := make([]byte, 4096)
	for len(s.buf) < limit {
		n, err := r.Read(tmp)
		if n > 0 {
			need := limit - len(s.buf)
			if n > need {
				n = need
			}
			s.buf = append(s.buf, tmp[:n]...)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}
	return append([]byte(nil), s.buf...), nil
}

type limitedFailReader struct {
	r     io.Reader
	limit int
	n     int
}

func (f *limitedFailReader) Read(p []byte) (int, error) {
	if f.n >= f.limit {
		return 0, fmt.Errorf("segio: transport reset")
	}
	max := f.limit - f.n
	if len(p) > max {
		p = p[:max]
	}
	n, err := f.r.Read(p)
	f.n += n
	if f.n >= f.limit && err == nil {
		return n, fmt.Errorf("segio: transport reset")
	}
	return n, err
}

// ReadFromFailAfter reads until reader fails after limit bytes.
func ReadFromFailAfter(s *Slice, r io.Reader, failAfter int, limit int) ([]byte, error) {
	return s.ReadFromLimited(&limitedFailReader{r: r, limit: failAfter}, limit)
}
