package sink

// FailPolicy 与扇出策略对应的本地枚举（文档用）。
type FailPolicy int

const (
	PolicyFailFast FailPolicy = iota
	PolicyContinue
)

// String 名称。
func (p FailPolicy) String() string {
	switch p {
	case PolicyContinue:
		return "continue"
	default:
		return "fail_fast"
	}
}

// ParseFailPolicy 解析。
func ParseFailPolicy(s string) FailPolicy {
	if s == "continue" {
		return PolicyContinue
	}
	return PolicyFailFast
}
