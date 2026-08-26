package segment

import "sync/atomic"

// StatsSnapshot returns a copy of live counters.
func (s *Store) StatsSnapshot() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Stats{
		Appended:  atomic.LoadInt64(&s.stats.Appended),
		Compacted: atomic.LoadInt64(&s.stats.Compacted),
		BytesIn:   atomic.LoadInt64(&s.stats.BytesIn),
		BytesOut:  atomic.LoadInt64(&s.stats.BytesOut),
		Segments:  atomic.LoadInt64(&s.stats.Segments),
	}
}
