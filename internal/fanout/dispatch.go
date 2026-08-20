package fanout

import (
	"context"
	"errors"
	"fmt"

	"example.com/pipefan/internal/record"
	"example.com/pipefan/internal/sink"
)

var (
	// ErrNoDefaultSink 默认 Sink 缺失或为 nil。
	ErrNoDefaultSink = errors.New("fanout: default sink missing")
)

// Dispatch 写入默认 Sink 及额外目标。
// 若默认 Sink 未注册或为 nil，拒绝扇出（不 nil 解引用）。
func (f *Fanout) Dispatch(ctx context.Context, rec record.Record) error {
	if f == nil {
		return ErrNoDefaultSink
	}
	f.mu.Lock()
	defName := f.defName
	pol := f.policy
	targets := make([]string, 0, 1+len(f.extra))
	if defName != "" {
		targets = append(targets, defName)
	}
	targets = append(targets, f.extra...)
	// 解析 sink 指针快照
	resolved := make([]sink.Sink, 0, len(targets))
	names := make([]string, 0, len(targets))
	for _, n := range targets {
		s := f.sinks[n]
		resolved = append(resolved, s)
		names = append(names, n)
	}
	f.mu.Unlock()

	if defName == "" {
		return ErrNoDefaultSink
	}
	// 检查默认是否存在且非 nil
	var def sink.Sink
	for i, n := range names {
		if n == defName {
			def = resolved[i]
			break
		}
	}
	if def == nil {
		return ErrNoDefaultSink
	}

	var first error
	ok, fail := 0, 0
	for i, s := range resolved {
		if s == nil {
			fail++
			err := fmt.Errorf("fanout: sink %q is nil", names[i])
			if pol == FailFast {
				return err
			}
			if first == nil {
				first = err
			}
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.Write(ctx, rec); err != nil {
			fail++
			wrapped := fmt.Errorf("fanout write %q: %w", names[i], err)
			if pol == FailFast {
				return wrapped
			}
			if first == nil {
				first = wrapped
			}
			continue
		}
		ok++
	}
	_ = ok
	_ = fail
	return first
}
