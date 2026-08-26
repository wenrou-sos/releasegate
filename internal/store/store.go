// Package store 定义持久化边界，并提供 SQLite 与内存两种实现。
package store

import (
	"context"

	"releasegate/internal/domain"
)

// ReleaseFilter 描述发布列表的过滤条件，零值表示不过滤。
type ReleaseFilter struct {
	Status  domain.Status
	Project string
}

// ReleaseStore 持久化发布实体。
type ReleaseStore interface {
	CreateRelease(ctx context.Context, release *domain.Release) error
	GetRelease(ctx context.Context, id string) (*domain.Release, error)
	ListReleases(ctx context.Context, filter ReleaseFilter) ([]*domain.Release, error)
	UpdateRelease(ctx context.Context, release *domain.Release) error
}

// EvidenceStore 持久化证据实体。
type EvidenceStore interface {
	AddEvidence(ctx context.Context, evidence *domain.Evidence) error
	ListEvidenceByRelease(ctx context.Context, releaseID string) ([]*domain.Evidence, error)
	HashExists(ctx context.Context, releaseID, sha256 string) (bool, error)
}

// ApprovalStore 持久化审批实体。
type ApprovalStore interface {
	AddApproval(ctx context.Context, approval *domain.Approval) error
	ListApprovalsByRelease(ctx context.Context, releaseID string) ([]*domain.Approval, error)
	ReviewerDecided(ctx context.Context, releaseID, reviewer string) (bool, error)
}

// PolicyStore 持久化策略实体。
type PolicyStore interface {
	UpsertPolicy(ctx context.Context, policy *domain.Policy) error
	GetPolicy(ctx context.Context, id string) (*domain.Policy, error)
	ListPolicies(ctx context.Context) ([]*domain.Policy, error)
	ListEnabledPolicies(ctx context.Context) ([]*domain.Policy, error)
}

// AuditStore 持久化审计事件。
type AuditStore interface {
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
	ListAuditByRelease(ctx context.Context, releaseID string) ([]domain.AuditEvent, error)
}

// SignoffStore 持久化检查清单确认记录。
type SignoffStore interface {
	AddSignoff(ctx context.Context, signoff *domain.Signoff) error
	ListSignoffsByRelease(ctx context.Context, releaseID string) ([]domain.Signoff, error)
}

// Store 聚合全部持久化能力，Close 用于释放底层资源。
type Store interface {
	ReleaseStore
	EvidenceStore
	ApprovalStore
	PolicyStore
	AuditStore
	SignoffStore
	Close() error
}
