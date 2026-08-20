package batch_test

import (
	"context"
	"testing"
	"time"

	"example.com/pipefan/internal/batch"
)

func TestSleepHonorsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := batch.Sleep(ctx, time.Second)
	if err == nil {
		t.Fatal("expected error")
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatal("did not return quickly")
	}
}
