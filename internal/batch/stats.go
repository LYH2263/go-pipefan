package batch

// Stats 批缓冲统计。
type Stats struct {
	Buffered int
	Flushed  uint64
	Offers   uint64
	Holds    bool
}

// SnapshotStats 从 Buffer 取快照。
func (b *Buffer) SnapshotStats() Stats {
	b.mu.Lock()
	defer b.mu.Unlock()
	return Stats{Buffered: len(b.items), Holds: b.hold}
}
