package service_test

import (
	"context"
	"testing"
	"time"

	"releasegate/internal/clock"
	"releasegate/internal/domain"
	"releasegate/internal/service"
	"releasegate/internal/store"
)

func TestApprovalWaitsForEveryRequiredEvidenceKind(t *testing.T) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	svc := service.New(store.NewMemoryStore(), clock.Fixed{Value: now})
	ctx := context.Background()

	_, err := svc.UpsertPolicy(ctx, "admin", service.UpsertPolicyParams{
		Name: "发布材料齐备",
		Kind: domain.PolicyRequiredEvidence,
		Parameters: domain.PolicyParameters{RequiredKinds: []domain.EvidenceKind{
			domain.EvidenceTestReport,
			domain.EvidenceRollbackPlan,
		}},
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("UpsertPolicy: %v", err)
	}

	release, err := svc.CreateRelease(ctx, "owner", service.CreateReleaseParams{
		Name: "网关发布", Version: "2.0.0", Project: "gateway", Owner: "owner",
		WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	if _, err := svc.Submit(ctx, "owner", release.ID); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if _, _, err := svc.AddEvidence(ctx, service.AddEvidenceParams{
		ReleaseID: release.ID,
		Kind: domain.EvidenceTestReport,
		Description: "回归测试报告",
		Content: "tests passed",
		UploadedBy: "owner",
	}); err != nil {
		t.Fatalf("AddEvidence: %v", err)
	}
	if _, err := svc.AddApproval(ctx, service.AddApprovalParams{
		ReleaseID: release.ID,
		Reviewer: "reviewer",
		Decision: domain.DecisionApproved,
	}); err != nil {
		t.Fatalf("AddApproval: %v", err)
	}

	got, err := svc.GetRelease(ctx, release.ID)
	if err != nil {
		t.Fatalf("GetRelease: %v", err)
	}
	if got.Status != domain.StatusInReview {
		t.Fatalf("status = %s, want %s while rollback plan is missing", got.Status, domain.StatusInReview)
	}
}
