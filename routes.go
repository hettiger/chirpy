package main

import "net/http"

func (a *app) registerRoutes() {
	a.router.HandleFunc("/healthz", a.handleHealthz)
	a.router.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("public"))))
}
