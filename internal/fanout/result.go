package fanout

import "time"

// Result 单次扇出结果。
type Result struct {
	OK         int
	Fail       int
	Duration   time.Duration
	Err        string
	FinishedAt time.Time
}

// Aggregate 合并。
func Aggregate(parts ...Result) Result {
	var out Result
	for _, p := range parts {
		out.OK += p.OK
		out.Fail += p.Fail
		out.Duration += p.Duration
		if p.Err != "" && out.Err == "" {
			out.Err = p.Err
		}
		if p.FinishedAt.After(out.FinishedAt) {
			out.FinishedAt = p.FinishedAt
		}
	}
	return out
}
