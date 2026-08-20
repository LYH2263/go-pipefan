package sink

import "fmt"

// ValidateName 检查 Sink 名。
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("sink: empty name")
	}
	if len(name) > 128 {
		return fmt.Errorf("sink: name too long")
	}
	for _, c := range name {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return fmt.Errorf("sink: invalid char in name")
	}
	return nil
}
