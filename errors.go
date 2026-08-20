package pipefan

import "errors"

var (
	ErrClosed         = errors.New("pipefan: closed")
	ErrNilPipeline    = errors.New("pipefan: nil pipeline")
	ErrEmptyTopic     = errors.New("pipefan: empty topic")
	ErrNilRecord      = errors.New("pipefan: nil record")
	ErrNoDefaultSink  = errors.New("pipefan: default sink missing")
	ErrUnknownStage   = errors.New("pipefan: unknown stage")
	ErrUnknownSink    = errors.New("pipefan: unknown sink")
	ErrStageFailed    = errors.New("pipefan: stage failed")
	ErrSinkFailed     = errors.New("pipefan: sink failed")
	ErrPersist        = errors.New("pipefan: persist failed")
	ErrCanceled       = errors.New("pipefan: canceled")
	ErrInvalidDef     = errors.New("pipefan: invalid definition")
	ErrDuplicateName  = errors.New("pipefan: duplicate name")
	ErrBatchFlush     = errors.New("pipefan: batch flush failed")
	ErrFiltered       = errors.New("pipefan: filtered out")
)
