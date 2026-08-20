package batch

import (
	"context"
	"time"
)

// Sleep 等待 d，或在 ctx 取消时立即返回。
// 批等待/重试必须 select 在 ctx.Done() 上，不可盲目 time.Sleep。
func Sleep(ctx context.Context, d time.Duration) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// WaitUntil 等到 deadline 或取消。
func WaitUntil(ctx context.Context, deadline time.Time) error {
	if ctx == nil {
		ctx = context.Background()
	}
	d := time.Until(deadline)
	return Sleep(ctx, d)
}

// RetryBackoff 带 ctx 的退避重试辅助。
func RetryBackoff(ctx context.Context, attempt int, base, cap time.Duration) error {
	if attempt < 1 {
		attempt = 1
	}
	d := base
	for i := 1; i < attempt; i++ {
		d *= 2
		if d > cap {
			d = cap
			break
		}
	}
	return Sleep(ctx, d)
}
