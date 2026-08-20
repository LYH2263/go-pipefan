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

	// 先 Flush 批缓冲并扇出到（仍开着的）Sink，再关闭各 Sink；
	// 否则未达批大小（size=10 但只 Push 一条）的记录会随 Close 丢弃。
	// 注意：此处全程持 p.mu，不可调 p.dispatchOne（它会再次 Lock 致死锁），
	// 直接用 p.fan.Dispatch。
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
