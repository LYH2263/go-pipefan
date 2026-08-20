package pipefan_test

import (
	"testing"
	"time"

	"example.com/pipefan"
	"example.com/pipefan/internal/persist"
)

func TestBug06_PersistFailureDoesNotApply(t *testing.T) {
	store := persist.NewMemoryStore()
	p := pipefan.New(pipefan.WithStore(store))
	defer p.Close()
	_ = p.RegisterMemorySink("mem")
	_ = p.AddFilter("keep", "x", "1")
	before := p.Snapshot()
	store.SetFail(true)
	def := pipefan.Definition{
		Name:        "new-pipe",
		Sinks:       []pipefan.SinkConfig{{Name: "mem2", Kind: "memory"}},
		DefaultSink: "mem2",
		FailPolicy:  pipefan.FailFast,
		Stages: []pipefan.StageConfig{{
			Name: "f2", Kind: pipefan.StageFilter,
			Params: map[string]string{"field": "y", "equals": "2"},
		}},
		UpdatedAt: time.Now(),
	}
	err := p.ApplyDefinition(def)
	if err == nil {
		t.Fatal("expected persist failure")
	}
	after := p.Snapshot()
	if after.Name != before.Name {
		t.Fatalf("name applied despite persist fail: %q -> %q", before.Name, after.Name)
	}
	if len(after.Stages) != len(before.Stages) || after.Stages[0].Name != "keep" {
		t.Fatalf("stages half-applied: %+v", after.Stages)
	}
}
