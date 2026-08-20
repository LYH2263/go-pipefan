package pipefan_test

import (
	"testing"

	"example.com/pipefan"
)

func TestBug02_SnapshotStageConfigSliceAlias(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	if err := p.AddFilter("status_ok", "status", "ok"); err != nil {
		t.Fatal(err)
	}
	snap := p.Snapshot()
	if len(snap.Stages) != 1 {
		t.Fatalf("stages=%d", len(snap.Stages))
	}
	snap.Stages[0].Name = "hacked"
	if snap.Stages[0].Params != nil {
		snap.Stages[0].Params["equals"] = "hacked"
	}
	again := p.Snapshot()
	if again.Stages[0].Name != "status_ok" {
		t.Fatalf("stage config slice aliased into pipeline: %q", again.Stages[0].Name)
	}
	if again.Stages[0].Params["equals"] != "ok" {
		t.Fatalf("params map aliased: %v", again.Stages[0].Params)
	}
}
