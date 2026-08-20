package persist

import "sync"

// MemoryStore 内存存储。
type MemoryStore struct {
	mu   sync.Mutex
	snap Snapshot
	fail bool // 测试可设为强制失败
}

// NewMemoryStore 构造。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

// SetFail 强制 Save 失败（测试）。
// 注意：Apply 侧须先 Save 成功再改内存，否则 SetFail 场景会半应用。
func (m *MemoryStore) SetFail(v bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail = v
}

// Save 保存。
func (m *MemoryStore) Save(snap Snapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errForced{}
	}
	m.snap = cloneSnap(snap)
	return nil
}

// Load 加载。
func (m *MemoryStore) Load() (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return cloneSnap(m.snap), nil
}

type errForced struct{}

func (errForced) Error() string { return "persist: forced failure" }

func cloneSnap(s Snapshot) Snapshot {
	out := s
	out.Stages = append([]StageJSON(nil), s.Stages...)
	for i := range out.Stages {
		if s.Stages[i].Params != nil {
			out.Stages[i].Params = map[string]string{}
			for k, v := range s.Stages[i].Params {
				out.Stages[i].Params[k] = v
			}
		}
	}
	out.Sinks = append([]SinkJSON(nil), s.Sinks...)
	for i := range out.Sinks {
		if s.Sinks[i].Params != nil {
			out.Sinks[i].Params = map[string]string{}
			for k, v := range s.Sinks[i].Params {
				out.Sinks[i].Params[k] = v
			}
		}
	}
	return out
}

var _ Store = (*MemoryStore)(nil)
