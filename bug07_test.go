package pipefan_test

import (
	"context"
	"testing"

	"example.com/pipefan"
)

func TestBug07_PushContextHonorsCancel(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	_ = p.AddFilter("status_ok", "status", "ok")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := p.PushContext(ctx, pipefan.Record{
		Topic:   "t",
		Payload: map[string]any{"status": "ok"},
	})
	if err == nil {
		t.Fatal("PushContext ignored canceled context")
	}
}
