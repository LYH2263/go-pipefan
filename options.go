package pipefan

import (
	"time"

	"example.com/pipefan/internal/clock"
	"example.com/pipefan/internal/persist"
)

// Option 配置 Pipeline。
type Option func(*Pipeline)

// WithClock 注入时钟。
func WithClock(c clock.Clock) Option {
	return func(p *Pipeline) {
		if c != nil {
			p.clk = c
		}
	}
}

// WithFailPolicy 设置 Sink 失败策略。
func WithFailPolicy(pol SinkFailPolicy) Option {
	return func(p *Pipeline) {
		if pol == FailFast || pol == Continue {
			p.failPolicy = pol
		}
	}
}

// WithDefaultSink 指定默认 Sink 名称。
func WithDefaultSink(name string) Option {
	return func(p *Pipeline) {
		p.defaultSink = name
	}
}

// WithPersistPath 管线定义 JSON 持久化路径。
func WithPersistPath(path string) Option {
	return func(p *Pipeline) {
		p.persistPath = path
	}
}

// WithStore 注入自定义持久化 Store（测试可强制 Save 失败）。
func WithStore(s persist.Store) Option {
	return func(p *Pipeline) {
		if s != nil {
			p.store = s
		}
	}
}

// WithName 管线名称。
func WithName(name string) Option {
	return func(p *Pipeline) {
		if name != "" {
			p.name = name
		}
	}
}

// WithBatchSize 批缓冲默认容量。
func WithBatchSize(n int) Option {
	return func(p *Pipeline) {
		if n > 0 {
			p.batchSize = n
		}
	}
}

// WithBatchWait 批等待上限。
func WithBatchWait(d time.Duration) Option {
	return func(p *Pipeline) {
		if d > 0 {
			p.batchWait = d
		}
	}
}
