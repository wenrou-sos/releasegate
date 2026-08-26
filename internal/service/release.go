package service

import (
	"context"
	"fmt"
	"time"

	"releasegate/internal/domain"
	"releasegate/internal/store"
)

// CreateReleaseParams 是创建发布的输入参数。
type CreateReleaseParams struct {
	Name        string
	Version     string
	Project     string
	Description string
	Owner       string
	WindowStart time.Time
	WindowEnd   time.Time
}

// CreateRelease 创建草稿状态的发布。
func (s *Service) CreateRelease(ctx context.Context, actor string, params CreateReleaseParams) (*domain.Release, error) {
	if params.WindowStart.IsZero() || params.WindowEnd.IsZero() {
		return nil, fmt.Errorf("%w: 发布窗口的起止时间必须完整", domain.ErrValidation)
	}
	if !params.WindowEnd.After(params.WindowStart) {
		return nil, fmt.Errorf("%w: 发布窗口的结束时间必须晚于开始时间", domain.ErrValidation)
	}
	if err := domain.ValidateReleaseFields(domain.CreateReleaseInput{
		Name:        params.Name,
		Version:     params.Version,
		Project:     params.Project,
		Description: params.Description,
		Owner:       params.Owner,
	}); err != nil {
		return nil, err
	}

	now := s.now()
	release := &domain.Release{
		ID:          s.newID(),
		Name:        params.Name,
		Version:     params.Version,
		Project:     params.Project,
		Description: params.Description,
		Owner:       params.Owner,
		Status:      domain.StatusDraft,
		WindowStart: params.WindowStart,
		WindowEnd:   params.WindowEnd,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateRelease(ctx, release); err != nil {
		return nil, err
	}
	if err := s.recordAudit(ctx, actor, release.ID, domain.ActionCreated, fmt.Sprintf("创建发布 %s v%s", release.Name, release.Version)); err != nil {
		return nil, err
	}
	return release, nil
}

// GetRelease 按 ID 查询发布。
func (s *Service) GetRelease(ctx context.Context, id string) (*domain.Release, error) {
	return s.store.GetRelease(ctx, id)
}

// ListReleases 按过滤条件查询发布列表。
func (s *Service) ListReleases(ctx context.Context, filter store.ReleaseFilter) ([]*domain.Release, error) {
	return s.store.ListReleases(ctx, filter)
}

// Submit 将草稿发布提交评审。
func (s *Service) Submit(ctx context.Context, actor, id string) (*domain.Release, error) {
	return s.transition(ctx, actor, id, domain.StatusInReview, domain.ActionSubmitted, "提交评审")
}

// Cancel 取消发布。
func (s *Service) Cancel(ctx context.Context, actor, id string) (*domain.Release, error) {
	return s.transition(ctx, actor, id, domain.StatusCancelled, domain.ActionCancelled, "取消发布")
}

// DeployComplete 标记部署完成。
func (s *Service) DeployComplete(ctx context.Context, actor, id string) (*domain.Release, error) {
	return s.transition(ctx, actor, id, domain.StatusDeployed, domain.ActionDeployCompleted, "部署完成")
}

// Verify 标记上线后验证通过。
func (s *Service) Verify(ctx context.Context, actor, id string) (*domain.Release, error) {
	return s.transition(ctx, actor, id, domain.StatusVerified, domain.ActionVerified, "验证通过")
}

// Rollback 将发布回滚。
func (s *Service) Rollback(ctx context.Context, actor, id string) (*domain.Release, error) {
	return s.transition(ctx, actor, id, domain.StatusRolledBack, domain.ActionRolledBack, "回滚发布")
}

// Deploy 开始部署：要求发布已批准且满足部署门禁（发布窗口）。
func (s *Service) Deploy(ctx context.Context, actor, id string) (*domain.Release, error) {
	release, err := s.store.GetRelease(ctx, id)
	if err != nil {
		return nil, err
	}
	if release.Status != domain.StatusApproved {
		return nil, fmt.Errorf("%w: 只有已批准的发布才能部署", domain.ErrInvalidState)
	}

	policies, err := s.store.ListEnabledPolicies(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := s.collectFacts(ctx, release)
	if err != nil {
		return nil, err
	}
	result := s.engine.Evaluate(filterPolicies(policies, deployGateKinds), facts)
	if !result.Passed {
		return nil, gateError(result)
	}

	return s.transition(ctx, actor, id, domain.StatusDeploying, domain.ActionDeployStarted, "开始部署")
}

// transition 执行一次受状态机约束的迁移并记录审计。
//
// 同一条发布的并发重复操作会在此串行化，从而遵循与连续重复操作相同的状态规则：
// 第二个到达的请求会读到已迁移后的状态，因 CanTransitionTo 不满足而失败，
// 不会产生重复的成功结果，也不会产生重复的状态迁移审计记录。
func (s *Service) transition(ctx context.Context, actor, id string, target domain.Status, action, detail string) (*domain.Release, error) {
	mu := s.lockFor(id)
	mu.Lock()
	defer mu.Unlock()

	release, err := s.store.GetRelease(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := release.Transition(target, s.now()); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRelease(ctx, release); err != nil {
		return nil, err
	}
	if err := s.recordAudit(ctx, actor, id, action, detail); err != nil {
		return nil, err
	}
	return release, nil
}
