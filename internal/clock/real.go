package clock

import "time"

// Real 系统时钟。
type Real struct{}

// Now 当前时间。
func (Real) Now() time.Time { return time.Now() }

// Since 经过时间。
func (Real) Since(t time.Time) time.Duration { return time.Since(t) }
