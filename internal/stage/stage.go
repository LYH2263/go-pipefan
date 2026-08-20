package stage

import (
	"context"

	"example.com/pipefan/internal/record"
)

// Stage 处理单元。
type Stage interface {
	Name() string
	Process(ctx context.Context, rec record.Record) (record.Record, error)
}

// ErrDrop 表示记录被过滤丢弃（非故障）。
var ErrDrop = errDrop{}

type errDrop struct{}

func (errDrop) Error() string { return "stage: drop" }
