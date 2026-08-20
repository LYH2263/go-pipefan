package sink

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"example.com/pipefan/internal/record"
)

func TestBug09_FileSinkHandleClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.jsonl")
	s, err := NewFile("f", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(context.Background(), record.Record{
		Topic:   "t",
		Payload: map[string]any{"k": "v"},
	}); err != nil {
		t.Fatal(err)
	}
	// 句柄若未关闭，Windows 上 Remove 会失败
	if err := os.Remove(path); err != nil {
		t.Fatalf("file handle still held after Write: %v", err)
	}
}
