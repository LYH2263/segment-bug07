package compact

// LevelStats summarizes segments per compaction level.
type LevelStats struct {
	Level int
	Count int
	Bytes int64
}

// Stats returns compaction level statistics.
func (c *Compactor) Stats() []LevelStats {
	counts := map[int]LevelStats{}
	for _, s := range c.pipe.Segments() {
		st := counts[s.Level]
		st.Level = s.Level
		st.Count++
		st.Bytes += s.ByteSize
		counts[s.Level] = st
	}
	out := make([]LevelStats, 0, len(counts))
	for _, v := range counts {
		out = append(out, v)
	}
	return out
}
