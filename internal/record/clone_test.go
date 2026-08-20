package record_test

import (
	"testing"

	"example.com/pipefan/internal/record"
)

func TestClonePayloadIndependent(t *testing.T) {
	src := map[string]any{"a": "1", "nest": map[string]any{"b": 2}}
	dst := record.ClonePayload(src)
	src["a"] = "x"
	src["nest"].(map[string]any)["b"] = 9
	if dst["a"] != "1" {
		t.Fatal(dst["a"])
	}
	if dst["nest"].(map[string]any)["b"] != 2 {
		t.Fatal(dst["nest"])
	}
}
