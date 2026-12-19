package chirpy

func (srv *server) registerRoutes() {
	srv.router.HandleFunc("GET /api/healthz", srv.handleHealthz)
	srv.router.HandleFunc("POST /api/reset", srv.handleReset)

	srv.router.HandleFunc("GET /admin/metrics", srv.handleMetrics)

	srv.router.Handle("/app/", srv.middlewareMetricsInc(srv.handlerPublicFS()))
}
