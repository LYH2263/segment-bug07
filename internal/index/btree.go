package index

import "sort"

// BTree is a simple in-memory index layer for diagnostics.
type BTree struct {
	keys []string
}

// NewBTree creates an empty btree helper.
func NewBTree() *BTree { return &BTree{} }

// Insert adds a key to the diagnostic index.
func (t *BTree) Insert(key string) {
	t.keys = append(t.keys, key)
	sort.Strings(t.keys)
}

// Contains reports whether key exists in the diagnostic layer.
func (t *BTree) Contains(key string) bool {
	i := sort.SearchStrings(t.keys, key)
	return i < len(t.keys) && t.keys[i] == key
}
