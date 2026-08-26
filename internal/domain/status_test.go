package domain

import (
	"testing"
	"time"
)

func TestAllowedTransitions(t *testing.T) {
	expected := map[Status][]Status{
		StatusDraft:      {StatusInReview, StatusCancelled},
		StatusInReview:   {StatusApproved, StatusRejected, StatusCancelled},
		StatusApproved:   {StatusDeploying, StatusCancelled},
		StatusDeploying:  {StatusDeployed, StatusRolledBack},
		StatusDeployed:   {StatusVerified, StatusRolledBack},
		StatusRolledBack: {StatusDraft},
	}

	for _, from := range AllStatuses() {
		for _, to := range AllStatuses() {
			want := containsStatus(expected[from], to)
			if got := from.CanTransitionTo(to); got != want {
				t.Fatalf("CanTransitionTo(%s, %s) = %v, want %v", from, to, got, want)
			}
		}
	}
}

func TestReleaseTransitionUpdatesStatus(t *testing.T) {
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	release := &Release{ID: "r1", Status: StatusDraft, UpdatedAt: now.Add(-time.Hour)}

	if err := release.Transition(StatusInReview, now); err != nil {
		t.Fatalf("expected transition to succeed, got %v", err)
	}
	if release.Status != StatusInReview {
		t.Fatalf("status = %s, want %s", release.Status, StatusInReview)
	}
	if !release.UpdatedAt.Equal(now) {
		t.Fatalf("UpdatedAt = %v, want %v", release.UpdatedAt, now)
	}
}

func TestReleaseTransitionRejectsInvalid(t *testing.T) {
	now := time.Now()
	release := &Release{ID: "r1", Status: StatusDeployed}
	if err := release.Transition(StatusInReview, now); err == nil {
		t.Fatal("expected invalid transition to fail")
	}
}

func containsStatus(statuses []Status, target Status) bool {
	for _, status := range statuses {
		if status == target {
			return true
		}
	}
	return false
}
