package stage

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/record"
)

// Filter 字段等于指定值才放行。
type Filter struct {
	name   string
	field  string
	equals string
}

// NewFilter 构造。
func NewFilter(name, field, equals string) *Filter {
	return &Filter{name: name, field: field, equals: equals}
}

func (f *Filter) Name() string { return f.name }

// Process 过滤；不匹配返回 ErrDrop。错误用 %w 包装。
func (f *Filter) Process(ctx context.Context, rec record.Record) (record.Record, error) {
	if err := ctx.Err(); err != nil {
		return rec, fmt.Errorf("stage %s filter: %w", f.name, err)
	}
	if f.field == "" {
		return rec, fmt.Errorf("stage %s filter: %w", f.name, fmt.Errorf("empty field"))
	}
	got, ok := rec.FieldString(f.field)
	if !ok || got != f.equals {
		return rec, ErrDrop
	}
	return rec, nil
}
