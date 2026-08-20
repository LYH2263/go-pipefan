package api

import "net/http"

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	s.mux.HandleFunc("/api/snapshot", s.handleSnapshot)
	s.mux.HandleFunc("/api/apply", s.handleApply)
	s.mux.HandleFunc("/api/push", s.handlePush)
	s.mux.HandleFunc("/api/flush", s.handleFlush)
	if s.opts.WebDir != "" {
		s.mux.Handle("/", s.staticHandler())
	} else {
		s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write([]byte("pipefan ok\n"))
		})
	}
}
