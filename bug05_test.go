package pipefan_test

import (
	"context"
	"errors"
	"testing"

	"example.com/pipefan"
)

var errStageSentinel = errors.New("pipefan-test: stage sentinel")

func TestBug05_StageErrorWrapsSentinel(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	if err := p.AddFuncStage("boom", func(ctx context.Context, rec pipefan.Record) (pipefan.Record, error) {
		return rec, errStageSentinel
	}); err != nil {
		t.Fatal(err)
	}
	err := p.Push(pipefan.Record{Topic: "t", Payload: map[string]any{"a": 1}})
	if err == nil {
		t.Fatal("expected stage error")
	}
	if !errors.Is(err, pipefan.ErrStageFailed) {
		t.Fatalf("want ErrStageFailed, got %v", err)
	}
	if !errors.Is(err, errStageSentinel) {
		t.Fatalf("want sentinel via %%w chain, got %v", err)
	}
}
