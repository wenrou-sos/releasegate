package domain

import "time"

// 审计动作常量，保持事件类型在系统内一致。
const (
	ActionCreated         = "release.created"
	ActionSubmitted       = "release.submitted"
	ActionCancelled       = "release.cancelled"
	ActionApproved        = "release.approved"
	ActionRejected        = "release.rejected"
	ActionEvidenceAdded   = "evidence.added"
	ActionDeployStarted   = "release.deploy_started"
	ActionDeployCompleted = "release.deploy_completed"
	ActionVerified        = "release.verified"
	ActionRolledBack      = "release.rolled_back"
	ActionPolicyEvaluated = "release.policy_evaluated"
	ActionPolicyUpserted  = "policy.upserted"
	ActionApprovalAdded   = "approval.added"
	ActionChecklistSigned = "checklist.signed"
)

// AuditEvent 记录一次对发布有影响的操作。
type AuditEvent struct {
	ID        string
	ReleaseID string
	Actor     string
	Action    string
	Detail    string
	CreatedAt time.Time
}
