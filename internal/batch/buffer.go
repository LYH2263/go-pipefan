package batch

import (
	"context"
	"sync"
	"time"

	"example.com/pipefan/internal/clock"
	"example.com/pipefan/internal/record"
)

// Buffer 批缓冲。
type Buffer struct {
	mu       sync.Mutex
	size     int
	wait     time.Duration
	clk      clock.Clock
	items    []record.Record
	hold     bool // 若为 true，Offer 只入缓冲不立即扇出
	lastAdd  time.Time
}

// NewBuffer 构造。
func NewBuffer(size int, wait time.Duration, clk clock.Clock) *Buffer {
	if size < 1 {
		size = 1
	}
	if clk == nil {
		clk = clock.Real{}
	}
	return &Buffer{size: size, wait: wait, clk: clk, hold: false}
}

// SetHold 是否启用批持有（有 Batch Stage 时可开）。
func (b *Buffer) SetHold(v bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.hold = v
}

// ShouldHold 是否持有。
func (b *Buffer) ShouldHold() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.hold
}

// Offer 入缓冲；满则返回待刷出的一批。
func (b *Buffer) Offer(ctx context.Context, rec record.Record) ([]record.Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.hold {
		return nil, nil
	}
	b.items = append(b.items, record.Clone(rec))
	b.lastAdd = b.clk.Now()
	if len(b.items) >= b.size {
		out := b.items
		b.items = nil
		return out, nil
	}
	return nil, nil
}

// Len 当前缓冲条数。
func (b *Buffer) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.items)
}
