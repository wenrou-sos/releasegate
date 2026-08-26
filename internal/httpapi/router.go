package httpapi

import "net/http"

// routes 注册全部路由。
func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)

	mux.HandleFunc("POST /api/v1/releases", s.handleCreateRelease)
	mux.HandleFunc("GET /api/v1/releases", s.handleListReleases)
	mux.HandleFunc("GET /api/v1/releases/{id}", s.handleGetRelease)
	mux.HandleFunc("POST /api/v1/releases/{id}/submit", s.handleSubmit)
	mux.HandleFunc("POST /api/v1/releases/{id}/cancel", s.handleCancel)
	mux.HandleFunc("POST /api/v1/releases/{id}/deploy", s.handleDeploy)
	mux.HandleFunc("POST /api/v1/releases/{id}/deploy-complete", s.handleDeployComplete)
	mux.HandleFunc("POST /api/v1/releases/{id}/verify", s.handleVerify)
	mux.HandleFunc("POST /api/v1/releases/{id}/rollback", s.handleRollback)
	mux.HandleFunc("POST /api/v1/releases/{id}/evaluate", s.handleEvaluate)

	mux.HandleFunc("POST /api/v1/releases/{id}/evidences", s.handleAddEvidence)
	mux.HandleFunc("GET /api/v1/releases/{id}/evidences", s.handleListEvidence)
	mux.HandleFunc("POST /api/v1/releases/{id}/approvals", s.handleAddApproval)
	mux.HandleFunc("GET /api/v1/releases/{id}/approvals", s.handleListApprovals)
	mux.HandleFunc("POST /api/v1/releases/{id}/checklist", s.handleCompleteChecklist)
	mux.HandleFunc("GET /api/v1/releases/{id}/checklist", s.handleListChecklist)
	mux.HandleFunc("GET /api/v1/releases/{id}/audit", s.handleListAudit)

	mux.HandleFunc("POST /api/v1/policies", s.handleUpsertPolicy)
	mux.HandleFunc("GET /api/v1/policies", s.handleListPolicies)
}
