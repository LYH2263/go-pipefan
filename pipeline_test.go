package pipefan_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/pipefan"
)

func TestPushDeepCopyPayload(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	if err := p.RegisterMemorySink("mem"); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"k": "v1"}
	rec := pipefan.Record{Topic: "t", Payload: payload}
	if err := p.Push(rec); err != nil {
		t.Fatal(err)
	}
	payload["k"] = "mutated"
	got, err := p.MemorySinkRecords("mem")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].Payload["k"] != "v1" {
		t.Fatalf("payload polluted: %v", got[0].Payload["k"])
	}
}

func TestSnapshotCopiesStages(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	_ = p.AddFilter("f1", "status", "ok")
	snap := p.Snapshot()
	if len(snap.Stages) != 1 {
		t.Fatal(snap.Stages)
	}
	snap.Stages[0].Name = "hacked"
	snap2 := p.Snapshot()
	if snap2.Stages[0].Name != "f1" {
		t.Fatalf("shared slice: %s", snap2.Stages[0].Name)
	}
}

func TestCloseRejectsPush(t *testing.T) {
	p := pipefan.New()
	_ = p.RegisterMemorySink("mem")
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	err := p.Push(pipefan.Record{Topic: "t", Payload: map[string]any{"a": 1}})
	if !errors.Is(err, pipefan.ErrClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestPushContextCancel(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	_ = p.AddMap("m1", "a", "b")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := p.PushContext(ctx, pipefan.Record{Topic: "t", Payload: map[string]any{"a": "1"}})
	if err == nil {
		t.Fatal("expected cancel error")
	}
}

func TestFilterDrop(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	_ = p.AddFilter("f", "status", "ok")
	if err := p.Push(pipefan.Record{Topic: "t", Payload: map[string]any{"status": "bad"}}); err != nil {
		t.Fatal(err)
	}
	got, _ := p.MemorySinkRecords("mem")
	if len(got) != 0 {
		t.Fatalf("expected drop, got %d", len(got))
	}
	if err := p.Push(pipefan.Record{Topic: "t", Payload: map[string]any{"status": "ok"}}); err != nil {
		t.Fatal(err)
	}
	got, _ = p.MemorySinkRecords("mem")
	if len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
}

func TestApplyPersistFailureNoHalfState(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// parent is a file → MkdirAll/Save 必须失败
	bad := filepath.Join(blocker, "def.json")
	p := pipefan.New(pipefan.WithPersistPath(bad))
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	_ = p.AddFilter("keep", "x", "1")
	before := p.Snapshot()
	def := pipefan.Definition{
		Name:        "new",
		Sinks:       []pipefan.SinkConfig{{Name: "mem2", Kind: "memory"}},
		DefaultSink: "mem2",
		FailPolicy:  pipefan.FailFast,
		Stages:      []pipefan.StageConfig{{Name: "f2", Kind: pipefan.StageFilter, Params: map[string]string{"field": "y", "equals": "2"}}},
		UpdatedAt:   time.Now(),
	}
	err := p.ApplyDefinition(def)
	if err == nil {
		t.Fatal("expected persist error")
	}
	after := p.Snapshot()
	if after.Name != before.Name || len(after.Stages) != len(before.Stages) {
		t.Fatalf("half-applied: before=%+v after=%+v", before, after)
	}
}
