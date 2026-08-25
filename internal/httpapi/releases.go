package httpapi

import (
	"context"
	"fmt"
	"net/http"

	"releasegate/internal/domain"
	"releasegate/internal/service"
	"releasegate/internal/store"
)

// handleCreateRelease 处理创建发布请求。
func (s *Server) handleCreateRelease(w http.ResponseWriter, r *http.Request) {
	var req createReleaseRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: 请求体格式错误", domain.ErrValidation))
		return
	}
	start, err := parseTimeValue(req.WindowStart)
	if err != nil {
		writeError(w, fmt.Errorf("%w: 发布窗口开始时间格式错误", domain.ErrValidation))
		return
	}
	end, err := parseTimeValue(req.WindowEnd)
	if err != nil {
		writeError(w, fmt.Errorf("%w: 发布窗口结束时间格式错误", domain.ErrValidation))
		return
	}

	release, err := s.svc.CreateRelease(r.Context(), actorOf(r), service.CreateReleaseParams{
		Name:        req.Name,
		Version:     req.Version,
		Project:     req.Project,
		Description: req.Description,
		Owner:       req.Owner,
		WindowStart: start,
		WindowEnd:   end,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newReleaseResponse(release))
}

// handleListReleases 处理发布列表查询。
func (s *Server) handleListReleases(w http.ResponseWriter, r *http.Request) {
	filter := store.ReleaseFilter{
		Status:  domain.Status(r.URL.Query().Get("status")),
		Project: r.URL.Query().Get("project"),
	}
	releases, err := s.svc.ListReleases(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]releaseResponse, 0, len(releases))
	for _, release := range releases {
		items = append(items, newReleaseResponse(release))
	}
	writeJSON(w, http.StatusOK, map[string]any{"releases": items})
}

// handleGetRelease 处理发布详情查询。
func (s *Server) handleGetRelease(w http.ResponseWriter, r *http.Request) {
	release, err := s.svc.GetRelease(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newReleaseResponse(release))
}

// handleSubmit 处理提交评审。
func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	s.applyReleaseAction(w, r, s.svc.Submit)
}

// handleCancel 处理取消发布。
func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	s.applyReleaseAction(w, r, s.svc.Cancel)
}

// handleDeploy 处理开始部署。
func (s *Server) handleDeploy(w http.ResponseWriter, r *http.Request) {
	s.applyReleaseAction(w, r, s.svc.Deploy)
}

// handleDeployComplete 处理部署完成。
func (s *Server) handleDeployComplete(w http.ResponseWriter, r *http.Request) {
	s.applyReleaseAction(w, r, s.svc.DeployComplete)
}

// handleVerify 处理验证通过。
func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	s.applyReleaseAction(w, r, s.svc.Verify)
}

// handleRollback 处理回滚。
func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	s.applyReleaseAction(w, r, s.svc.Rollback)
}

// applyReleaseAction 统一执行针对单个发布的动作。
func (s *Server) applyReleaseAction(w http.ResponseWriter, r *http.Request, action func(ctx context.Context, actor, id string) (*domain.Release, error)) {
	release, err := action(r.Context(), actorOf(r), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newReleaseResponse(release))
}

// handleEvaluate 处理策略评估。
func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	release, result, err := s.svc.EvaluateRelease(r.Context(), actorOf(r), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	violations := make([]map[string]string, 0, len(result.Violations))
	for _, v := range result.Violations {
		violations = append(violations, map[string]string{
			"policy_id":   v.PolicyID,
			"policy_name": v.PolicyName,
			"kind":        string(v.Kind),
			"reason":      v.Reason,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"release": newReleaseResponse(release),
		"evaluation": map[string]any{
			"passed":     result.Passed,
			"violations": violations,
		},
	})
}
