package chirpy

import (
	"fmt"
	"net/http"
)

func (srv *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Hits: %d", srv.state.fileserverHits.Load())
}

func (srv *server) handleReset(w http.ResponseWriter, r *http.Request) {
	srv.state.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handlerPublicFS() http.Handler {
	return http.StripPrefix("/app", http.FileServerFS(srv.public))
}
