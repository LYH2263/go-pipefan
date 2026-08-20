package record

import (
	"encoding/json"
	"fmt"
)

// MarshalJSON 序列化记录。
func MarshalJSON(r Record) ([]byte, error) {
	type alias Record
	return json.Marshal(alias(r))
}

// UnmarshalJSON 反序列化。
func UnmarshalJSON(data []byte) (Record, error) {
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return Record{}, fmt.Errorf("record json: %w", err)
	}
	return r, nil
}

// PayloadKeys 返回排序前的键列表。
func PayloadKeys(r Record) []string {
	if r.Payload == nil {
		return nil
	}
	keys := make([]string, 0, len(r.Payload))
	for k := range r.Payload {
		keys = append(keys, k)
	}
	return keys
}
