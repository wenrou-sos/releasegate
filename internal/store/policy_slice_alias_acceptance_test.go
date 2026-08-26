package store

import (
	"context"
	"testing"
	"time"

	"releasegate/internal/domain"
)

func TestMemoryStorePolicySlicesAreIsolated(t *testing.T) {
	ctx := context.Background()
	st := NewMemoryStore()
	t.Cleanup(func() { _ = st.Close() })

	items := []string{"监控就绪", "回滚预案"}
	policy := &domain.Policy{
		ID:   "policy-1",
		Name: "发布检查",
		Kind: domain.PolicyChecklist,
		Parameters: domain.PolicyParameters{
			ChecklistItems: items,
		},
		Enabled:   true,
		CreatedAt: time.Unix(100, 0),
		UpdatedAt: time.Unix(100, 0),
	}
	if err := st.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("UpsertPolicy: %v", err)
	}

	items[0] = "被外部改写"
	got, err := st.GetPolicy(ctx, policy.ID)
	if err != nil {
		t.Fatalf("GetPolicy: %v", err)
	}
	if got.Parameters.ChecklistItems[0] != "监控就绪" {
		t.Fatalf("stored checklist item changed through input slice: %q", got.Parameters.ChecklistItems[0])
	}

	got.Parameters.ChecklistItems[1] = "通过返回值改写"
	again, err := st.GetPolicy(ctx, policy.ID)
	if err != nil {
		t.Fatalf("GetPolicy after mutation: %v", err)
	}
	if again.Parameters.ChecklistItems[1] != "回滚预案" {
		t.Fatalf("stored checklist item changed through returned slice: %q", again.Parameters.ChecklistItems[1])
	}
}
