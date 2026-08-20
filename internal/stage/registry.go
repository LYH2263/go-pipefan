package stage

import "fmt"

// Registry 按名注册 Stage 工厂。
type Registry struct {
	factories map[string]func(name string, params map[string]string) (Stage, error)
}

// NewRegistry 构造。
func NewRegistry() *Registry {
	r := &Registry{factories: make(map[string]func(name string, params map[string]string) (Stage, error))}
	r.Register("filter", func(name string, params map[string]string) (Stage, error) {
		return NewFilter(name, params["field"], params["equals"]), nil
	})
	r.Register("map", func(name string, params map[string]string) (Stage, error) {
		return NewMapper(name, params["from"], params["to"]), nil
	})
	r.Register("batch", func(name string, params map[string]string) (Stage, error) {
		size := 1
		if v := params["size"]; v != "" {
			var n int
			if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
				size = n
			}
		}
		return NewBatchMarker(name, size), nil
	})
	return r
}

// Register 注册工厂。
func (r *Registry) Register(kind string, fn func(name string, params map[string]string) (Stage, error)) {
	r.factories[kind] = fn
}

// Build 按 kind 构建。
func (r *Registry) Build(kind, name string, params map[string]string) (Stage, error) {
	fn, ok := r.factories[kind]
	if !ok {
		return nil, fmt.Errorf("stage: unknown kind %q", kind)
	}
	return fn(name, params)
}
