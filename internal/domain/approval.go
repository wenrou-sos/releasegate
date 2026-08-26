package domain

import "time"

// Decision 表示评审人的结论。
type Decision string

const (
	// DecisionApproved 批准。
	DecisionApproved Decision = "approved"
	// DecisionRejected 拒绝。
	DecisionRejected Decision = "rejected"
)

// Valid 判断结论是否为合法枚举值。
func (d Decision) Valid() bool {
	return d == DecisionApproved || d == DecisionRejected
}

// Label 返回结论的中文名称。
func (d Decision) Label() string {
	if d == DecisionApproved {
		return "批准"
	}
	if d == DecisionRejected {
		return "拒绝"
	}
	return string(d)
}

// Approval 表示评审人对某个发布的一条结论。
type Approval struct {
	ID        string
	ReleaseID string
	Reviewer  string
	Decision  Decision
	Comment   string
	CreatedAt time.Time
}
