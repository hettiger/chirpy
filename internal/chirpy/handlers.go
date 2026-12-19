package chirpy

import (
	"net/http"
)

func (srv *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	type data struct {
		Hits int32
	}

	srv.renderTemplate(w, http.StatusOK, "metrics.html", data{
		Hits: srv.state.fileserverHits.Load(),
	})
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
