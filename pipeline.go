package pipefan

import (
	"sync"
	"time"

	"example.com/pipefan/internal/batch"
	"example.com/pipefan/internal/clock"
	"example.com/pipefan/internal/fanout"
	"example.com/pipefan/internal/persist"
	"example.com/pipefan/internal/sink"
	"example.com/pipefan/internal/stage"
)

const (
	defaultBatchSize = 32
	defaultBatchWait = 50 * time.Millisecond
	defaultName      = "default"
)

// Pipeline 流式管道门面。零值不可用，须经 New 构造。
type Pipeline struct {
	mu sync.Mutex

	closed bool
	clk    clock.Clock
	name   string

	stages      []stage.Stage
	stageCfgs   []StageConfig
	sinks       map[string]sink.Sink
	sinkCfgs    []SinkConfig
	defaultSink string
	failPolicy  SinkFailPolicy

	fan     *fanout.Fanout
	batcher *batch.Buffer
	store   persist.Store

	persistPath string
	batchSize   int
	batchWait   time.Duration

	pushed    uint64
	dropped   uint64
	fanOK     uint64
	fanFail   uint64
	lastTopic string
	lastPush  time.Time
}

// New 构造 Pipeline。
func New(opts ...Option) *Pipeline {
	p := &Pipeline{
		clk:        clock.Real{},
		name:       defaultName,
		sinks:      make(map[string]sink.Sink),
		failPolicy: FailFast,
		batchSize:  defaultBatchSize,
		batchWait:  defaultBatchWait,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	if p.clk == nil {
		p.clk = clock.Real{}
	}
	if p.batchSize < 1 {
		p.batchSize = 1
	}
	p.batcher = batch.NewBuffer(p.batchSize, p.batchWait, p.clk)
	p.fan = fanout.New(p.failPolicyToInternal())
	if p.store == nil {
		if p.persistPath != "" {
			p.store = persist.NewFileStore(p.persistPath)
		} else {
			p.store = persist.NewMemoryStore()
		}
	}
	return p
}

func (p *Pipeline) failPolicyToInternal() fanout.FailPolicy {
	if p.failPolicy == Continue {
		return fanout.Continue
	}
	return fanout.FailFast
}

func (p *Pipeline) checkOpenLocked() error {
	if p == nil {
		return ErrNilPipeline
	}
	if p.closed {
		return ErrClosed
	}
	return nil
}
