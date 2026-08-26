package httpapi

import (
	"fmt"
	"net/http"

	"releasegate/internal/domain"
	"releasegate/internal/service"
)

// handleCompleteChecklist 处理完成检查项。
func (s *Server) handleCompleteChecklist(w http.ResponseWriter, r *http.Request) {
	var req completeChecklistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: 请求体格式错误", domain.ErrValidation))
		return
	}
	signoff, err := s.svc.CompleteChecklistItem(r.Context(), service.CompleteChecklistItemParams{
		ReleaseID: r.PathValue("id"),
		Item:      req.Item,
		By:        req.By,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newSignoffResponse(*signoff))
}

// handleListChecklist 处理检查项完成情况查询。
func (s *Server) handleListChecklist(w http.ResponseWriter, r *http.Request) {
	signoffs, err := s.svc.ListChecklist(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]signoffResponse, 0, len(signoffs))
	for _, signoff := range signoffs {
		items = append(items, newSignoffResponse(signoff))
	}
	writeJSON(w, http.StatusOK, map[string]any{"signoffs": items})
}
