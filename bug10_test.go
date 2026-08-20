package pipefan_test

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/pipefan"
)

func TestBug10_CloseFlushesBatchBeforeSinks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "batch.jsonl")
	p := pipefan.New()
	if err := p.RegisterFileSink("file", path); err != nil {
		t.Fatal(err)
	}
	if err := p.AddBatchStage("batch", 10); err != nil {
		t.Fatal(err)
	}
	if err := p.Push(pipefan.Record{Topic: "t", Payload: map[string]any{"n": 1}}); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("Close dropped batched record before flushing to sink")
	}
}
