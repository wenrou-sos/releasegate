package service

import (
	"context"

	"releasegate/internal/domain"
)

// ListAudit 查询某个发布的审计事件序列。
func (s *Service) ListAudit(ctx context.Context, releaseID string) ([]domain.AuditEvent, error) {
	return s.store.ListAuditByRelease(ctx, releaseID)
}
