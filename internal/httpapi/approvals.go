package httpapi

import (
	"fmt"
	"net/http"

	"releasegate/internal/domain"
	"releasegate/internal/service"
)

// handleAddApproval 处理审批提交。
func (s *Server) handleAddApproval(w http.ResponseWriter, r *http.Request) {
	var req addApprovalRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: 请求体格式错误", domain.ErrValidation))
		return
	}
	approval, err := s.svc.AddApproval(r.Context(), service.AddApprovalParams{
		ReleaseID: r.PathValue("id"),
		Reviewer:  req.Reviewer,
		Decision:  domain.Decision(req.Decision),
		Comment:   req.Comment,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newApprovalResponse(approval))
}

// handleListApprovals 处理审批列表查询。
func (s *Server) handleListApprovals(w http.ResponseWriter, r *http.Request) {
	approvals, err := s.svc.ListApprovals(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]approvalResponse, 0, len(approvals))
	for _, approval := range approvals {
		items = append(items, newApprovalResponse(approval))
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": items})
}
