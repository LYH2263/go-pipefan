package fanout

import (
	"sync"

	"example.com/pipefan/internal/sink"
)

// FailPolicy 扇出失败策略。
type FailPolicy int

const (
	FailFast FailPolicy = iota
	Continue
)

// Fanout 多 Sink 调度器。
type Fanout struct {
	mu       sync.Mutex
	sinks    map[string]sink.Sink
	defName  string
	policy   FailPolicy
	extra    []string // 额外扇出目标（除 default 外）
}

// New 构造。
func New(policy FailPolicy) *Fanout {
	return &Fanout{
		sinks:  make(map[string]sink.Sink),
		policy: policy,
	}
}

// Reset 清空并设策略。
func (f *Fanout) Reset(policy FailPolicy) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sinks = make(map[string]sink.Sink)
	f.defName = ""
	f.policy = policy
	f.extra = nil
}

// SetSink 注册。
func (f *Fanout) SetSink(name string, s sink.Sink) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sinks[name] = s
}

// SetDefault 设置默认名。
func (f *Fanout) SetDefault(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.defName = name
}

// AddExtra 追加额外目标。
func (f *Fanout) AddExtra(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.extra = append(f.extra, name)
}

// DefaultName 默认名。
func (f *Fanout) DefaultName() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.defName
}
