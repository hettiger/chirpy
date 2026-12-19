package chirpy

func (s *server) registerRoutes() {
	s.router.HandleFunc("GET /api/healthz", s.handleHealthz)
	s.router.HandleFunc("GET /api/metrics", s.handleMetrics)
	s.router.HandleFunc("POST /api/reset", s.handleReset)

	s.router.Handle("/app/", s.middlewareMetricsInc(s.handlerPublicFS()))
}
