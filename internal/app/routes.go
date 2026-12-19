package app

func (a *app) registerRoutes() {
	a.router.HandleFunc("GET /healthz", a.handleHealthz)
	a.router.HandleFunc("GET /metrics", a.handleMetrics)
	a.router.HandleFunc("POST /reset", a.handleReset)

	a.router.Handle("/app/", a.middlewareMetricsInc(a.handlerPublicFS()))
}
