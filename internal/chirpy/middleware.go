package chirpy

import "net/http"

func (srv *server) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.state.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
