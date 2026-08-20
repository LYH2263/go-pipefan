package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Server) staticHandler() http.Handler {
	dir := s.opts.WebDir
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		// SPA fallback: missing file → index.html
		if r.URL.Path != "/" {
			p := filepath.Join(dir, filepath.Clean(r.URL.Path))
			if _, err := os.Stat(p); err != nil {
				http.ServeFile(w, r, filepath.Join(dir, "index.html"))
				return
			}
		}
		fs.ServeHTTP(w, r)
	})
}
