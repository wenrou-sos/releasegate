package service

import (
	"context"
	"fmt"
	"strings"

	"releasegate/internal/domain"
)

// CompleteChecklistItemParams 是完成检查项的输入参数。
type CompleteChecklistItemParams struct {
	ReleaseID string
	Item      string
	By        string
}

// CompleteChecklistItem 完成检查清单中的某一项。
func (s *Service) CompleteChecklistItem(ctx context.Context, params CompleteChecklistItemParams) (*domain.Signoff, error) {
	release, err := s.store.GetRelease(ctx, params.ReleaseID)
	if err != nil {
		return nil, err
	}
	if release.Status != domain.StatusDraft && release.Status != domain.StatusInReview {
		return nil, fmt.Errorf("%w: 发布处于「%s」，不能完成检查项", domain.ErrInvalidState, release.Status.Label())
	}
	if strings.TrimSpace(params.Item) == "" {
		return nil, fmt.Errorf("%w: 检查项不能为空", domain.ErrValidation)
	}
	if strings.TrimSpace(params.By) == "" {
		return nil, fmt.Errorf("%w: 确认人不能为空", domain.ErrValidation)
	}

	existing, err := s.store.ListSignoffsByRelease(ctx, params.ReleaseID)
	if err != nil {
		return nil, err
	}
	for _, item := range existing {
		if item.Item == params.Item {
			return nil, fmt.Errorf("%w: 检查项「%s」已完成", domain.ErrConflict, params.Item)
		}
	}

	signoff := &domain.Signoff{
		ReleaseID: params.ReleaseID,
		Item:      params.Item,
		By:        params.By,
		At:        s.now(),
	}
	// 先持久化检查项确认，成功后再写审计；任一步失败都向上返回错误，
	// 避免出现「业务写入失败但审计仍记录成功事件」或「审计存储不可用却返回成功」的不一致。
	if err := s.store.AddSignoff(ctx, signoff); err != nil {
		return nil, err
	}
	if err := s.recordAudit(ctx, params.By, params.ReleaseID, domain.ActionChecklistSigned,
		fmt.Sprintf("完成检查项「%s」", params.Item)); err != nil {
		return nil, err
	}
	return signoff, nil
}

// ListChecklist 查询某个发布的检查项完成情况。
func (s *Service) ListChecklist(ctx context.Context, releaseID string) ([]domain.Signoff, error) {
	return s.store.ListSignoffsByRelease(ctx, releaseID)
}
