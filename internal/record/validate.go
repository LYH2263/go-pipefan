package record

import "fmt"

// Validate 基本校验。
func Validate(r Record) error {
	if r.Topic == "" {
		return fmt.Errorf("record: empty topic")
	}
	if len(r.Topic) > 256 {
		return fmt.Errorf("record: topic too long")
	}
	if r.Payload != nil && len(r.Payload) > 4096 {
		return fmt.Errorf("record: too many payload fields")
	}
	return nil
}

// EnsureID 若无 ID 则用 fallback。
func EnsureID(r *Record, fallback string) {
	if r.ID == "" {
		r.ID = fallback
	}
}
