package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"releasegate/internal/domain"
)

func TestListReleasesFiltersByProject(t *testing.T) {
	t.Parallel()

	t.Run("memory", func(t *testing.T) {
		assertProjectFiltering(t, NewMemoryStore())
	})
	t.Run("sqlite", func(t *testing.T) {
		st, err := NewSQLite(filepath.Join(t.TempDir(), "releasegate.db"))
		if err != nil {
			t.Fatalf("NewSQLite: %v", err)
		}
		t.Cleanup(func() { _ = st.Close() })
		assertProjectFiltering(t, st)
	})
}

type projectFilterStore interface {
	CreateRelease(context.Context, *domain.Release) error
	ListReleases(context.Context, ReleaseFilter) ([]*domain.Release, error)
}

func assertProjectFiltering(t *testing.T, st projectFilterStore) {
	t.Helper()

	ctx := context.Background()
	now := time.Date(2026, 8, 26, 8, 0, 0, 0, time.UTC)
	releases := []*domain.Release{
		{ID: "payments-old", Name: "payments old", Project: "payments", Status: domain.StatusDraft, CreatedAt: now.Add(-time.Hour)},
		{ID: "search-new", Name: "search new", Project: "search", Status: domain.StatusDraft, CreatedAt: now},
		{ID: "payments-new", Name: "payments new", Project: "payments", Status: domain.StatusDraft, CreatedAt: now.Add(time.Hour)},
	}
	for _, release := range releases {
		if err := st.CreateRelease(ctx, release); err != nil {
			t.Fatalf("CreateRelease(%s): %v", release.ID, err)
		}
	}

	got, err := st.ListReleases(ctx, ReleaseFilter{Project: "payments"})
	if err != nil {
		t.Fatalf("ListReleases(payments): %v", err)
	}
	if len(got) != 2 || got[0].ID != "payments-new" || got[1].ID != "payments-old" {
		t.Fatalf("payments filter returned ids %v, want [payments-new payments-old]", releaseIDs(got))
	}

	got, err = st.ListReleases(ctx, ReleaseFilter{Project: "missing"})
	if err != nil {
		t.Fatalf("ListReleases(missing): %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("missing project returned ids %v, want none", releaseIDs(got))
	}

	got, err = st.ListReleases(ctx, ReleaseFilter{})
	if err != nil {
		t.Fatalf("ListReleases(all): %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("unfiltered list returned %d releases, want 3", len(got))
	}
}

func releaseIDs(releases []*domain.Release) []string {
	ids := make([]string, 0, len(releases))
	for _, release := range releases {
		ids = append(ids, release.ID)
	}
	return ids
}
