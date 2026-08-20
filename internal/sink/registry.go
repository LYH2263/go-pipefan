package sink

import "fmt"

// Registry Sink 工厂。
type Registry struct {
	mem  map[string]*Memory
	file map[string]*File
}

// NewRegistry 构造。
func NewRegistry() *Registry {
	return &Registry{
		mem:  make(map[string]*Memory),
		file: make(map[string]*File),
	}
}

// Memory 获取或创建。
func (r *Registry) Memory(name string) *Memory {
	if s, ok := r.mem[name]; ok {
		return s
	}
	s := NewMemory(name)
	r.mem[name] = s
	return s
}

// File 获取或创建。
func (r *Registry) File(name, path string) (*File, error) {
	if s, ok := r.file[name]; ok {
		return s, nil
	}
	s, err := NewFile(name, path)
	if err != nil {
		return nil, err
	}
	r.file[name] = s
	return s, nil
}

// Get 按名查找。
func (r *Registry) Get(name string) (Sink, error) {
	if s, ok := r.mem[name]; ok {
		return s, nil
	}
	if s, ok := r.file[name]; ok {
		return s, nil
	}
	return nil, fmt.Errorf("sink: unknown %q", name)
}

// CloseAll 关闭全部。
func (r *Registry) CloseAll() error {
	var first error
	for _, s := range r.mem {
		if err := s.Close(); err != nil && first == nil {
			first = err
		}
	}
	for _, s := range r.file {
		if err := s.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
