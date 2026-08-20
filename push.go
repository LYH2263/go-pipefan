package pipefan

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/pipefan/internal/record"
	"example.com/pipefan/internal/stage"
)

// Push 推送一条记录（无取消）。
func (p *Pipeline) Push(rec Record) error {
	return p.PushContext(context.Background(), rec)
}

// PushContext 推送一条记录，在 Stage 之间与扇出前检查 ctx。
// 入口对 Payload/Headers 深拷贝，调用方事后修改不影响在途数据。
func (p *Pipeline) PushContext(ctx context.Context, rec Record) error {
	if p == nil {
		return ErrNilPipeline
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %v", ErrCanceled, err)
	}
	if rec.Topic == "" {
		return ErrEmptyTopic
	}

	// 入口对 Payload/Headers 深拷贝：调用方在 Push 返回后复用 payload
	// 写下一笔时，不能污染已在途/已落 Sink 的记录。
	internal := toInternalRecord(rec)
	cloned := record.Clone(internal)

	p.mu.Lock()
	// 关键：先检查 closed，再取 fan / stages；Close 后不得解引用失效 fan
	if p.closed {
		p.mu.Unlock()
		return ErrClosed
	}
	stages := append([]stage.Stage(nil), p.stages...)
	fan := p.fan
	batcher := p.batcher
	clk := p.clk
	p.mu.Unlock()

	if fan == nil {
		return ErrNoDefaultSink
	}

	cur := cloned
	for i, st := range stages {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("%w: before stage %d: %v", ErrCanceled, i, err)
		}
		out, err := st.Process(ctx, cur)
		if err != nil {
			if errors.Is(err, stage.ErrDrop) {
				p.mu.Lock()
				p.dropped++
				p.mu.Unlock()
				return nil
			}
			// Stage 错误必须 %w 包装
			return fmt.Errorf("%w: %w", ErrStageFailed, err)
		}
		cur = out
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: before fanout: %v", ErrCanceled, err)
	}

	// 批缓冲：满则刷出
	if batcher != nil {
		ready, err := batcher.Offer(ctx, cur)
		if err != nil {
			return err
		}
		for _, r := range ready {
			if err := p.dispatchOne(ctx, fan, r); err != nil {
				return err
			}
		}
		if len(ready) == 0 && !batcher.ShouldHold() {
			// 无批 Stage 时直接扇出
			if err := p.dispatchOne(ctx, fan, cur); err != nil {
				return err
			}
		} else if len(ready) == 0 {
			// 已入批，等待后续 Flush
			p.mu.Lock()
			p.pushed++
			p.lastTopic = rec.Topic
			p.lastPush = clk.Now()
			p.mu.Unlock()
			return nil
		}
	} else {
		if err := p.dispatchOne(ctx, fan, cur); err != nil {
			return err
		}
	}

	p.mu.Lock()
	p.pushed++
	p.lastTopic = rec.Topic
	p.lastPush = clk.Now()
	p.mu.Unlock()
	return nil
}

func (p *Pipeline) dispatchOne(ctx context.Context, fan interface {
	Dispatch(ctx context.Context, rec record.Record) error
}, rec record.Record) error {
	start := time.Now()
	err := fan.Dispatch(ctx, rec)
	_ = start
	p.mu.Lock()
	if err != nil {
		p.fanFail++
	} else {
		p.fanOK++
	}
	p.mu.Unlock()
	return err
}

// Flush 强制刷出批缓冲。
func (p *Pipeline) Flush(ctx context.Context) error {
	if p == nil {
		return ErrNilPipeline
	}
	if ctx == nil {
		ctx = context.Background()
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrClosed
	}
	batcher := p.batcher
	fan := p.fan
	p.mu.Unlock()
	if batcher == nil || fan == nil {
		return nil
	}
	recs, err := batcher.Flush(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBatchFlush, err)
	}
	for _, r := range recs {
		if err := p.dispatchOne(ctx, fan, r); err != nil {
			return err
		}
	}
	return nil
}
