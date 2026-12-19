package chirpy

import "net/http"

func (s *server) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.state.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
