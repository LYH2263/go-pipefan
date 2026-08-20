package stage

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/record"
)

// Mapper 复制字段。
type Mapper struct {
	name string
	from string
	to   string
}

// NewMapper 构造。
func NewMapper(name, from, to string) *Mapper {
	return &Mapper{name: name, from: from, to: to}
}

func (m *Mapper) Name() string { return m.name }

// Process 映射；失败用 %w 包装。
func (m *Mapper) Process(ctx context.Context, rec record.Record) (record.Record, error) {
	if err := ctx.Err(); err != nil {
		return rec, fmt.Errorf("stage %s map: %w", m.name, err)
	}
	out := record.Clone(rec)
	if err := record.CopyField(&out, m.from, m.to); err != nil {
		return rec, fmt.Errorf("stage %s map: %w", m.name, err)
	}
	return out, nil
}
