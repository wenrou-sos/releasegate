// Package policy 实现发版门禁的策略引擎。
//
// 引擎基于事实集合（已收集的证据、审批情况、当前时间与窗口）
// 逐条评估启用的策略，并返回带中文说明的违规清单。
package policy

import (
	"time"

	"releasegate/internal/domain"
)

// Facts 描述评估发布时所需的全部事实。
type Facts struct {
	EvidenceKinds      []domain.EvidenceKind
	ApprovingReviewers int
	Now                time.Time
	WindowStart        time.Time
	WindowEnd          time.Time
	ChecklistSignoffs  []string
}

// Violation 描述一条未满足的策略约束。
type Violation struct {
	PolicyID   string
	PolicyName string
	Kind       domain.PolicyKind
	Reason     string
}

// Result 是一次策略评估的结论。
type Result struct {
	Passed     bool
	Violations []Violation
}

// Engine 执行策略评估。
type Engine struct{}

// NewEngine 构造策略引擎。
func NewEngine() *Engine {
	return &Engine{}
}

// Evaluate 对全部启用策略进行评估，全部满足才算通过。
func (e *Engine) Evaluate(policies []domain.Policy, facts Facts) Result {
	var violations []Violation
	for _, p := range policies {
		if !p.Enabled {
			continue
		}
		violations = append(violations, e.evaluateOne(p, facts)...)
	}
	return Result{Passed: len(violations) == 0, Violations: violations}
}

// evaluateOne 按策略类别分发到具体规则。
func (e *Engine) evaluateOne(policy domain.Policy, facts Facts) []Violation {
	switch policy.Kind {
	case domain.PolicyRequiredEvidence:
		return e.evaluateRequiredEvidence(policy, facts)
	case domain.PolicyApprovalQuorum:
		return e.evaluateQuorum(policy, facts)
	case domain.PolicyDeployWindow:
		return e.evaluateWindow(policy, facts)
	case domain.PolicyChecklist:
		return e.evaluateChecklist(policy, facts)
	default:
		return []Violation{{
			PolicyID:   policy.ID,
			PolicyName: policy.Name,
			Kind:       policy.Kind,
			Reason:     "未知的策略类别，无法评估",
		}}
	}
}

// violation 构造一条统一的违规记录。
func violation(policy domain.Policy, reason string) Violation {
	return Violation{
		PolicyID:   policy.ID,
		PolicyName: policy.Name,
		Kind:       policy.Kind,
		Reason:     reason,
	}
}
