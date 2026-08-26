package policy

import (
	"testing"
	"time"

	"releasegate/internal/domain"
)

func TestRequiredEvidence(t *testing.T) {
	engine := NewEngine()
	policies := []domain.Policy{{
		ID: "p1", Name: "必需测试报告", Kind: domain.PolicyRequiredEvidence, Enabled: true,
		Parameters: domain.PolicyParameters{RequiredKinds: []domain.EvidenceKind{domain.EvidenceTestReport}},
	}}

	pass := engine.Evaluate(policies, Facts{EvidenceKinds: []domain.EvidenceKind{domain.EvidenceTestReport}})
	if !pass.Passed {
		t.Fatalf("expected pass, got %+v", pass.Violations)
	}

	fail := engine.Evaluate(policies, Facts{EvidenceKinds: []domain.EvidenceKind{domain.EvidenceSecurityScan}})
	if fail.Passed || len(fail.Violations) != 1 {
		t.Fatalf("expected one violation, got %+v", fail.Violations)
	}
}

func TestApprovalQuorum(t *testing.T) {
	engine := NewEngine()
	policies := []domain.Policy{{
		ID: "p1", Name: "双人审批", Kind: domain.PolicyApprovalQuorum, Enabled: true,
		Parameters: domain.PolicyParameters{RequiredApprovers: 2},
	}}

	if result := engine.Evaluate(policies, Facts{ApprovingReviewers: 1}); result.Passed {
		t.Fatal("expected quorum to fail with one reviewer")
	}
	if result := engine.Evaluate(policies, Facts{ApprovingReviewers: 2}); !result.Passed {
		t.Fatal("expected quorum to pass with two reviewers")
	}
}

func TestDeployWindow(t *testing.T) {
	engine := NewEngine()
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)
	policies := []domain.Policy{{
		ID: "p1", Name: "发布窗口", Kind: domain.PolicyDeployWindow, Enabled: true,
	}}

	inside := engine.Evaluate(policies, Facts{Now: now, WindowStart: start, WindowEnd: end})
	if !inside.Passed {
		t.Fatalf("expected inside window to pass, got %+v", inside.Violations)
	}
	before := engine.Evaluate(policies, Facts{Now: start.Add(-time.Minute), WindowStart: start, WindowEnd: end})
	if before.Passed {
		t.Fatal("expected before window to fail")
	}
	after := engine.Evaluate(policies, Facts{Now: end.Add(time.Minute), WindowStart: start, WindowEnd: end})
	if after.Passed {
		t.Fatal("expected after window to fail")
	}
}

func TestChecklist(t *testing.T) {
	engine := NewEngine()
	policies := []domain.Policy{{
		ID: "p1", Name: "上线检查", Kind: domain.PolicyChecklist, Enabled: true,
		Parameters: domain.PolicyParameters{ChecklistItems: []string{"监控就绪", "回滚演练"}},
	}}

	fail := engine.Evaluate(policies, Facts{ChecklistSignoffs: []string{"监控就绪"}})
	if fail.Passed || len(fail.Violations) != 1 {
		t.Fatalf("expected one violation, got %+v", fail.Violations)
	}
	pass := engine.Evaluate(policies, Facts{ChecklistSignoffs: []string{"监控就绪", "回滚演练"}})
	if !pass.Passed {
		t.Fatalf("expected pass, got %+v", pass.Violations)
	}
}

func TestDisabledPolicySkipped(t *testing.T) {
	engine := NewEngine()
	policies := []domain.Policy{{
		ID: "p1", Name: "双人审批", Kind: domain.PolicyApprovalQuorum, Enabled: false,
		Parameters: domain.PolicyParameters{RequiredApprovers: 5},
	}}
	if result := engine.Evaluate(policies, Facts{}); !result.Passed {
		t.Fatalf("disabled policy should be skipped, got %+v", result.Violations)
	}
}
