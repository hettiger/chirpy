package chirpy

import "net/http"

func (srv *server) registerRoutes() {
	srv.router.Handle("GET /{$}", http.RedirectHandler("/app", http.StatusTemporaryRedirect))

	srv.router.Handle("GET /docs/", srv.handlerDocsFS())

	srv.router.Handle("/app/", srv.middlewareMetricsInc(srv.handlerPublicFS()))

	srv.router.HandleFunc("GET /admin/metrics", srv.handleMetrics)
	srv.router.HandleFunc("POST /admin/reset", srv.handleReset)

	srv.router.HandleFunc("GET /api/healthz", srv.handleHealthz)

	srv.router.HandleFunc("GET /api/chirps", srv.handleGetChirps)
	srv.router.HandleFunc("GET /api/chirps/{chirpID}", srv.handleGetChirp)
	srv.router.HandleFunc("DELETE /api/chirps/{chirpID}", srv.middlewareAuth(srv.handleDeleteChirp))
	srv.router.HandleFunc("POST /api/chirps", srv.middlewareAuth(srv.handleCreateChirp))

	srv.router.HandleFunc("POST /api/polka/webhooks", srv.handlePolkaWebhook)

	srv.router.HandleFunc("POST /api/users", srv.handleCreateUser)
	srv.router.HandleFunc("PUT /api/users", srv.middlewareAuth(srv.handleUpdateUser))
	srv.router.HandleFunc("POST /api/login", srv.handleLogin)
	srv.router.HandleFunc("POST /api/refresh", srv.handleRefresh)
	srv.router.HandleFunc("POST /api/revoke", srv.handleRevoke)
}
