package httpapi

import (
	"time"

	"releasegate/internal/domain"
)

// ---- 请求 DTO ----

type createReleaseRequest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Project     string `json:"project"`
	Description string `json:"description"`
	Owner       string `json:"owner"`
	WindowStart string `json:"window_start"`
	WindowEnd   string `json:"window_end"`
}

type addEvidenceRequest struct {
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Content     string `json:"content"`
	UploadedBy  string `json:"uploaded_by"`
}

type addApprovalRequest struct {
	Reviewer string `json:"reviewer"`
	Decision string `json:"decision"`
	Comment  string `json:"comment"`
}

type completeChecklistRequest struct {
	Item string `json:"item"`
	By   string `json:"by"`
}

type upsertPolicyRequest struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Kind              string   `json:"kind"`
	RequiredKinds     []string `json:"required_kinds"`
	RequiredApprovers int      `json:"required_approvers"`
	ChecklistItems    []string `json:"checklist_items"`
	Enabled           bool     `json:"enabled"`
}

// ---- 响应 DTO ----

type releaseResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Project     string    `json:"project"`
	Description string    `json:"description"`
	Owner       string    `json:"owner"`
	Status      string    `json:"status"`
	StatusLabel string    `json:"status_label"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type evidenceResponse struct {
	ID          string    `json:"id"`
	ReleaseID   string    `json:"release_id"`
	Kind        string    `json:"kind"`
	KindLabel   string    `json:"kind_label"`
	Description string    `json:"description"`
	SHA256      string    `json:"sha256"`
	UploadedBy  string    `json:"uploaded_by"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

type approvalResponse struct {
	ID            string    `json:"id"`
	ReleaseID     string    `json:"release_id"`
	Reviewer      string    `json:"reviewer"`
	Decision      string    `json:"decision"`
	DecisionLabel string    `json:"decision_label"`
	Comment       string    `json:"comment"`
	CreatedAt     time.Time `json:"created_at"`
}

type policyResponse struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	Kind       string                  `json:"kind"`
	KindLabel  string                  `json:"kind_label"`
	Parameters domain.PolicyParameters `json:"parameters"`
	Enabled    bool                    `json:"enabled"`
	CreatedAt  time.Time               `json:"created_at"`
	UpdatedAt  time.Time               `json:"updated_at"`
}

type auditResponse struct {
	ID        string    `json:"id"`
	ReleaseID string    `json:"release_id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

type signoffResponse struct {
	ReleaseID string    `json:"release_id"`
	Item      string    `json:"item"`
	By        string    `json:"by"`
	At        time.Time `json:"at"`
}

// ---- 转换函数 ----

func newReleaseResponse(r *domain.Release) releaseResponse {
	return releaseResponse{
		ID:          r.ID,
		Name:        r.Name,
		Version:     r.Version,
		Project:     r.Project,
		Description: r.Description,
		Owner:       r.Owner,
		Status:      string(r.Status),
		StatusLabel: r.Status.Label(),
		WindowStart: r.WindowStart,
		WindowEnd:   r.WindowEnd,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func newEvidenceResponse(e *domain.Evidence) evidenceResponse {
	return evidenceResponse{
		ID:          e.ID,
		ReleaseID:   e.ReleaseID,
		Kind:        string(e.Kind),
		KindLabel:   e.Kind.Label(),
		Description: e.Description,
		SHA256:      e.SHA256,
		UploadedBy:  e.UploadedBy,
		UploadedAt:  e.UploadedAt,
	}
}

func newApprovalResponse(a *domain.Approval) approvalResponse {
	return approvalResponse{
		ID:            a.ID,
		ReleaseID:     a.ReleaseID,
		Reviewer:      a.Reviewer,
		Decision:      string(a.Decision),
		DecisionLabel: a.Decision.Label(),
		Comment:       a.Comment,
		CreatedAt:     a.CreatedAt,
	}
}

func newPolicyResponse(p *domain.Policy) policyResponse {
	return policyResponse{
		ID:         p.ID,
		Name:       p.Name,
		Kind:       string(p.Kind),
		KindLabel:  p.Kind.Label(),
		Parameters: p.Parameters,
		Enabled:    p.Enabled,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

func newAuditResponse(e domain.AuditEvent) auditResponse {
	return auditResponse{
		ID:        e.ID,
		ReleaseID: e.ReleaseID,
		Actor:     e.Actor,
		Action:    e.Action,
		Detail:    e.Detail,
		CreatedAt: e.CreatedAt,
	}
}

func newSignoffResponse(s domain.Signoff) signoffResponse {
	return signoffResponse{
		ReleaseID: s.ReleaseID,
		Item:      s.Item,
		By:        s.By,
		At:        s.At,
	}
}
