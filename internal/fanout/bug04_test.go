package fanout

import (
	"context"
	"errors"
	"testing"

	"example.com/pipefan/internal/record"
)

func TestBug04_NilDefaultSinkNoPanic(t *testing.T) {
	f := New(FailFast)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Dispatch without default panicked: %v", r)
		}
	}()
	err := f.Dispatch(context.Background(), record.Record{Topic: "t", Payload: map[string]any{"x": 1}})
	if !errors.Is(err, ErrNoDefaultSink) {
		t.Fatalf("want ErrNoDefaultSink, got %v", err)
	}
}
