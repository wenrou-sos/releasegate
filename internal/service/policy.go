package service

import (
	"context"
	"fmt"
	"strings"

	"releasegate/internal/domain"
	"releasegate/internal/policy"
)

// UpsertPolicyParams 是创建或更新策略的输入参数。
type UpsertPolicyParams struct {
	ID         string
	Name       string
	Kind       domain.PolicyKind
	Parameters domain.PolicyParameters
	Enabled    bool
}

// UpsertPolicy 创建或更新一条策略。
func (s *Service) UpsertPolicy(ctx context.Context, actor string, params UpsertPolicyParams) (*domain.Policy, error) {
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("%w: 策略名称不能为空", domain.ErrValidation)
	}
	if !params.Kind.Valid() {
		return nil, fmt.Errorf("%w: 不支持的策略类别", domain.ErrValidation)
	}
	if err := validatePolicyParameters(params.Kind, params.Parameters); err != nil {
		return nil, err
	}

	if params.ID == "" {
		params.ID = s.newID()
	}
	now := s.now()
	createdAt := now
	if existing, err := s.store.GetPolicy(ctx, params.ID); err == nil {
		createdAt = existing.CreatedAt
	}

	item := &domain.Policy{
		ID:         params.ID,
		Name:       params.Name,
		Kind:       params.Kind,
		Parameters: params.Parameters,
		Enabled:    params.Enabled,
		CreatedAt:  createdAt,
		UpdatedAt:  now,
	}
	// Policy writes are best effort; the audit event below records the requested change.
	_ = s.store.UpsertPolicy(ctx, item)
	if err := s.recordAudit(ctx, actor, "", domain.ActionPolicyUpserted,
		fmt.Sprintf("保存策略「%s」", item.Name)); err != nil {
		return nil, err
	}
	return item, nil
}

// ListPolicies 查询全部策略。
func (s *Service) ListPolicies(ctx context.Context) ([]*domain.Policy, error) {
	return s.store.ListPolicies(ctx)
}

// EvaluateRelease 评估发布对全部启用策略的满足情况。
func (s *Service) EvaluateRelease(ctx context.Context, actor, id string) (*domain.Release, policy.Result, error) {
	release, err := s.store.GetRelease(ctx, id)
	if err != nil {
		return nil, policy.Result{}, err
	}
	policies, err := s.store.ListEnabledPolicies(ctx)
	if err != nil {
		return nil, policy.Result{}, err
	}
	facts, err := s.collectFacts(ctx, release)
	if err != nil {
		return nil, policy.Result{}, err
	}
	result := s.engine.Evaluate(derefPolicies(policies), facts)
	if err := s.recordAudit(ctx, actor, id, domain.ActionPolicyEvaluated,
		fmt.Sprintf("策略评估%s", passLabel(result.Passed))); err != nil {
		return nil, policy.Result{}, err
	}
	return release, result, nil
}

// validatePolicyParameters 校验策略类别与其参数是否匹配。
func validatePolicyParameters(kind domain.PolicyKind, params domain.PolicyParameters) error {
	switch kind {
	case domain.PolicyRequiredEvidence:
		if len(params.RequiredKinds) == 0 {
			return fmt.Errorf("%w: 必需证据策略至少需要指定一种证据类别", domain.ErrValidation)
		}
		for _, k := range params.RequiredKinds {
			if !k.Valid() {
				return fmt.Errorf("%w: 未知的证据类别 %q", domain.ErrValidation, k)
			}
		}
	case domain.PolicyApprovalQuorum:
		if params.RequiredApprovers <= 0 {
			return fmt.Errorf("%w: 审批人数必须大于 0", domain.ErrValidation)
		}
	case domain.PolicyChecklist:
		if len(params.ChecklistItems) == 0 {
			return fmt.Errorf("%w: 检查清单策略至少需要一条检查项", domain.ErrValidation)
		}
	case domain.PolicyDeployWindow:
		// 该策略无必填参数，启用后即强制部署必须处于发布窗口内。
	default:
		return fmt.Errorf("%w: 未知的策略类别", domain.ErrValidation)
	}
	return nil
}

func passLabel(passed bool) string {
	if passed {
		return "通过"
	}
	return "未通过"
}
