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

type contextCheckingStore struct {
	store.Store
}

func (s *contextCheckingStore) GetRelease(ctx context.Context, id string) (*domain.Release, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.Store.GetRelease(ctx, id)
}

func TestCanceledMutationRequestsDoNotPersist(t *testing.T) {
	now := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	base := store.NewMemoryStore()
	svc := New(&contextCheckingStore{Store: base}, clock.Fixed{Value: now})

	newRelease := func(name string) *domain.Release {
		t.Helper()
		release, err := svc.CreateRelease(context.Background(), "owner", CreateReleaseParams{
			Name: name, Version: "1.0.0", Project: "gateway", Owner: "owner",
			WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("CreateRelease(%q): %v", name, err)
		}
		return release
	}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	submission := newRelease("cancelled submission")
	if _, err := svc.Submit(canceled, "owner", submission.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("Submit error = %v, want context.Canceled", err)
	}
	stored, err := base.GetRelease(context.Background(), submission.ID)
	if err != nil {
		t.Fatalf("GetRelease after canceled submit: %v", err)
	}
	if stored.Status != domain.StatusDraft {
		t.Fatalf("status after canceled submit = %s, want draft", stored.Status)
	}

	upload := newRelease("cancelled evidence upload")
	if _, _, err := svc.AddEvidence(canceled, AddEvidenceParams{
		ReleaseID: upload.ID, Kind: domain.EvidenceTestReport,
		Description: "report", Content: "passed", UploadedBy: "owner",
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddEvidence error = %v, want context.Canceled", err)
	}
	evidence, err := base.ListEvidenceByRelease(context.Background(), upload.ID)
	if err != nil {
		t.Fatalf("ListEvidenceByRelease: %v", err)
	}
	if len(evidence) != 0 {
		t.Fatalf("evidence count after canceled upload = %d, want 0", len(evidence))
	}
}
