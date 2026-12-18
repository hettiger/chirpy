package main

import "net/http"

func (a *app) registerRoutes() {
	a.router.HandleFunc("/healthz", a.handleHealthz)
	a.router.HandleFunc("/metrics", a.handleMetrics)
	a.router.HandleFunc("/reset", a.handleReset)

	a.router.Handle("/app/", a.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir("public")))))
}
