package fanout

// ParsePolicy 解析策略名。
func ParsePolicy(s string) FailPolicy {
	if s == "continue" {
		return Continue
	}
	return FailFast
}

// PolicyName 名称。
func PolicyName(p FailPolicy) string {
	if p == Continue {
		return "continue"
	}
	return "fail_fast"
}
