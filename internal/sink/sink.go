package sink

import (
	"context"

	"example.com/pipefan/internal/record"
)

// Sink 写出目标。
type Sink interface {
	Name() string
	Write(ctx context.Context, rec record.Record) error
	Close() error
}
