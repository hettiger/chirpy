package app

func (a *app) registerRoutes() {
	a.router.HandleFunc("GET /api/healthz", a.handleHealthz)
	a.router.HandleFunc("GET /api/metrics", a.handleMetrics)
	a.router.HandleFunc("POST /api/reset", a.handleReset)

	a.router.Handle("/app/", a.middlewareMetricsInc(a.handlerPublicFS()))
}
