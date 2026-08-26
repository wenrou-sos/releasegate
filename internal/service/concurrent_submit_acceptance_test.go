package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"releasegate/internal/clock"
	"releasegate/internal/domain"
	"releasegate/internal/store"
)

type synchronizedReadStore struct {
	store.Store
	enabled atomic.Bool
	reads   atomic.Int32
	ready   chan struct{}
	once    sync.Once
}

func (s *synchronizedReadStore) GetRelease(ctx context.Context, id string) (*domain.Release, error) {
	release, err := s.Store.GetRelease(ctx, id)
	if err != nil || !s.enabled.Load() {
		return release, err
	}
	if s.reads.Add(1) <= 2 {
		if s.reads.Load() == 2 {
			s.once.Do(func() { close(s.ready) })
		}
		select {
		case <-s.ready:
		case <-time.After(100 * time.Millisecond):
		}
	}
	return release, nil
}

func TestConcurrentSubmitCommitsOneTransition(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 26, 8, 0, 0, 0, time.UTC)
	base := store.NewMemoryStore()
	gated := &synchronizedReadStore{Store: base, ready: make(chan struct{})}
	svc := New(gated, clock.Fixed{Value: now})

	release, err := svc.CreateRelease(ctx, "owner", CreateReleaseParams{
		Name: "gateway", Version: "3.4.0", Project: "edge", Owner: "owner",
		WindowStart: now.Add(-time.Hour), WindowEnd: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	gated.enabled.Store(true)

	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, actor := range []string{"operator-a", "operator-b"} {
		wg.Add(1)
		go func(actor string) {
			defer wg.Done()
			_, submitErr := svc.Submit(ctx, actor, release.ID)
			errs <- submitErr
		}(actor)
	}
	wg.Wait()
	close(errs)

	var succeeded, rejected int
	for submitErr := range errs {
		switch {
		case submitErr == nil:
			succeeded++
		case errors.Is(submitErr, domain.ErrInvalidState) || errors.Is(submitErr, domain.ErrInvalidTransition):
			rejected++
		default:
			t.Fatalf("unexpected submit error: %v", submitErr)
		}
	}
	if succeeded != 1 || rejected != 1 {
		t.Fatalf("concurrent submits: succeeded=%d rejected=%d, want 1 and 1", succeeded, rejected)
	}

	events, err := svc.ListAudit(ctx, release.ID)
	if err != nil {
		t.Fatalf("ListAudit: %v", err)
	}
	var submitted int
	for _, event := range events {
		if event.Action == domain.ActionSubmitted {
			submitted++
		}
	}
	if submitted != 1 {
		t.Fatalf("submitted audit events = %d, want 1", submitted)
	}
}
