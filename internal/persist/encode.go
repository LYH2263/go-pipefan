package persist

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Encode 序列化快照。
func Encode(snap Snapshot) ([]byte, error) {
	if snap.Version == 0 {
		snap.Version = 1
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(snap); err != nil {
		return nil, fmt.Errorf("persist encode: %w", err)
	}
	return buf.Bytes(), nil
}

// Decode 反序列化。
func Decode(data []byte) (Snapshot, error) {
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return Snapshot{}, fmt.Errorf("persist decode: %w", err)
	}
	return snap, nil
}

// ValidateSnap 基本校验。
func ValidateSnap(snap Snapshot) error {
	if len(snap.Sinks) == 0 {
		return fmt.Errorf("persist: no sinks")
	}
	names := map[string]struct{}{}
	for _, s := range snap.Sinks {
		if s.Name == "" {
			return fmt.Errorf("persist: empty sink name")
		}
		if _, ok := names[s.Name]; ok {
			return fmt.Errorf("persist: duplicate sink %q", s.Name)
		}
		names[s.Name] = struct{}{}
	}
	if snap.DefaultSink != "" {
		if _, ok := names[snap.DefaultSink]; !ok {
			return fmt.Errorf("persist: unknown default sink %q", snap.DefaultSink)
		}
	}
	return nil
}
