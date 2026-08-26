package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"releasegate/internal/clock"
	"releasegate/internal/domain"
	"releasegate/internal/service"
	"releasegate/internal/store"
)

type failingChildStore struct {
	*store.MemoryStore
	mutationErr error
	auditErr    error
	auditCalls  int
}

func (s *failingChildStore) AddEvidence(context.Context, *domain.Evidence) error { return s.mutationErr }
func (s *failingChildStore) AddSignoff(context.Context, *domain.Signoff) error { return s.mutationErr }
func (s *failingChildStore) AppendAudit(context.Context, domain.AuditEvent) error {
	s.auditCalls++
	return s.auditErr
}

func newFailureService(t *testing.T, mutationErr, auditErr error) (*service.Service, *failingChildStore, string) {
	t.Helper()
	base := store.NewMemoryStore()
	release := &domain.Release{
		ID: "release-1", Name: "gateway", Version: "1.2.3", Project: "edge",
		Description: "deploy", Owner: "owner", Status: domain.StatusDraft,
		WindowStart: time.Unix(0, 0).UTC(), WindowEnd: time.Unix(7200, 0).UTC(),
		CreatedAt: time.Unix(0, 0).UTC(), UpdatedAt: time.Unix(0, 0).UTC(),
	}
	if err := base.CreateRelease(context.Background(), release); err != nil { t.Fatal(err) }
	st := &failingChildStore{MemoryStore: base, mutationErr: mutationErr, auditErr: auditErr}
	return service.New(st, clock.Fixed{Value: time.Unix(3600, 0).UTC()}), st, release.ID
}

func TestFailedChildMutationDoesNotEmitAudit(t *testing.T) {
	writeErr := errors.New("database write rejected")
	t.Run("evidence mutation failure", func(t *testing.T) {
		svc, st, releaseID := newFailureService(t, writeErr, nil)
		_, _, err := svc.AddEvidence(context.Background(), service.AddEvidenceParams{
			ReleaseID: releaseID, Kind: domain.EvidenceTestReport, Description: "report",
			Content: "payload", UploadedBy: "operator",
		})
		if !errors.Is(err, writeErr) { t.Fatalf("expected mutation error, got %v", err) }
		if st.auditCalls != 0 { t.Fatalf("failed evidence write emitted %d audit events", st.auditCalls) }
	})

	t.Run("checklist mutation failure", func(t *testing.T) {
		svc, st, releaseID := newFailureService(t, writeErr, nil)
		_, err := svc.CompleteChecklistItem(context.Background(), service.CompleteChecklistItemParams{
			ReleaseID: releaseID, Item: "monitoring ready", By: "operator",
		})
		if !errors.Is(err, writeErr) { t.Fatalf("expected mutation error, got %v", err) }
		if st.auditCalls != 0 { t.Fatalf("failed checklist write emitted %d audit events", st.auditCalls) }
	})

	auditErr := errors.New("audit sink unavailable")
	t.Run("evidence audit failure", func(t *testing.T) {
		svc, _, releaseID := newFailureService(t, nil, auditErr)
		_, _, err := svc.AddEvidence(context.Background(), service.AddEvidenceParams{
			ReleaseID: releaseID, Kind: domain.EvidenceTestReport, Description: "report",
			Content: "payload", UploadedBy: "operator",
		})
		if !errors.Is(err, auditErr) { t.Fatalf("expected audit error, got %v", err) }
	})

	t.Run("checklist audit failure", func(t *testing.T) {
		svc, _, releaseID := newFailureService(t, nil, auditErr)
		_, err := svc.CompleteChecklistItem(context.Background(), service.CompleteChecklistItemParams{
			ReleaseID: releaseID, Item: "monitoring ready", By: "operator",
		})
		if !errors.Is(err, auditErr) { t.Fatalf("expected audit error, got %v", err) }
	})
}
