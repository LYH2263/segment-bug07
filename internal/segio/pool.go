package segio

// Pool alias helpers for segment IO.
func Dup(b []byte) []byte { return append([]byte(nil), b...) }
