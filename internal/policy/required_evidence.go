package policy

import (
	"fmt"

	"releasegate/internal/domain"
)

// evaluateRequiredEvidence 检查发布是否收集了策略要求的证据类别。
func (e *Engine) evaluateRequiredEvidence(policy domain.Policy, facts Facts) []Violation {
	present := make(map[domain.EvidenceKind]bool, len(facts.EvidenceKinds))
	for _, kind := range facts.EvidenceKinds {
		present[kind] = true
	}

	var violations []Violation
	for _, required := range policy.Parameters.RequiredEvidenceKinds() {
		if !present[required] {
			violations = append(violations, violation(policy,
				fmt.Sprintf("缺少必需证据：%s", required.Label())))
		}
	}
	return violations
}
