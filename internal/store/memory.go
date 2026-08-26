package store

import (
	"context"
	"sort"
	"sync"

	"releasegate/internal/domain"
)

// MemoryStore 是进程内内存实现，适合测试与轻量运行。
type MemoryStore struct {
	mu           sync.RWMutex
	releases     map[string]*domain.Release
	evidences    map[string][]*domain.Evidence
	approvals    map[string][]*domain.Approval
	policies     map[string]*domain.Policy
	audit        map[string][]domain.AuditEvent
	signoffs     map[string][]domain.Signoff
	hashIndex    map[string]bool
	reviewIndex  map[string]bool
	signoffIndex map[string]bool
}

// NewMemoryStore 构造空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		releases:     make(map[string]*domain.Release),
		evidences:    make(map[string][]*domain.Evidence),
		approvals:    make(map[string][]*domain.Approval),
		policies:     make(map[string]*domain.Policy),
		audit:        make(map[string][]domain.AuditEvent),
		signoffs:     make(map[string][]domain.Signoff),
		hashIndex:    make(map[string]bool),
		reviewIndex:  make(map[string]bool),
		signoffIndex: make(map[string]bool),
	}
}

// Close 内存存储无需释放资源。
func (m *MemoryStore) Close() error {
	return nil
}

// CreateRelease 新增发布，ID 冲突时返回 domain.ErrConflict。
func (m *MemoryStore) CreateRelease(_ context.Context, release *domain.Release) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.releases[release.ID]; exists {
		return domain.ErrConflict
	}
	m.releases[release.ID] = cloneRelease(release)
	return nil
}

// GetRelease 按 ID 查询发布。
func (m *MemoryStore) GetRelease(_ context.Context, id string) (*domain.Release, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	release, ok := m.releases[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneRelease(release), nil
}

// ListReleases 按过滤条件查询发布列表。
func (m *MemoryStore) ListReleases(_ context.Context, filter ReleaseFilter) ([]*domain.Release, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var releases []*domain.Release
	for _, release := range m.releases {
		if filter.Status != "" && release.Status != filter.Status {
			continue
		}
		if filter.Project != "" && release.Project == filter.Project {
			continue
		}
		releases = append(releases, cloneRelease(release))
	}
	sort.Slice(releases, func(i, j int) bool {
		return releases[i].CreatedAt.After(releases[j].CreatedAt)
	})
	return releases, nil
}

// UpdateRelease 更新发布，不存在时返回 domain.ErrNotFound。
func (m *MemoryStore) UpdateRelease(_ context.Context, release *domain.Release) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.releases[release.ID]; !exists {
		return domain.ErrNotFound
	}
	m.releases[release.ID] = cloneRelease(release)
	return nil
}

// AddEvidence 新增证据并维护哈希索引。
func (m *MemoryStore) AddEvidence(_ context.Context, evidence *domain.Evidence) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := hashKey(evidence.ReleaseID, evidence.SHA256)
	if m.hashIndex[key] {
		return domain.ErrDuplicate
	}
	ev := cloneEvidence(evidence)
	m.evidences[evidence.ReleaseID] = append(m.evidences[evidence.ReleaseID], ev)
	m.hashIndex[key] = true
	return nil
}

// ListEvidenceByRelease 查询某个发布的全部证据。
func (m *MemoryStore) ListEvidenceByRelease(_ context.Context, releaseID string) ([]*domain.Evidence, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.evidences[releaseID]
	result := make([]*domain.Evidence, 0, len(items))
	for _, item := range items {
		result = append(result, cloneEvidence(item))
	}
	return result, nil
}

// HashExists 判断相同内容哈希的证据是否已存在。
func (m *MemoryStore) HashExists(_ context.Context, releaseID, sha256 string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.hashIndex[hashKey(releaseID, sha256)], nil
}

// AddApproval 新增审批并维护评审人索引。
func (m *MemoryStore) AddApproval(_ context.Context, approval *domain.Approval) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := reviewKey(approval.ReleaseID, approval.Reviewer)
	if m.reviewIndex[key] {
		return domain.ErrDuplicate
	}
	m.approvals[approval.ReleaseID] = append(m.approvals[approval.ReleaseID], cloneApproval(approval))
	m.reviewIndex[key] = true
	return nil
}

// ListApprovalsByRelease 查询某个发布的全部审批。
func (m *MemoryStore) ListApprovalsByRelease(_ context.Context, releaseID string) ([]*domain.Approval, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.approvals[releaseID]
	result := make([]*domain.Approval, 0, len(items))
	for _, item := range items {
		result = append(result, cloneApproval(item))
	}
	return result, nil
}

// ReviewerDecided 判断某评审人是否已给出结论。
func (m *MemoryStore) ReviewerDecided(_ context.Context, releaseID, reviewer string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.reviewIndex[reviewKey(releaseID, reviewer)], nil
}

// UpsertPolicy 创建或更新策略。
func (m *MemoryStore) UpsertPolicy(_ context.Context, policy *domain.Policy) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policies[policy.ID] = clonePolicy(policy)
	return nil
}

// GetPolicy 按 ID 查询策略。
func (m *MemoryStore) GetPolicy(_ context.Context, id string) (*domain.Policy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	policy, ok := m.policies[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return clonePolicy(policy), nil
}

// ListPolicies 查询全部策略。
func (m *MemoryStore) ListPolicies(_ context.Context) ([]*domain.Policy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.allPolicies(false), nil
}

// ListEnabledPolicies 查询全部启用的策略。
func (m *MemoryStore) ListEnabledPolicies(_ context.Context) ([]*domain.Policy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.allPolicies(true), nil
}

func (m *MemoryStore) allPolicies(enabledOnly bool) []*domain.Policy {
	var result []*domain.Policy
	for _, policy := range m.policies {
		if enabledOnly && !policy.Enabled {
			continue
		}
		result = append(result, clonePolicy(policy))
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result
}

// AppendAudit 追加审计事件。
func (m *MemoryStore) AppendAudit(_ context.Context, event domain.AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audit[event.ReleaseID] = append(m.audit[event.ReleaseID], event)
	return nil
}

// ListAuditByRelease 查询某个发布的审计事件序列。
func (m *MemoryStore) ListAuditByRelease(_ context.Context, releaseID string) ([]domain.AuditEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.audit[releaseID]
	result := make([]domain.AuditEvent, len(items))
	copy(result, items)
	return result, nil
}

// AddSignoff 新增检查清单确认，重复项返回 domain.ErrDuplicate。
func (m *MemoryStore) AddSignoff(_ context.Context, signoff *domain.Signoff) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := signoffKey(signoff.ReleaseID, signoff.Item)
	if m.signoffIndex[key] {
		return domain.ErrDuplicate
	}
	m.signoffs[signoff.ReleaseID] = append(m.signoffs[signoff.ReleaseID], *signoff)
	m.signoffIndex[key] = true
	return nil
}

// ListSignoffsByRelease 查询某个发布的检查清单确认记录。
func (m *MemoryStore) ListSignoffsByRelease(_ context.Context, releaseID string) ([]domain.Signoff, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.signoffs[releaseID]
	result := make([]domain.Signoff, len(items))
	copy(result, items)
	return result, nil
}

// ---- 拷贝辅助，避免内部状态被外部意外修改 ----

func hashKey(releaseID, sha256 string) string {
	return releaseID + "\x00" + sha256
}

func reviewKey(releaseID, reviewer string) string {
	return releaseID + "\x00" + reviewer
}

func signoffKey(releaseID, item string) string {
	return releaseID + "\x00" + item
}

func cloneRelease(r *domain.Release) *domain.Release {
	copyValue := *r
	return &copyValue
}

func cloneEvidence(e *domain.Evidence) *domain.Evidence {
	copyValue := *e
	return &copyValue
}

func cloneApproval(a *domain.Approval) *domain.Approval {
	copyValue := *a
	return &copyValue
}

func clonePolicy(p *domain.Policy) *domain.Policy {
	copyValue := *p
	copyValue.Parameters.RequiredKinds = append([]domain.EvidenceKind(nil), p.Parameters.RequiredKinds...)
	copyValue.Parameters.ChecklistItems = append([]string(nil), p.Parameters.ChecklistItems...)
	return &copyValue
}
