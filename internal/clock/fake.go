package clock

import (
	"sync"
	"time"
)

// Fake 可推进时钟。
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake 构造。
func NewFake(start time.Time) *Fake {
	return &Fake{now: start}
}

// Now 当前。
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Since 经过。
func (f *Fake) Since(t time.Time) time.Duration {
	return f.Now().Sub(t)
}

// Advance 推进。
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// Set 设定。
func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t
}
