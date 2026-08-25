package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"releasegate/internal/domain"
)

// errorResponse 是统一的错误返回结构。
type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeJSON 以指定状态码写出 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError 将领域错误映射为 HTTP 状态码与中文消息。
func writeError(w http.ResponseWriter, err error) {
	status, code := mapError(err)
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: err.Error()}})
}

// mapError 把领域错误归类为 HTTP 语义。
func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrInvalidState):
		return http.StatusBadRequest, "invalid_state"
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest, "validation_error"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrDuplicate):
		return http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrPolicyNotSatisfied):
		return http.StatusConflict, "policy_not_satisfied"
	case errors.Is(err, domain.ErrReleaseWindowClosed):
		return http.StatusConflict, "window_closed"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}
