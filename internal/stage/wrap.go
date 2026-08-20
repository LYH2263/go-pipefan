package stage

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/record"
)

// Named 包装已有 ProcessFunc。
type ProcessFunc func(ctx context.Context, rec record.Record) (record.Record, error)

// FuncStage 函数型 Stage。
type FuncStage struct {
	name string
	fn   ProcessFunc
}

// NewFunc 构造。
func NewFunc(name string, fn ProcessFunc) *FuncStage {
	return &FuncStage{name: name, fn: fn}
}

func (f *FuncStage) Name() string { return f.name }

func (f *FuncStage) Process(ctx context.Context, rec record.Record) (record.Record, error) {
	if f.fn == nil {
		return rec, fmt.Errorf("stage %s: %w", f.name, fmt.Errorf("nil func"))
	}
	out, err := f.fn(ctx, rec)
	if err != nil {
		// BUG: %v 无法 errors.Is 到 sentinel
		return rec, fmt.Errorf("stage %s: %v", f.name, err)
	}
	return out, nil
}
