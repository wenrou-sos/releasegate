package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"releasegate/internal/clock"
	"releasegate/internal/domain"
	"releasegate/internal/store"
)

func newTestService(t *testing.T, now time.Time) *Service {
	t.Helper()
	return New(store.NewMemoryStore(), clock.Fixed{Value: now})
}

func mustPolicy(t *testing.T, svc *Service, ctx context.Context, kind domain.PolicyKind, params domain.PolicyParameters) {
	t.Helper()
	if _, err := svc.UpsertPolicy(ctx, "admin", UpsertPolicyParams{
		Name:       kind.Label(),
		Kind:       kind,
		Parameters: params,
		Enabled:    true,
	}); err != nil {
		t.Fatalf("UpsertPolicy(%s): %v", kind, err)
	}
}

func TestFullReleaseWorkflow(t *testing.T) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, now)
	ctx := context.Background()

	mustPolicy(t, svc, ctx, domain.PolicyRequiredEvidence, domain.PolicyParameters{
		RequiredKinds: []domain.EvidenceKind{domain.EvidenceTestReport},
	})
	mustPolicy(t, svc, ctx, domain.PolicyApprovalQuorum, domain.PolicyParameters{RequiredApprovers: 2})
	mustPolicy(t, svc, ctx, domain.PolicyChecklist, domain.PolicyParameters{ChecklistItems: []string{"监控就绪"}})
	mustPolicy(t, svc, ctx, domain.PolicyDeployWindow, domain.PolicyParameters{})

	release, err := svc.CreateRelease(ctx, "owner", CreateReleaseParams{
		Name: "支付服务", Version: "2.1.0", Project: "pay", Description: "升级", Owner: "张三",
		WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}

	if _, err := svc.Submit(ctx, "owner", release.ID); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if _, _, err := svc.AddEvidence(ctx, AddEvidenceParams{
		ReleaseID: release.ID, Kind: domain.EvidenceTestReport, Description: "测试报告", Content: "全部通过", UploadedBy: "张三",
	}); err != nil {
		t.Fatalf("AddEvidence: %v", err)
	}
	if _, err := svc.CompleteChecklistItem(ctx, CompleteChecklistItemParams{
		ReleaseID: release.ID, Item: "监控就绪", By: "张三",
	}); err != nil {
		t.Fatalf("CompleteChecklistItem: %v", err)
	}

	if _, err := svc.AddApproval(ctx, AddApprovalParams{ReleaseID: release.ID, Reviewer: "张三", Decision: domain.DecisionApproved}); err != nil {
		t.Fatalf("first approval: %v", err)
	}
	if got, _ := svc.GetRelease(ctx, release.ID); got.Status != domain.StatusInReview {
		t.Fatalf("status after first approval = %s, want in_review", got.Status)
	}
	if _, err := svc.AddApproval(ctx, AddApprovalParams{ReleaseID: release.ID, Reviewer: "李四", Decision: domain.DecisionApproved}); err != nil {
		t.Fatalf("second approval: %v", err)
	}
	if got, _ := svc.GetRelease(ctx, release.ID); got.Status != domain.StatusApproved {
		t.Fatalf("status after quorum = %s, want approved", got.Status)
	}

	if _, err := svc.Deploy(ctx, "张三", release.ID); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if _, err := svc.DeployComplete(ctx, "张三", release.ID); err != nil {
		t.Fatalf("DeployComplete: %v", err)
	}
	if _, err := svc.Verify(ctx, "张三", release.ID); err != nil {
		t.Fatalf("Verify: %v", err)
	}

	events, err := svc.ListAudit(ctx, release.ID)
	if err != nil {
		t.Fatalf("ListAudit: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("expected audit events to be recorded")
	}
}

func TestEvidenceIdempotency(t *testing.T) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, now)
	ctx := context.Background()

	release, err := svc.CreateRelease(ctx, "owner", CreateReleaseParams{
		Name: "支付服务", Version: "1.0.0", Project: "pay", Owner: "张三",
		WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}

	_, existed, err := svc.AddEvidence(ctx, AddEvidenceParams{
		ReleaseID: release.ID, Kind: domain.EvidenceTestReport, Description: "报告", Content: "内容", UploadedBy: "张三",
	})
	if err != nil || existed {
		t.Fatalf("first upload: existed=%v err=%v", existed, err)
	}
	_, existed, err = svc.AddEvidence(ctx, AddEvidenceParams{
		ReleaseID: release.ID, Kind: domain.EvidenceTestReport, Description: "报告", Content: "内容", UploadedBy: "张三",
	})
	if err != nil || !existed {
		t.Fatalf("second upload should be idempotent: existed=%v err=%v", existed, err)
	}
}

func TestDeployEnforcesWindow(t *testing.T) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, now)
	ctx := context.Background()

	mustPolicy(t, svc, ctx, domain.PolicyRequiredEvidence, domain.PolicyParameters{
		RequiredKinds: []domain.EvidenceKind{domain.EvidenceTestReport},
	})
	mustPolicy(t, svc, ctx, domain.PolicyApprovalQuorum, domain.PolicyParameters{RequiredApprovers: 1})
	mustPolicy(t, svc, ctx, domain.PolicyDeployWindow, domain.PolicyParameters{})

	release, err := svc.CreateRelease(ctx, "owner", CreateReleaseParams{
		Name: "支付服务", Version: "1.0.0", Project: "pay", Owner: "张三",
		WindowStart: now.Add(time.Hour), WindowEnd: now.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	if _, err := svc.Submit(ctx, "owner", release.ID); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if _, _, err := svc.AddEvidence(ctx, AddEvidenceParams{
		ReleaseID: release.ID, Kind: domain.EvidenceTestReport, Description: "报告", Content: "内容", UploadedBy: "张三",
	}); err != nil {
		t.Fatalf("AddEvidence: %v", err)
	}
	if _, err := svc.AddApproval(ctx, AddApprovalParams{ReleaseID: release.ID, Reviewer: "张三", Decision: domain.DecisionApproved}); err != nil {
		t.Fatalf("approval: %v", err)
	}

	if _, err := svc.Deploy(ctx, "张三", release.ID); !errors.Is(err, domain.ErrPolicyNotSatisfied) {
		t.Fatalf("expected window violation on deploy, got %v", err)
	}
}

func TestDuplicateApprovalRejected(t *testing.T) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	svc := newTestService(t, now)
	ctx := context.Background()

	mustPolicy(t, svc, ctx, domain.PolicyApprovalQuorum, domain.PolicyParameters{RequiredApprovers: 2})
	release, err := svc.CreateRelease(ctx, "owner", CreateReleaseParams{
		Name: "支付服务", Version: "1.0.0", Project: "pay", Owner: "张三",
		WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	if _, err := svc.Submit(ctx, "owner", release.ID); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if _, err := svc.AddApproval(ctx, AddApprovalParams{ReleaseID: release.ID, Reviewer: "张三", Decision: domain.DecisionApproved}); err != nil {
		t.Fatalf("first approval: %v", err)
	}
	if _, err := svc.AddApproval(ctx, AddApprovalParams{ReleaseID: release.ID, Reviewer: "张三", Decision: domain.DecisionApproved}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected duplicate approval conflict, got %v", err)
	}
}
