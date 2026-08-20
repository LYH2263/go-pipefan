package batch

import (
	"context"
	"testing"
	"time"
)

func TestBug08_BatchSleepHonorsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := Sleep(ctx, 2*time.Second)
	if err == nil {
		t.Fatal("Sleep ignored canceled ctx")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("Sleep blocked too long: %v", time.Since(start))
	}
}
