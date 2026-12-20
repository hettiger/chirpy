package chirpy

func (srv *server) registerRoutes() {
	srv.router.HandleFunc("GET /api/healthz", srv.handleHealthz)
	srv.router.HandleFunc("POST /api/validate_chirp", srv.handleValidateChirp)
	srv.router.HandleFunc("POST /api/users", srv.handleCreateUser)

	srv.router.HandleFunc("GET /admin/metrics", srv.handleMetrics)
	srv.router.HandleFunc("POST /admin/reset", srv.handleReset)

	srv.router.Handle("/app/", srv.middlewareMetricsInc(srv.handlerPublicFS()))
}
