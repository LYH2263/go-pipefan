package record

import (
	"fmt"
	"strconv"
)

// SetField 设置字段（写前确保 Payload 非 nil）。
func SetField(r *Record, key string, val any) {
	if r.Payload == nil {
		r.Payload = make(map[string]any)
	}
	r.Payload[key] = val
}

// CopyField 将 from 字段复制到 to。
func CopyField(r *Record, from, to string) error {
	if from == "" || to == "" {
		return fmt.Errorf("record: empty field name")
	}
	if r.Payload == nil {
		return fmt.Errorf("record: nil payload")
	}
	v, ok := r.Payload[from]
	if !ok {
		return fmt.Errorf("record: missing field %q", from)
	}
	r.Payload[to] = cloneValue(v)
	return nil
}

// AsString 将任意值转为字符串。
func AsString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	case nil:
		return ""
	default:
		return fmt.Sprint(t)
	}
}

// HasHeader 检查头。
func HasHeader(r Record, key string) bool {
	if r.Headers == nil {
		return false
	}
	_, ok := r.Headers[key]
	return ok
}

// SetHeader 设置头。
func SetHeader(r *Record, key, val string) {
	if r.Headers == nil {
		r.Headers = make(map[string]string)
	}
	r.Headers[key] = val
}
