package pipefan

import "time"

// SinkFailPolicy Sink 写失败时的扇出策略。
type SinkFailPolicy string

const (
	FailFast SinkFailPolicy = "fail_fast"
	Continue SinkFailPolicy = "continue"
)

// StageKind Stage 类型。
type StageKind string

const (
	StageFilter StageKind = "filter"
	StageMap    StageKind = "map"
	StageBatch  StageKind = "batch"
)

// Record 对外可见的记录视图（载荷已拷贝）。
type Record struct {
	ID        string
	Topic     string
	Payload   map[string]any
	Headers   map[string]string
	CreatedAt time.Time
}

// StageConfig 管线中一个 Stage 的配置快照。
type StageConfig struct {
	Name   string
	Kind   StageKind
	Params map[string]string
}

// SinkConfig Sink 配置快照。
type SinkConfig struct {
	Name   string
	Kind   string // memory | file
	Path   string
	Params map[string]string
}

// Definition 管线定义快照（可持久化）。
type Definition struct {
	Version     int
	Name        string
	Stages      []StageConfig
	Sinks       []SinkConfig
	DefaultSink string
	FailPolicy  SinkFailPolicy
	UpdatedAt   time.Time
}

// PushResult 单次推送结果摘要。
type PushResult struct {
	RecordID   string
	StagesRun  int
	SinkOK     int
	SinkFail   int
	Dropped    bool
	Duration   time.Duration
	Err        string
	FinishedAt time.Time
}

// Stats 运行统计。
type Stats struct {
	Pushed    uint64
	Dropped   uint64
	FanOK     uint64
	FanFail   uint64
	Stages    int
	Sinks     int
	Closed    bool
	LastTopic string
	LastPush  time.Time
}
