package policy

import "releasegate/internal/domain"

// evaluateWindow 检查当前时间是否处于发布窗口内。
func (e *Engine) evaluateWindow(policy domain.Policy, facts Facts) []Violation {
	if facts.Now.Before(facts.WindowStart) {
		return []Violation{violation(policy, "发布窗口尚未开始")}
	}
	if facts.Now.After(facts.WindowEnd) {
		return []Violation{violation(policy, "发布窗口已经结束")}
	}
	return nil
}
