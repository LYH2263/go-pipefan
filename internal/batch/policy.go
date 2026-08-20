package batch

import "time"

// Policy 批策略。
type Policy struct {
	Size int
	Wait time.Duration
}

// DefaultPolicy 默认。
func DefaultPolicy() Policy {
	return Policy{Size: 32, Wait: 50 * time.Millisecond}
}

// Normalize 校正。
func (p Policy) Normalize() Policy {
	if p.Size < 1 {
		p.Size = 1
	}
	if p.Wait < 0 {
		p.Wait = 0
	}
	return p
}

// Ready 是否达到刷出条件。
func (p Policy) Ready(n int, idle time.Duration) bool {
	p = p.Normalize()
	if n >= p.Size {
		return true
	}
	if p.Wait > 0 && n > 0 && idle >= p.Wait {
		return true
	}
	return false
}
