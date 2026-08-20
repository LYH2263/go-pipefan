package record

// ClonePayload 深拷贝 Payload map（一层值复制；嵌套 map/slice 递归）。
func ClonePayload(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = cloneValue(v)
	}
	return dst
}

// CloneStringMap 拷贝 string map。
func CloneStringMap(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// Clone 深拷贝整条记录。
func Clone(r Record) Record {
	return Record{
		ID:        r.ID,
		Topic:     r.Topic,
		Payload:   ClonePayload(r.Payload),
		Headers:   CloneStringMap(r.Headers),
		CreatedAt: r.CreatedAt,
	}
}

func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return ClonePayload(t)
	case map[string]string:
		return CloneStringMap(t)
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = cloneValue(t[i])
		}
		return out
	case []string:
		out := make([]string, len(t))
		copy(out, t)
		return out
	case []byte:
		out := make([]byte, len(t))
		copy(out, t)
		return out
	default:
		return v
	}
}
