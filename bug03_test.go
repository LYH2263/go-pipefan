package pipefan_test

import (
	"errors"
	"testing"

	"example.com/pipefan"
)

func TestBug03_PushAfterCloseNoPanic(t *testing.T) {
	p := pipefan.New()
	_ = p.RegisterMemorySink("mem")
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Push panicked after Close: %v", r)
		}
	}()
	err := p.Push(pipefan.Record{Topic: "t", Payload: map[string]any{"a": 1}})
	if !errors.Is(err, pipefan.ErrClosed) {
		t.Fatalf("want ErrClosed, got %v", err)
	}
}
