package record

import "time"

// WithCreated 若 CreatedAt 为零值则填充。
func WithCreated(r *Record, now time.Time) {
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
}

// SizeHint 粗略体积估计。
func SizeHint(r Record) int {
	n := len(r.ID) + len(r.Topic)
	for k, v := range r.Headers {
		n += len(k) + len(v)
	}
	for k, v := range r.Payload {
		n += len(k) + len(AsString(v))
	}
	return n
}
