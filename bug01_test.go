package pipefan_test

import (
	"testing"

	"example.com/pipefan"
)

func TestBug01_PushPayloadSliceAlias(t *testing.T) {
	p := pipefan.New()
	defer p.Close()
	if err := p.RegisterMemorySink("mem"); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"k": "v1"}
	if err := p.Push(pipefan.Record{Topic: "events", Payload: payload}); err != nil {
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
		t.Fatalf("in-flight payload polluted by caller: %v", got[0].Payload["k"])
	}
}
