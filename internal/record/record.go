package record

import "time"

// Record 内部记录。
type Record struct {
	ID        string
	Topic     string
	Payload   map[string]any
	Headers   map[string]string
	CreatedAt time.Time
}

// FieldString 读取字符串字段。
func (r Record) FieldString(key string) (string, bool) {
	if r.Payload == nil {
		return "", false
	}
	v, ok := r.Payload[key]
	if !ok {
		return "", false
	}
	switch t := v.(type) {
	case string:
		return t, true
	case []byte:
		return string(t), true
	default:
		return "", false
	}
}
