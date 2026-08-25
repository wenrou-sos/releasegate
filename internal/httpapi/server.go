package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"releasegate/internal/service"
)

// Server 是 HTTP 传输层，持有用例服务与底层服务器。
type Server struct {
	svc        *service.Service
	logger     *slog.Logger
	httpServer *http.Server
}

// NewServer 构造服务器并注册全部路由与中间件。
func NewServer(svc *service.Service, logger *slog.Logger, addr string) *Server {
	s := &Server{svc: svc, logger: logger}
	mux := http.NewServeMux()
	s.routes(mux)
	s.httpServer = &http.Server{
		Addr:              addr,
		Handler:           s.recoverMiddleware(s.logMiddleware(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

// Serve 开始监听并处理请求，返回服务退出原因。
func (s *Server) Serve() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown 优雅关闭服务器。
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Handler 暴露底层处理器，便于在测试中用 httptest 驱动。
func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}
