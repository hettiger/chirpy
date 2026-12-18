package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type app struct {
	args           *args
	router         *http.ServeMux
	server         *http.Server
	fileserverHits atomic.Int32
}

func newApp(args *args) *app {
	router := http.NewServeMux()

	a := &app{
		args:   args,
		router: router,
		server: newServer(args.host, args.port, router),
	}
	a.registerRoutes()

	return a
}

func newServer(host string, port uint, router *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}
