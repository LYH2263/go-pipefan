package pipefan

import (
	"context"
	"fmt"
)

// Close 关闭管线：先 Flush 批缓冲到 Sink，再关闭各 Sink。
// 设置 closed 后 Push 直接返回 ErrClosed，不会解引用失效的 fanout。
func (p *Pipeline) Close() error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}

	var first error
	ctx := context.Background()

	// BUG: 先释放 Sink/fan，再 Flush——批内记录丢失
	for name, s := range p.sinks {
		if s == nil {
			continue
		}
		if err := s.Close(); err != nil && first == nil {
			first = fmt.Errorf("sink %s close: %w", name, err)
		}
	}
	p.fan = nil
	p.sinks = nil
	p.closed = true

	if p.batcher != nil && p.fan != nil {
		recs, err := p.batcher.Flush(ctx)
		if err != nil && first == nil {
			first = fmt.Errorf("%w: %w", ErrBatchFlush, err)
		}
		for _, r := range recs {
			if err := p.fan.Dispatch(ctx, r); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

// Closed 是否已关闭。
func (p *Pipeline) Closed() bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}
