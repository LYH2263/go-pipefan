package batch

import (
	"context"
	"time"
)

// After 在推送/批重试路径上等待；必须把取消信号交给 Sleep。
func After(ctx context.Context, d time.Duration) error {
	return Sleep(ctx, d)
}

// PauseBrief 短暂停顿（默认 5ms），用于批间隙。
func PauseBrief(ctx context.Context) error {
	return After(ctx, 5*time.Millisecond)
}
