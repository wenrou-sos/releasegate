package domain

// Status 表示发布所处的生命周期状态。
type Status string

const (
	// StatusDraft 草稿：发布已创建但尚未提交评审。
	StatusDraft Status = "draft"
	// StatusInReview 评审中：发布已提交，等待评审人给出结论。
	StatusInReview Status = "in_review"
	// StatusApproved 已批准：评审通过且满足策略，等待部署。
	StatusApproved Status = "approved"
	// StatusDeploying 部署中：正在执行生产部署。
	StatusDeploying Status = "deploying"
	// StatusDeployed 已发布：部署完成，等待验证。
	StatusDeployed Status = "deployed"
	// StatusVerified 已验证：上线后验证通过。
	StatusVerified Status = "verified"
	// StatusRejected 已拒绝：评审未通过。
	StatusRejected Status = "rejected"
	// StatusCancelled 已取消：发布被主动终止。
	StatusCancelled Status = "cancelled"
	// StatusRolledBack 已回滚：部署失败或线上异常后回退。
	StatusRolledBack Status = "rolled_back"
)

// statusLabels 维护状态的中文标签，避免在业务代码中散落字符串。
var statusLabels = map[Status]string{
	StatusDraft:      "草稿",
	StatusInReview:   "评审中",
	StatusApproved:   "已批准",
	StatusDeploying:  "部署中",
	StatusDeployed:   "已发布",
	StatusVerified:   "已验证",
	StatusRejected:   "已拒绝",
	StatusCancelled:  "已取消",
	StatusRolledBack: "已回滚",
}

// Label 返回状态的中文名称。
func (s Status) Label() string {
	if v, ok := statusLabels[s]; ok {
		return v
	}
	return string(s)
}

// Valid 判断状态是否为合法枚举值。
func (s Status) Valid() bool {
	_, ok := statusLabels[s]
	return ok
}

// IsTerminal 判断状态是否为终态。
func (s Status) IsTerminal() bool {
	return s == StatusVerified || s == StatusRejected || s == StatusCancelled
}

// allowedTransitions 是状态机的唯一边界定义。
var allowedTransitions = map[Status]map[Status]bool{
	StatusDraft: {
		StatusInReview:  true,
		StatusCancelled: true,
	},
	StatusInReview: {
		StatusApproved:  true,
		StatusRejected:  true,
		StatusCancelled: true,
	},
	StatusApproved: {
		StatusDeploying: true,
		StatusCancelled: true,
	},
	StatusDeploying: {
		StatusDeployed:   true,
		StatusRolledBack: true,
	},
	StatusDeployed: {
		StatusVerified:   true,
		StatusRolledBack: true,
	},
	StatusRolledBack: {
		StatusDraft: true,
	},
}

// CanTransitionTo 判断当前状态是否允许迁移到目标状态。
func (s Status) CanTransitionTo(target Status) bool {
	if !target.Valid() {
		return false
	}
	return allowedTransitions[s][target]
}

// AllStatuses 返回所有合法状态，供校验与展示使用。
func AllStatuses() []Status {
	return []Status{
		StatusDraft,
		StatusInReview,
		StatusApproved,
		StatusDeploying,
		StatusDeployed,
		StatusVerified,
		StatusRejected,
		StatusCancelled,
		StatusRolledBack,
	}
}
