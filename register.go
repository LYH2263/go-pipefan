package pipefan

import (
	"context"
	"fmt"

	"example.com/pipefan/internal/batch"
	"example.com/pipefan/internal/record"
	"example.com/pipefan/internal/sink"
	"example.com/pipefan/internal/stage"
)

// StageFunc 自定义 Stage 处理函数（扩展与测试注入用）。
type StageFunc func(ctx context.Context, rec Record) (Record, error)

// AddFilter 追加过滤 Stage：Params["field"] 必须等于 Params["equals"] 才放行。
func (p *Pipeline) AddFilter(name string, field, equals string) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("%w: empty stage name", ErrInvalidDef)
	}
	for _, c := range p.stageCfgs {
		if c.Name == name {
			return ErrDuplicateName
		}
	}
	st := stage.NewFilter(name, field, equals)
	p.stages = append(p.stages, st)
	p.stageCfgs = append(p.stageCfgs, StageConfig{
		Name: name, Kind: StageFilter,
		Params: map[string]string{"field": field, "equals": equals},
	})
	return nil
}

// AddMap 追加映射 Stage：把 Params["from"] 字段复制到 Params["to"]。
func (p *Pipeline) AddMap(name, from, to string) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("%w: empty stage name", ErrInvalidDef)
	}
	for _, c := range p.stageCfgs {
		if c.Name == name {
			return ErrDuplicateName
		}
	}
	st := stage.NewMapper(name, from, to)
	p.stages = append(p.stages, st)
	p.stageCfgs = append(p.stageCfgs, StageConfig{
		Name: name, Kind: StageMap,
		Params: map[string]string{"from": from, "to": to},
	})
	return nil
}

// AddBatchStage 追加批处理 Stage（标记性；实际缓冲在 Pipeline.batcher）。
func (p *Pipeline) AddBatchStage(name string, size int) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("%w: empty stage name", ErrInvalidDef)
	}
	for _, c := range p.stageCfgs {
		if c.Name == name {
			return ErrDuplicateName
		}
	}
	if size < 1 {
		size = p.batchSize
	}
	st := stage.NewBatchMarker(name, size)
	p.stages = append(p.stages, st)
	p.stageCfgs = append(p.stageCfgs, StageConfig{
		Name: name, Kind: StageBatch,
		Params: map[string]string{"size": fmt.Sprintf("%d", size)},
	})
	if size > 0 {
		p.batchSize = size
	}
	p.batcher = batch.NewBuffer(p.batchSize, p.batchWait, p.clk)
	p.batcher.SetHold(true)
	return nil
}

// AddFuncStage 追加函数型 Stage（错误必须经 Stage 包装后由 Push 再 %w 挂到 ErrStageFailed）。
func (p *Pipeline) AddFuncStage(name string, fn StageFunc) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("%w: empty stage name", ErrInvalidDef)
	}
	if fn == nil {
		return fmt.Errorf("%w: nil stage func", ErrInvalidDef)
	}
	for _, c := range p.stageCfgs {
		if c.Name == name {
			return ErrDuplicateName
		}
	}
	st := stage.NewFunc(name, func(ctx context.Context, r record.Record) (record.Record, error) {
		out, err := fn(ctx, fromInternalRecord(r))
		if err != nil {
			return r, err
		}
		return toInternalRecord(out), nil
	})
	p.stages = append(p.stages, st)
	p.stageCfgs = append(p.stageCfgs, StageConfig{
		Name: name, Kind: StageKind("func"),
		Params: map[string]string{},
	})
	return nil
}

// RegisterMemorySink 注册内存 Sink。
func (p *Pipeline) RegisterMemorySink(name string) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("%w: empty sink name", ErrInvalidDef)
	}
	if _, ok := p.sinks[name]; ok {
		return ErrDuplicateName
	}
	s := sink.NewMemory(name)
	p.sinks[name] = s
	p.sinkCfgs = append(p.sinkCfgs, SinkConfig{Name: name, Kind: "memory"})
	p.fan.SetSink(name, s)
	// 首个内存 Sink 自动设为默认，与 fanout 的 defName 保持一致。
	if p.defaultSink == "" {
		p.defaultSink = name
		p.fan.SetDefault(name)
	}
	return nil
}

// RegisterFileSink 注册文件 Sink。
func (p *Pipeline) RegisterFileSink(name, path string) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if name == "" || path == "" {
		return fmt.Errorf("%w: empty sink name or path", ErrInvalidDef)
	}
	if _, ok := p.sinks[name]; ok {
		return ErrDuplicateName
	}
	s, err := sink.NewFile(name, path)
	if err != nil {
		return err
	}
	p.sinks[name] = s
	p.sinkCfgs = append(p.sinkCfgs, SinkConfig{Name: name, Kind: "file", Path: path})
	p.fan.SetSink(name, s)
	if p.defaultSink == "" {
		p.defaultSink = name
		p.fan.SetDefault(name)
	}
	return nil
}

// SetDefaultSink 设置默认 Sink。
func (p *Pipeline) SetDefaultSink(name string) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if _, ok := p.sinks[name]; !ok {
		return ErrUnknownSink
	}
	p.defaultSink = name
	p.fan.SetDefault(name)
	return nil
}
