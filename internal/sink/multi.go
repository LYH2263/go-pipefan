package sink

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/record"
)

// Multi 顺序写多个 Sink。
type Multi struct {
	name  string
	sinks []Sink
	cont  bool
}

// NewMulti 构造。
func NewMulti(name string, cont bool, sinks ...Sink) *Multi {
	out := make([]Sink, 0, len(sinks))
	for _, s := range sinks {
		if s != nil {
			out = append(out, s)
		}
	}
	return &Multi{name: name, sinks: out, cont: cont}
}

func (m *Multi) Name() string { return m.name }

func (m *Multi) Write(ctx context.Context, rec record.Record) error {
	var first error
	for _, s := range m.sinks {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.Write(ctx, rec); err != nil {
			wrapped := fmt.Errorf("multi %s -> %s: %w", m.name, s.Name(), err)
			if !m.cont {
				return wrapped
			}
			if first == nil {
				first = wrapped
			}
		}
	}
	return first
}

func (m *Multi) Close() error {
	var first error
	for _, s := range m.sinks {
		if err := s.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
