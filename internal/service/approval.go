package service

import (
	"context"
	"fmt"
	"strings"

	"releasegate/internal/domain"
)

// AddApprovalParams 是提交审批的输入参数。
type AddApprovalParams struct {
	ReleaseID string
	Reviewer  string
	Decision  domain.Decision
	Comment   string
}

// AddApproval 记录评审人的结论，必要时推进发布状态。
func (s *Service) AddApproval(ctx context.Context, params AddApprovalParams) (*domain.Approval, error) {
	release, err := s.store.GetRelease(ctx, params.ReleaseID)
	if err != nil {
		return nil, err
	}
	if release.Status != domain.StatusInReview {
		return nil, fmt.Errorf("%w: 只有评审中的发布可以审批", domain.ErrInvalidState)
	}
	if !params.Decision.Valid() {
		return nil, fmt.Errorf("%w: 审批结论必须为批准或拒绝", domain.ErrValidation)
	}
	if strings.TrimSpace(params.Reviewer) == "" {
		return nil, fmt.Errorf("%w: 评审人不能为空", domain.ErrValidation)
	}

	decided, err := s.store.ReviewerDecided(ctx, params.ReleaseID, params.Reviewer)
	if err != nil {
		return nil, err
	}
	if decided {
		return nil, fmt.Errorf("%w: 评审人「%s」已给出结论", domain.ErrConflict, params.Reviewer)
	}

	approval := &domain.Approval{
		ID:        s.newID(),
		ReleaseID: params.ReleaseID,
		Reviewer:  params.Reviewer,
		Decision:  params.Decision,
		Comment:   params.Comment,
		CreatedAt: s.now(),
	}
	if err := s.store.AddApproval(ctx, approval); err != nil {
		return nil, err
	}

	if params.Decision == domain.DecisionRejected {
		if _, err := s.transition(ctx, params.Reviewer, params.ReleaseID, domain.StatusRejected, domain.ActionRejected, "评审拒绝"); err != nil {
			return nil, err
		}
		return approval, nil
	}

	policies, err := s.store.ListEnabledPolicies(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := s.collectFacts(ctx, release)
	if err != nil {
		return nil, err
	}
	result := s.engine.Evaluate(filterPolicies(policies, approvalGateKinds), facts)
	if result.Passed {
		if _, err := s.transition(ctx, params.Reviewer, params.ReleaseID, domain.StatusApproved, domain.ActionApproved, "评审批准并通过门禁"); err != nil {
			return nil, err
		}
		return approval, nil
	}

	if err := s.recordAudit(ctx, params.Reviewer, params.ReleaseID, domain.ActionApprovalAdded,
		"已批准，等待满足剩余门禁"); err != nil {
		return nil, err
	}
	return approval, nil
}

// ListApprovals 查询某个发布的全部审批。
func (s *Service) ListApprovals(ctx context.Context, releaseID string) ([]*domain.Approval, error) {
	return s.store.ListApprovalsByRelease(ctx, releaseID)
}
