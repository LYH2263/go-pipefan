package batch

import (
	"context"
	"time"
)

// Sleep 等待 d，或在 ctx 取消时立即返回。
// 批等待/重试必须 select 在 ctx.Done() 上，不可盲目 time.Sleep。
// 用 NewTimer 而非 time.After：取消时及时 Stop 回收定时器，避免泄漏。
func Sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WaitUntil 等到 deadline 或取消。
func WaitUntil(ctx context.Context, deadline time.Time) error {
	d := time.Until(deadline)
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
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
