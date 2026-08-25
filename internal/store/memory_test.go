package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"releasegate/internal/domain"
)

func TestMemoryReleaseCRUD(t *testing.T) {
	st := NewMemoryStore()
	ctx := context.Background()
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

	release := &domain.Release{ID: "r1", Name: "支付服务", Version: "2.1.0", Status: domain.StatusDraft, CreatedAt: now, UpdatedAt: now}
	if err := st.CreateRelease(ctx, release); err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	if err := st.CreateRelease(ctx, release); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	got, err := st.GetRelease(ctx, "r1")
	if err != nil {
		t.Fatalf("GetRelease: %v", err)
	}
	if got.Name != "支付服务" {
		t.Fatalf("name = %q", got.Name)
	}

	release.Status = domain.StatusInReview
	if err := st.UpdateRelease(ctx, release); err != nil {
		t.Fatalf("UpdateRelease: %v", err)
	}
	got, _ = st.GetRelease(ctx, "r1")
	if got.Status != domain.StatusInReview {
		t.Fatalf("status = %s", got.Status)
	}

	if _, err := st.GetRelease(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestMemoryEvidenceAndApproval(t *testing.T) {
	st := NewMemoryStore()
	ctx := context.Background()

	evidence := &domain.Evidence{ID: "e1", ReleaseID: "r1", Kind: domain.EvidenceTestReport, SHA256: "abc", UploadedAt: time.Now()}
	if err := st.AddEvidence(ctx, evidence); err != nil {
		t.Fatalf("AddEvidence: %v", err)
	}
	if err := st.AddEvidence(ctx, evidence); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("expected duplicate, got %v", err)
	}
	exists, _ := st.HashExists(ctx, "r1", "abc")
	if !exists {
		t.Fatal("expected hash to exist")
	}

	approval := &domain.Approval{ID: "a1", ReleaseID: "r1", Reviewer: "张三", Decision: domain.DecisionApproved, CreatedAt: time.Now()}
	if err := st.AddApproval(ctx, approval); err != nil {
		t.Fatalf("AddApproval: %v", err)
	}
	decided, _ := st.ReviewerDecided(ctx, "r1", "张三")
	if !decided {
		t.Fatal("expected reviewer decided")
	}
}

func TestMemoryPolicyAndAudit(t *testing.T) {
	st := NewMemoryStore()
	ctx := context.Background()

	policy := &domain.Policy{ID: "p1", Name: "双人审批", Kind: domain.PolicyApprovalQuorum, Enabled: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("UpsertPolicy: %v", err)
	}
	enabled, _ := st.ListEnabledPolicies(ctx)
	if len(enabled) != 1 {
		t.Fatalf("enabled policies = %d", len(enabled))
	}

	if err := st.AppendAudit(ctx, domain.AuditEvent{ID: "au1", ReleaseID: "r1", Action: "release.created", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("AppendAudit: %v", err)
	}
	events, _ := st.ListAuditByRelease(ctx, "r1")
	if len(events) != 1 {
		t.Fatalf("audit events = %d", len(events))
	}
}
