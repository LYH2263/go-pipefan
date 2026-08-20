package batch

import (
	"context"

	"example.com/pipefan/internal/record"
)

// Flush 取出全部缓冲。
func (b *Buffer) Flush(ctx context.Context) ([]record.Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.items
	b.items = nil
	return out, nil
}

// FlushIfWaitExceeded 若超过 wait 则刷出。
func (b *Buffer) FlushIfWaitExceeded(ctx context.Context) ([]record.Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.items) == 0 {
		return nil, nil
	}
	if b.wait <= 0 {
		out := b.items
		b.items = nil
		return out, nil
	}
	now := b.clk.Now()
	if now.Sub(b.lastAdd) >= b.wait {
		out := b.items
		b.items = nil
		return out, nil
	}
	return nil, nil
}
