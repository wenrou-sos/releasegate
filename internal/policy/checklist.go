package policy

import (
	"fmt"

	"releasegate/internal/domain"
)

// evaluateChecklist 检查手工检查清单的完成情况。
func (e *Engine) evaluateChecklist(policy domain.Policy, facts Facts) []Violation {
	done := make(map[string]bool, len(facts.ChecklistSignoffs))
	for _, item := range facts.ChecklistSignoffs {
		done[item] = true
	}

	var violations []Violation
	for _, item := range policy.Parameters.ChecklistItems {
		if !done[item] {
			violations = append(violations, violation(policy,
				fmt.Sprintf("未完成检查项：%s", item)))
		}
	}
	return violations
}
