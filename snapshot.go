package pipefan

import "example.com/pipefan/internal/record"

// Snapshot 导出管线定义。StageConfigs / Sinks 均为拷贝，调用方修改不影响内部。
func (p *Pipeline) Snapshot() Definition {
	if p == nil {
		return Definition{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.snapshotLocked()
}

func (p *Pipeline) snapshotLocked() Definition {
	stages := make([]StageConfig, len(p.stageCfgs))
	for i, c := range p.stageCfgs {
		stages[i] = StageConfig{
			Name:   c.Name,
			Kind:   c.Kind,
			Params: record.CloneStringMap(c.Params),
		}
	}
	sinks := make([]SinkConfig, len(p.sinkCfgs))
	for i, c := range p.sinkCfgs {
		sinks[i] = SinkConfig{
			Name:   c.Name,
			Kind:   c.Kind,
			Path:   c.Path,
			Params: record.CloneStringMap(c.Params),
		}
	}
	var updated = p.clk.Now()
	return Definition{
		Version:     1,
		Name:        p.name,
		Stages:      stages,
		Sinks:       sinks,
		DefaultSink: p.defaultSink,
		FailPolicy:  p.failPolicy,
		UpdatedAt:   updated,
	}
}
