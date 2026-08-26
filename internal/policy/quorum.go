package policy

import (
	"fmt"

	"releasegate/internal/domain"
)

// evaluateQuorum 检查批准人数是否达到策略要求。
func (e *Engine) evaluateQuorum(policy domain.Policy, facts Facts) []Violation {
	required := policy.Parameters.RequiredApprovers
	if required <= 0 {
		return nil
	}
	if facts.ApprovingReviewers < required {
		return []Violation{violation(policy,
			fmt.Sprintf("批准人数不足：需要至少 %d 人批准，当前 %d 人", required, facts.ApprovingReviewers))}
	}
	return nil
}
