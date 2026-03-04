package server

import (
    "context"
    "fmt"
    "net/http"

    "zhcare-service/internal/infrastructure/config"
)

// Server HTTP服务器
// @author xiepk
type Server struct {
	config *config.Config
	server *http.Server
}

// NewServer 创建HTTP服务器
func NewServer(cfg *config.Config) *Server {
    // 创建简单的HTTP处理器
    mux := http.NewServeMux()
	
	// 健康检查端点
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"陪诊服务运行正常","version":"1.0.0"}`))
	})

    // 就绪检查端点
    mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ready","message":"服务已就绪","version":"1.0.0"}`))
    })

    // OpenAPI 文档静态暴露
    mux.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
        http.ServeFile(w, r, "configs/openapi.yaml")
    })

	// 创建HTTP服务器
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      mux,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}
	
	return &Server{
		config: cfg,
		server: server,
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

// Stop 停止服务器
func (s *Server) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}