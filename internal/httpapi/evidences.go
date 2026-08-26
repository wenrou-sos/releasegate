package httpapi

import (
	"fmt"
	"net/http"

	"releasegate/internal/domain"
	"releasegate/internal/service"
)

// handleAddEvidence 处理证据上传。
func (s *Server) handleAddEvidence(w http.ResponseWriter, r *http.Request) {
	var req addEvidenceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: 请求体格式错误", domain.ErrValidation))
		return
	}
	evidence, existed, err := s.svc.AddEvidence(r.Context(), service.AddEvidenceParams{
		ReleaseID:   r.PathValue("id"),
		Kind:        domain.EvidenceKind(req.Kind),
		Description: req.Description,
		Content:     req.Content,
		UploadedBy:  req.UploadedBy,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	if existed {
		writeJSON(w, http.StatusOK, map[string]any{"existed": true})
		return
	}
	writeJSON(w, http.StatusCreated, newEvidenceResponse(evidence))
}

// handleListEvidence 处理证据列表查询。
func (s *Server) handleListEvidence(w http.ResponseWriter, r *http.Request) {
	evidences, err := s.svc.ListEvidence(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]evidenceResponse, 0, len(evidences))
	for _, evidence := range evidences {
		items = append(items, newEvidenceResponse(evidence))
	}
	writeJSON(w, http.StatusOK, map[string]any{"evidences": items})
}
