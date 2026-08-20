package pipefan

import (
	"fmt"
	"strconv"

	"example.com/pipefan/internal/persist"
	"example.com/pipefan/internal/sink"
	"example.com/pipefan/internal/stage"
)

// ApplyDefinition 应用管线定义。
// 若持久化失败，不得留下已应用的半状态（先 persist，成功后再 apply）。
func (p *Pipeline) ApplyDefinition(def Definition) error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if err := validateDefinition(def); err != nil {
		return err
	}

	snap := toPersistSnap(def)

	// 先持久化，成功后再应用：Persist 失败时内存里的 Stage/Sink 保持旧配置，不留半应用状态。
	if p.store != nil {
		if err := p.store.Save(snap); err != nil {
			return fmt.Errorf("%w: %w", ErrPersist, err)
		}
	}
	if err := p.applyLocked(def); err != nil {
		return err
	}
	return nil
}

func (p *Pipeline) applyLocked(def Definition) error {
	stages := make([]stage.Stage, 0, len(def.Stages))
	cfgs := make([]StageConfig, 0, len(def.Stages))
	for _, sc := range def.Stages {
		st, err := buildStage(sc)
		if err != nil {
			return err
		}
		stages = append(stages, st)
		cfgs = append(cfgs, StageConfig{
			Name: sc.Name, Kind: sc.Kind,
			Params: cloneParams(sc.Params),
		})
	}

	sinks := make(map[string]sink.Sink, len(def.Sinks))
	sinkCfgs := make([]SinkConfig, 0, len(def.Sinks))
	for _, sc := range def.Sinks {
		s, err := buildSink(sc)
		if err != nil {
			return err
		}
		sinks[sc.Name] = s
		sinkCfgs = append(sinkCfgs, SinkConfig{
			Name: sc.Name, Kind: sc.Kind, Path: sc.Path,
			Params: cloneParams(sc.Params),
		})
	}

	// 关闭旧 sink
	for _, old := range p.sinks {
		if old != nil {
			_ = old.Close()
		}
	}

	p.stages = stages
	p.stageCfgs = cfgs
	p.sinks = sinks
	p.sinkCfgs = sinkCfgs
	if def.Name != "" {
		p.name = def.Name
	}
	if def.FailPolicy == Continue || def.FailPolicy == FailFast {
		p.failPolicy = def.FailPolicy
	}
	p.fan.Reset(p.failPolicyToInternal())
	for name, s := range sinks {
		p.fan.SetSink(name, s)
	}
	defSink := def.DefaultSink
	if defSink == "" && len(sinkCfgs) > 0 {
		defSink = sinkCfgs[0].Name
	}
	p.defaultSink = defSink
	p.fan.SetDefault(defSink)
	return nil
}

func validateDefinition(def Definition) error {
	if len(def.Sinks) == 0 {
		return fmt.Errorf("%w: no sinks", ErrInvalidDef)
	}
	names := map[string]struct{}{}
	for _, s := range def.Sinks {
		if s.Name == "" {
			return fmt.Errorf("%w: empty sink name", ErrInvalidDef)
		}
		if _, ok := names[s.Name]; ok {
			return ErrDuplicateName
		}
		names[s.Name] = struct{}{}
	}
	if def.DefaultSink != "" {
		if _, ok := names[def.DefaultSink]; !ok {
			return fmt.Errorf("%w: default %q", ErrUnknownSink, def.DefaultSink)
		}
	}
	seen := map[string]struct{}{}
	for _, st := range def.Stages {
		if st.Name == "" {
			return fmt.Errorf("%w: empty stage name", ErrInvalidDef)
		}
		if _, ok := seen[st.Name]; ok {
			return ErrDuplicateName
		}
		seen[st.Name] = struct{}{}
	}
	return nil
}

func buildStage(sc StageConfig) (stage.Stage, error) {
	switch sc.Kind {
	case StageFilter:
		return stage.NewFilter(sc.Name, sc.Params["field"], sc.Params["equals"]), nil
	case StageMap:
		return stage.NewMapper(sc.Name, sc.Params["from"], sc.Params["to"]), nil
	case StageBatch:
		size := 1
		if v := sc.Params["size"]; v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				size = n
			}
		}
		return stage.NewBatchMarker(sc.Name, size), nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownStage, sc.Kind)
	}
}

func buildSink(sc SinkConfig) (sink.Sink, error) {
	switch sc.Kind {
	case "memory":
		return sink.NewMemory(sc.Name), nil
	case "file":
		return sink.NewFile(sc.Name, sc.Path)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownSink, sc.Kind)
	}
}

func toPersistSnap(def Definition) persist.Snapshot {
	s := persist.Snapshot{
		Version:     def.Version,
		Name:        def.Name,
		DefaultSink: def.DefaultSink,
		FailPolicy:  string(def.FailPolicy),
		UpdatedAt:   def.UpdatedAt,
	}
	for _, st := range def.Stages {
		s.Stages = append(s.Stages, persist.StageJSON{
			Name: st.Name, Kind: string(st.Kind), Params: cloneParams(st.Params),
		})
	}
	for _, sk := range def.Sinks {
		s.Sinks = append(s.Sinks, persist.SinkJSON{
			Name: sk.Name, Kind: sk.Kind, Path: sk.Path, Params: cloneParams(sk.Params),
		})
	}
	return s
}

func cloneParams(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// LoadPersist 从持久化加载并 Apply（内部已 persist-safe）。
func (p *Pipeline) LoadPersist() error {
	if p == nil {
		return ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return err
	}
	if p.store == nil {
		return nil
	}
	snap, err := p.store.Load()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPersist, err)
	}
	if snap.Name == "" && len(snap.Sinks) == 0 {
		return nil
	}
	def := fromPersistSnap(snap)
	return p.applyLocked(def)
}

func fromPersistSnap(snap persist.Snapshot) Definition {
	def := Definition{
		Version:     snap.Version,
		Name:        snap.Name,
		DefaultSink: snap.DefaultSink,
		FailPolicy:  SinkFailPolicy(snap.FailPolicy),
		UpdatedAt:   snap.UpdatedAt,
	}
	for _, st := range snap.Stages {
		def.Stages = append(def.Stages, StageConfig{
			Name: st.Name, Kind: StageKind(st.Kind), Params: cloneParams(st.Params),
		})
	}
	for _, sk := range snap.Sinks {
		def.Sinks = append(def.Sinks, SinkConfig{
			Name: sk.Name, Kind: sk.Kind, Path: sk.Path, Params: cloneParams(sk.Params),
		})
	}
	return def
}
