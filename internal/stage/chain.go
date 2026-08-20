package stage

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/record"
)

// Chain 串行执行多个 Stage。
type Chain struct {
	stages []Stage
}

// NewChain 构造。
func NewChain(stages ...Stage) *Chain {
	out := make([]Stage, 0, len(stages))
	for _, s := range stages {
		if s != nil {
			out = append(out, s)
		}
	}
	return &Chain{stages: out}
}

// Len 数量。
func (c *Chain) Len() int { return len(c.stages) }

// Run 执行链；每步检查 ctx；错误 %w。
func (c *Chain) Run(ctx context.Context, rec record.Record) (record.Record, error) {
	cur := rec
	for i, st := range c.stages {
		if err := ctx.Err(); err != nil {
			return cur, fmt.Errorf("stage chain at %d: %w", i, err)
		}
		out, err := st.Process(ctx, cur)
		if err != nil {
			return cur, fmt.Errorf("stage chain %q: %w", st.Name(), err)
		}
		cur = out
	}
	return cur, nil
}

// Names 名称列表。
func (c *Chain) Names() []string {
	names := make([]string, len(c.stages))
	for i, s := range c.stages {
		names[i] = s.Name()
	}
	return names
}
