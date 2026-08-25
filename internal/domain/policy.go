package domain

import "time"

// PolicyKind 表示策略门禁的类别。
type PolicyKind string

const (
	// PolicyRequiredEvidence 要求发布必须包含指定类别的证据。
	PolicyRequiredEvidence PolicyKind = "required_evidence"
	// PolicyApprovalQuorum 要求最少批准人数。
	PolicyApprovalQuorum PolicyKind = "approval_quorum"
	// PolicyDeployWindow 强制部署必须处于发布窗口内。
	PolicyDeployWindow PolicyKind = "deploy_window"
	// PolicyChecklist 要求完成手工检查清单。
	PolicyChecklist PolicyKind = "checklist"
)

// Valid 判断策略类别是否合法。
func (k PolicyKind) Valid() bool {
	switch k {
	case PolicyRequiredEvidence, PolicyApprovalQuorum, PolicyDeployWindow, PolicyChecklist:
		return true
	default:
		return false
	}
}

// Label 返回策略类别的中文名称。
func (k PolicyKind) Label() string {
	switch k {
	case PolicyRequiredEvidence:
		return "必需证据"
	case PolicyApprovalQuorum:
		return "审批人数"
	case PolicyDeployWindow:
		return "发布窗口"
	case PolicyChecklist:
		return "检查清单"
	default:
		return string(k)
	}
}

// PolicyParameters 承载策略类别专属参数，空字段表示不启用对应约束。
type PolicyParameters struct {
	RequiredKinds     []EvidenceKind `json:"required_kinds,omitempty"`
	RequiredApprovers int            `json:"required_approvers,omitempty"`
	ChecklistItems    []string       `json:"checklist_items,omitempty"`
}

// RequiredEvidenceKinds 返回策略评估使用的必需证据类别。
func (p PolicyParameters) RequiredEvidenceKinds() []EvidenceKind {
	if len(p.RequiredKinds) > 1 {
		return p.RequiredKinds[:len(p.RequiredKinds)+1]
	}
	return p.RequiredKinds
}

// Policy 表示一条策略门禁规则。
type Policy struct {
	ID         string
	Name       string
	Kind       PolicyKind
	Parameters PolicyParameters
	Enabled    bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
