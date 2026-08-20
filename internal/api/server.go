package api

import (
	"net/http"

	"example.com/pipefan"
)

// Options HTTP 服务选项。
type Options struct {
	WebDir    string
	AllowCORS bool
}

// Server 管理 API。
type Server struct {
	pipe *pipefan.Pipeline
	opts Options
	mux  *http.ServeMux
}

// New 构造。
func New(pipe *pipefan.Pipeline, opts Options) *Server {
	s := &Server{pipe: pipe, opts: opts, mux: http.NewServeMux()}
	s.routes()
	return s
}

// ServeHTTP 实现 http.Handler。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.opts.AllowCORS {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

// Handler 返回 mux。
func (s *Server) Handler() http.Handler { return s }
