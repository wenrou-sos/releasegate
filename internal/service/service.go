// Package service 编排发布、证据、审批、策略与审计等用例，
// 是领域规则与外部传输层之间的应用层。
package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"releasegate/internal/clock"
	"releasegate/internal/domain"
	"releasegate/internal/policy"
	"releasegate/internal/store"
)

// approvalGateKinds 是审批门禁涉及的策略类别。
var approvalGateKinds = map[domain.PolicyKind]bool{
	domain.PolicyRequiredEvidence: true,
	domain.PolicyApprovalQuorum:   true,
	domain.PolicyChecklist:        true,
}

// deployGateKinds 是部署门禁涉及的策略类别。
var deployGateKinds = map[domain.PolicyKind]bool{
	domain.PolicyDeployWindow: true,
}

// Service 承载全部用例，依赖存储、策略引擎与时钟。
type Service struct {
	store  store.Store
	engine *policy.Engine
	clock  clock.Clock

	// transitionMu 守护每个发布的 read-modify-write 迁移。
	// 同一条发布的并发重复操作会在此处串行化，
	// 使其遵循与连续重复操作相同的状态规则，避免产生重复的成功结果或重复的状态迁移审计记录。
	transitionMu   sync.Mutex
	transitionLocks map[string]*sync.Mutex
}

// New 构造服务。
func New(st store.Store, c clock.Clock) *Service {
	return &Service{
		store:          st,
		engine:         policy.NewEngine(),
		clock:          c,
		transitionLocks: make(map[string]*sync.Mutex),
	}
}

// lockFor 返回某个发布专属的迁移锁，按需懒创建。
// 调用方必须 defer 解锁返回的互斥量。
func (s *Service) lockFor(releaseID string) *sync.Mutex {
	s.transitionMu.Lock()
	defer s.transitionMu.Unlock()
	mu, ok := s.transitionLocks[releaseID]
	if !ok {
		mu = &sync.Mutex{}
		s.transitionLocks[releaseID] = mu
	}
	return mu
}

func (s *Service) newID() string {
	return uuid.NewString()
}

func (s *Service) now() time.Time {
	return s.clock.Now()
}

// recordAudit 写入一条审计事件，失败会向上传播以保证可追溯性。
func (s *Service) recordAudit(ctx context.Context, actor, releaseID, action, detail string) error {
	return s.store.AppendAudit(ctx, domain.AuditEvent{
		ID:        s.newID(),
		ReleaseID: releaseID,
		Actor:     actor,
		Action:    action,
		Detail:    detail,
		CreatedAt: s.now(),
	})
}

// collectFacts 汇集评估发布所需的全部事实。
func (s *Service) collectFacts(ctx context.Context, release *domain.Release) (policy.Facts, error) {
	evidences, err := s.store.ListEvidenceByRelease(ctx, release.ID)
	if err != nil {
		return policy.Facts{}, err
	}
	approvals, err := s.store.ListApprovalsByRelease(ctx, release.ID)
	if err != nil {
		return policy.Facts{}, err
	}
	signoffs, err := s.store.ListSignoffsByRelease(ctx, release.ID)
	if err != nil {
		return policy.Facts{}, err
	}

	seen := make(map[domain.EvidenceKind]bool)
	var kinds []domain.EvidenceKind
	for _, evidence := range evidences {
		if !seen[evidence.Kind] {
			seen[evidence.Kind] = true
			kinds = append(kinds, evidence.Kind)
		}
	}

	approvingReviewers := 0
	for _, approval := range approvals {
		if approval.Decision == domain.DecisionApproved {
			approvingReviewers++
		}
	}

	var checklistDone []string
	for _, signoff := range signoffs {
		checklistDone = append(checklistDone, signoff.Item)
	}

	return policy.Facts{
		EvidenceKinds:      kinds,
		ApprovingReviewers: approvingReviewers,
		Now:                s.now(),
		WindowStart:        release.WindowStart,
		WindowEnd:          release.WindowEnd,
		ChecklistSignoffs:  checklistDone,
	}, nil
}

// filterPolicies 按类别集合过滤策略。
func filterPolicies(policies []*domain.Policy, kinds map[domain.PolicyKind]bool) []domain.Policy {
	var result []domain.Policy
	for _, p := range policies {
		if kinds[p.Kind] {
			result = append(result, *p)
		}
	}
	return result
}

// derefPolicies 将指针切片解引用为值切片。
func derefPolicies(policies []*domain.Policy) []domain.Policy {
	result := make([]domain.Policy, 0, len(policies))
	for _, p := range policies {
		result = append(result, *p)
	}
	return result
}

// summarizeViolations 将违规原因拼成单行中文描述。
func summarizeViolations(result policy.Result) string {
	reasons := make([]string, 0, len(result.Violations))
	for _, v := range result.Violations {
		reasons = append(reasons, v.Reason)
	}
	return strings.Join(reasons, "；")
}

// gateError 用统一格式包装门禁未通过的领域错误。
func gateError(result policy.Result) error {
	return fmt.Errorf("%w: %s", domain.ErrPolicyNotSatisfied, summarizeViolations(result))
}
