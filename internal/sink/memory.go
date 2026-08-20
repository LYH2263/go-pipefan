package sink

import (
	"context"
	"sync"

	"example.com/pipefan/internal/record"
)

// Memory 内存 Sink。
type Memory struct {
	name string
	mu   sync.Mutex
	recs []record.Record
}

// NewMemory 构造。
func NewMemory(name string) *Memory {
	return &Memory{name: name}
}

func (m *Memory) Name() string { return m.name }

// Write 追加拷贝。
func (m *Memory) Write(ctx context.Context, rec record.Record) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recs = append(m.recs, record.Clone(rec))
	return nil
}

// Close 无资源。
func (m *Memory) Close() error { return nil }

// All 返回拷贝列表。
func (m *Memory) All() []record.Record {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]record.Record, len(m.recs))
	for i := range m.recs {
		out[i] = record.Clone(m.recs[i])
	}
	return out
}

// Len 条数。
func (m *Memory) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.recs)
}

// Clear 清空。
func (m *Memory) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recs = nil
}
