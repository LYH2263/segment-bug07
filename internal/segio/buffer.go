package segio

import "sync"

// Buffer is a reusable byte buffer.
type Buffer struct {
	b []byte
}

// Reset clears the buffer retaining capacity.
func (b *Buffer) Reset() { b.b = b.b[:0] }

// Write appends bytes.
func (b *Buffer) Write(p []byte) (int, error) {
	b.b = append(b.b, p...)
	return len(p), nil
}

// Bytes returns a copy of buffered data.
func (b *Buffer) Bytes() []byte {
	return append([]byte(nil), b.b...)
}

// Pool provides reusable buffers.
type Pool struct {
	p sync.Pool
}

// NewPool creates a buffer pool.
func NewPool() *Pool {
	return &Pool{p: sync.Pool{New: func() any { return &Buffer{} }}}
}

// Get obtains a buffer from the pool.
func (p *Pool) Get() *Buffer {
	return p.p.Get().(*Buffer)
}

// Put returns a buffer to the pool.
func (p *Pool) Put(b *Buffer) {
	b.Reset()
	p.p.Put(b)
}
