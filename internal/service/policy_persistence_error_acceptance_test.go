package service

import (
	"context"
	"errors"
	"testing"

	"releasegate/internal/clock"
	"releasegate/internal/domain"
	"releasegate/internal/store"
)

var errPolicyPersistence = errors.New("policy persistence unavailable")

type policyWriteFailureStore struct {
	store.Store
}

func (s *policyWriteFailureStore) UpsertPolicy(context.Context, *domain.Policy) error {
	return errPolicyPersistence
}

func TestUpsertPolicyPropagatesPersistenceError(t *testing.T) {
	base := store.NewMemoryStore()
	t.Cleanup(func() { _ = base.Close() })
	svc := New(&policyWriteFailureStore{Store: base}, clock.Fixed{})

	_, err := svc.UpsertPolicy(context.Background(), "release-owner", UpsertPolicyParams{
		Name:    "require test evidence",
		Kind:    domain.PolicyRequiredEvidence,
		Enabled: true,
		Parameters: domain.PolicyParameters{
			RequiredKinds: []domain.EvidenceKind{domain.EvidenceTestReport},
		},
	})
	if !errors.Is(err, errPolicyPersistence) {
		t.Fatalf("UpsertPolicy error = %v, want %v", err, errPolicyPersistence)
	}

	policies, listErr := base.ListPolicies(context.Background())
	if listErr != nil {
		t.Fatalf("ListPolicies: %v", listErr)
	}
	if len(policies) != 0 {
		t.Fatalf("failed policy write left %d persisted policies", len(policies))
	}
	audit, auditErr := base.ListAuditByRelease(context.Background(), "")
	if auditErr != nil {
		t.Fatalf("ListAudit: %v", auditErr)
	}
	if len(audit) != 0 {
		t.Fatalf("failed policy write left %d audit events", len(audit))
	}
}
