package chirpy

func (cfg *config) registerRoutes() {
	cfg.router.HandleFunc("GET /api/healthz", cfg.handleHealthz)
	cfg.router.HandleFunc("GET /api/metrics", cfg.handleMetrics)
	cfg.router.HandleFunc("POST /api/reset", cfg.handleReset)

	cfg.router.Handle("/app/", cfg.middlewareMetricsInc(cfg.handlerPublicFS()))
}
