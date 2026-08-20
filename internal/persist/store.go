package persist

import "time"

// StageJSON 持久化 Stage。
type StageJSON struct {
	Name   string            `json:"name"`
	Kind   string            `json:"kind"`
	Params map[string]string `json:"params,omitempty"`
}

// SinkJSON 持久化 Sink。
type SinkJSON struct {
	Name   string            `json:"name"`
	Kind   string            `json:"kind"`
	Path   string            `json:"path,omitempty"`
	Params map[string]string `json:"params,omitempty"`
}

// Snapshot 管线定义快照。
type Snapshot struct {
	Version     int         `json:"version"`
	Name        string      `json:"name"`
	Stages      []StageJSON `json:"stages"`
	Sinks       []SinkJSON  `json:"sinks"`
	DefaultSink string      `json:"default_sink"`
	FailPolicy  string      `json:"fail_policy"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Store 持久化接口。
type Store interface {
	Save(snap Snapshot) error
	Load() (Snapshot, error)
}
