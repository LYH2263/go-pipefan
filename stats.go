package pipefan

import (
	"example.com/pipefan/internal/record"
	"example.com/pipefan/internal/sink"
)

// Stats 返回运行统计快照。
func (p *Pipeline) Stats() Stats {
	if p == nil {
		return Stats{Closed: true}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return Stats{
		Pushed:    p.pushed,
		Dropped:   p.dropped,
		FanOK:     p.fanOK,
		FanFail:   p.fanFail,
		Stages:    len(p.stages),
		Sinks:     len(p.sinks),
		Closed:    p.closed,
		LastTopic: p.lastTopic,
		LastPush:  p.lastPush,
	}
}

// MemorySinkRecords 读取内存 Sink 中的记录（载荷已拷贝）。
func (p *Pipeline) MemorySinkRecords(name string) ([]Record, error) {
	if p == nil {
		return nil, ErrNilPipeline
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.checkOpenLocked(); err != nil {
		return nil, err
	}
	s, ok := p.sinks[name]
	if !ok {
		return nil, ErrUnknownSink
	}
	ms, ok := s.(*sink.Memory)
	if !ok {
		return nil, ErrUnknownSink
	}
	raw := ms.All()
	out := make([]Record, 0, len(raw))
	for _, r := range raw {
		out = append(out, Record{
			ID: r.ID, Topic: r.Topic,
			Payload: record.ClonePayload(r.Payload),
			Headers: record.CloneStringMap(r.Headers),
			CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}
