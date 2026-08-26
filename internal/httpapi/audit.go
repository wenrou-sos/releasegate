package httpapi

import "net/http"

// handleListAudit 处理审计事件查询。
func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	events, err := s.svc.ListAudit(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]auditResponse, 0, len(events))
	for _, event := range events {
		items = append(items, newAuditResponse(event))
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": items})
}
