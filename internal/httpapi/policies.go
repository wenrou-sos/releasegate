package httpapi

import (
	"fmt"
	"net/http"

	"releasegate/internal/domain"
	"releasegate/internal/service"
)

// handleUpsertPolicy 处理策略创建或更新。
func (s *Server) handleUpsertPolicy(w http.ResponseWriter, r *http.Request) {
	var req upsertPolicyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: 请求体格式错误", domain.ErrValidation))
		return
	}
	params := service.UpsertPolicyParams{
		ID:      req.ID,
		Name:    req.Name,
		Kind:    domain.PolicyKind(req.Kind),
		Enabled: req.Enabled,
	}
	params.Parameters.RequiredApprovers = req.RequiredApprovers
	params.Parameters.RequiredKinds = make([]domain.EvidenceKind, 0, len(req.RequiredKinds))
	for _, kind := range req.RequiredKinds {
		params.Parameters.RequiredKinds = append(params.Parameters.RequiredKinds, domain.EvidenceKind(kind))
	}
	params.Parameters.ChecklistItems = req.ChecklistItems

	policy, err := s.svc.UpsertPolicy(r.Context(), actorOf(r), params)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPolicyResponse(policy))
}

// handleListPolicies 处理策略列表查询。
func (s *Server) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := s.svc.ListPolicies(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]policyResponse, 0, len(policies))
	for _, policy := range policies {
		items = append(items, newPolicyResponse(policy))
	}
	writeJSON(w, http.StatusOK, map[string]any{"policies": items})
}
