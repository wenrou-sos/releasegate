package domain

import "time"

// EvidenceKind 表示证据的类别。
type EvidenceKind string

const (
	// EvidenceTestReport 测试报告。
	EvidenceTestReport EvidenceKind = "test_report"
	// EvidenceRollbackPlan 回滚预案。
	EvidenceRollbackPlan EvidenceKind = "rollback_plan"
	// EvidenceSecurityScan 安全扫描结果。
	EvidenceSecurityScan EvidenceKind = "security_scan"
	// EvidenceChangeTicket 变更工单。
	EvidenceChangeTicket EvidenceKind = "change_ticket"
	// EvidenceReleaseNotes 发布说明。
	EvidenceReleaseNotes EvidenceKind = "release_notes"
)

// evidenceLabels 维护证据类别的中文标签。
var evidenceLabels = map[EvidenceKind]string{
	EvidenceTestReport:   "测试报告",
	EvidenceRollbackPlan: "回滚预案",
	EvidenceSecurityScan: "安全扫描",
	EvidenceChangeTicket: "变更工单",
	EvidenceReleaseNotes: "发布说明",
}

// Valid 判断证据类别是否合法。
func (k EvidenceKind) Valid() bool {
	_, ok := evidenceLabels[k]
	return ok
}

// Label 返回证据类别的中文名称。
func (k EvidenceKind) Label() string {
	if v, ok := evidenceLabels[k]; ok {
		return v
	}
	return string(k)
}

// ValidEvidenceKinds 返回全部合法证据类别。
func ValidEvidenceKinds() []EvidenceKind {
	return []EvidenceKind{
		EvidenceTestReport,
		EvidenceRollbackPlan,
		EvidenceSecurityScan,
		EvidenceChangeTicket,
		EvidenceReleaseNotes,
	}
}

// Evidence 表示支撑发布的一份材料。
type Evidence struct {
	ID          string
	ReleaseID   string
	Kind        EvidenceKind
	Description string
	SHA256      string
	UploadedBy  string
	UploadedAt  time.Time
}
