package chirpy

import (
	"fmt"
	"net/http"
)

func (cfg *config) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (cfg *config) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Hits: %d", cfg.api.fileserverHits.Load())
}

func (cfg *config) handleReset(w http.ResponseWriter, r *http.Request) {
	cfg.api.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (cfg *config) handlerPublicFS() http.Handler {
	return http.StripPrefix("/app", http.FileServerFS(cfg.app.public))
}
