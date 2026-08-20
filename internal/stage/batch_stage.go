package stage

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/record"
)

// BatchMarker 标记性批 Stage：透传记录，容量信息供上层批缓冲使用。
type BatchMarker struct {
	name string
	size int
}

// NewBatchMarker 构造。
func NewBatchMarker(name string, size int) *BatchMarker {
	if size < 1 {
		size = 1
	}
	return &BatchMarker{name: name, size: size}
}

func (b *BatchMarker) Name() string { return b.name }

// Size 批大小。
func (b *BatchMarker) Size() int { return b.size }

// Process 透传。
func (b *BatchMarker) Process(ctx context.Context, rec record.Record) (record.Record, error) {
	if err := ctx.Err(); err != nil {
		return rec, fmt.Errorf("stage %s batch: %w", b.name, err)
	}
	return rec, nil
}
