package fanout_test

import (
	"context"
	"errors"
	"testing"

	"example.com/pipefan/internal/fanout"
	"example.com/pipefan/internal/record"
)

func TestRefuseMissingDefault(t *testing.T) {
	f := fanout.New(fanout.FailFast)
	err := f.Dispatch(context.Background(), record.Record{Topic: "t"})
	if !errors.Is(err, fanout.ErrNoDefaultSink) {
		t.Fatalf("got %v", err)
	}
}
