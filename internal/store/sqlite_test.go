package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"releasegate/internal/domain"
)

func TestSQLiteRoundTripAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "releasegate.db")
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

	st, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	release := &domain.Release{
		ID: "r1", Name: "支付服务", Version: "2.1.0", Project: "pay",
		Description: "升级", Owner: "张三", Status: domain.StatusDraft,
		WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateRelease(ctx, release); err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	st2, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st2.Close()
	got, err := st2.GetRelease(ctx, "r1")
	if err != nil {
		t.Fatalf("GetRelease after reopen: %v", err)
	}
	if got.Name != "支付服务" || !got.WindowStart.Equal(now.Add(-time.Hour)) {
		t.Fatalf("unexpected round-trip: %+v", got)
	}
	if _, err := st2.GetRelease(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestSQLiteEvidenceUniqueness(t *testing.T) {
	ctx := context.Background()
	st, err := NewSQLite(filepath.Join(t.TempDir(), "releasegate.db"))
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer st.Close()

	evidence := &domain.Evidence{ID: "e1", ReleaseID: "r1", Kind: domain.EvidenceTestReport, SHA256: "abc", UploadedAt: time.Now()}
	if err := st.AddEvidence(ctx, evidence); err != nil {
		t.Fatalf("AddEvidence: %v", err)
	}
	if err := st.AddEvidence(ctx, evidence); err == nil {
		t.Fatal("expected unique constraint violation on duplicate evidence")
	}
}
