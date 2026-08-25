package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"releasegate/internal/clock"
	"releasegate/internal/service"
	"releasegate/internal/store"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	now := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	svc := service.New(store.NewMemoryStore(), clock.Fixed{Value: now})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := NewServer(svc, logger, ":0")
	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func doJSON(t *testing.T, method, url string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	if resp.Body != nil {
		_ = json.NewDecoder(resp.Body).Decode(&decoded)
	}
	return resp, decoded
}

func TestHealth(t *testing.T) {
	ts := newTestServer(t)
	resp, body := doJSON(t, http.MethodGet, ts.URL+"/healthz", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if body["status"] != "ok" {
		t.Fatalf("body = %v", body)
	}
}

func TestCreateAndGetRelease(t *testing.T) {
	ts := newTestServer(t)
	payload := map[string]any{
		"name": "支付服务", "version": "2.1.0", "project": "pay", "owner": "张三",
		"description": "升级", "window_start": "2026-01-15T09:00:00Z", "window_end": "2026-01-15T11:00:00Z",
	}
	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/v1/releases", payload)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %v", resp.StatusCode, body)
	}
	id, _ := body["id"].(string)
	if id == "" {
		t.Fatalf("missing id in %v", body)
	}
	if body["status_label"] != "草稿" {
		t.Fatalf("status_label = %v", body["status_label"])
	}

	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/v1/releases/"+id, nil)
	if resp.StatusCode != http.StatusOK || body["name"] != "支付服务" {
		t.Fatalf("get failed: status=%d body=%v", resp.StatusCode, body)
	}
}

func TestCreateReleaseValidationError(t *testing.T) {
	ts := newTestServer(t)
	payload := map[string]any{"name": "", "version": "1.0.0", "project": "pay", "owner": "张三",
		"window_start": "2026-01-15T09:00:00Z", "window_end": "2026-01-15T11:00:00Z"}
	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/v1/releases", payload)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestMissingReleaseNotFound(t *testing.T) {
	ts := newTestServer(t)
	resp, _ := doJSON(t, http.MethodGet, ts.URL+"/api/v1/releases/missing", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

func TestApprovalRequiresInReview(t *testing.T) {
	ts := newTestServer(t)
	payload := map[string]any{"name": "支付服务", "version": "1.0.0", "project": "pay", "owner": "张三",
		"window_start": "2026-01-15T09:00:00Z", "window_end": "2026-01-15T11:00:00Z"}
	_, created := doJSON(t, http.MethodPost, ts.URL+"/api/v1/releases", payload)
	id := created["id"].(string)

	resp, _ := doJSON(t, http.MethodPost, ts.URL+"/api/v1/releases/"+id+"/approvals",
		map[string]any{"reviewer": "张三", "decision": "approved"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}
