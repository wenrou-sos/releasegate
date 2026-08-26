package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"releasegate/internal/domain"
)

// AddEvidenceParams 是上传证据的输入参数。
type AddEvidenceParams struct {
	ReleaseID   string
	Kind        domain.EvidenceKind
	Description string
	Content     string
	UploadedBy  string
}

// AddEvidence 上传证据，相同内容重复上传时幂等返回已存在。
func (s *Service) AddEvidence(ctx context.Context, params AddEvidenceParams) (*domain.Evidence, bool, error) {
	release, err := s.store.GetRelease(ctx, params.ReleaseID)
	if err != nil {
		return nil, false, err
	}
	if release.Status != domain.StatusDraft && release.Status != domain.StatusInReview {
		return nil, false, fmt.Errorf("%w: 发布处于「%s」，不能补充证据", domain.ErrInvalidState, release.Status.Label())
	}
	if !params.Kind.Valid() {
		return nil, false, fmt.Errorf("%w: 不支持的证据类别", domain.ErrValidation)
	}
	if strings.TrimSpace(params.Description) == "" {
		return nil, false, fmt.Errorf("%w: 证据描述不能为空", domain.ErrValidation)
	}
	if strings.TrimSpace(params.UploadedBy) == "" {
		return nil, false, fmt.Errorf("%w: 上传人不能为空", domain.ErrValidation)
	}

	hash := sha256Hex(params.Content)
	exists, err := s.store.HashExists(ctx, params.ReleaseID, hash)
	if err != nil {
		return nil, false, err
	}
	if exists {
		return nil, true, nil
	}

	evidence := &domain.Evidence{
		ID:          s.newID(),
		ReleaseID:   params.ReleaseID,
		Kind:        params.Kind,
		Description: params.Description,
		SHA256:      hash,
		UploadedBy:  params.UploadedBy,
		UploadedAt:  s.now(),
	}
	// 先持久化证据，成功后再写审计；任一步失败都向上返回错误，
	// 避免出现「业务写入失败但审计仍记录成功事件」或「审计存储不可用却返回成功」的不一致。
	if err := s.store.AddEvidence(ctx, evidence); err != nil {
		return nil, false, err
	}
	if err := s.recordAudit(ctx, params.UploadedBy, params.ReleaseID, domain.ActionEvidenceAdded,
		fmt.Sprintf("上传证据「%s」", params.Kind.Label())); err != nil {
		return nil, false, err
	}
	return evidence, false, nil
}

// ListEvidence 查询某个发布的全部证据。
func (s *Service) ListEvidence(ctx context.Context, releaseID string) ([]*domain.Evidence, error) {
	return s.store.ListEvidenceByRelease(ctx, releaseID)
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
