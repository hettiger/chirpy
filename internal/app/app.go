package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"sync/atomic"
)

type app struct {
	args           *args
	public         fs.FS
	router         *http.ServeMux
	server         *http.Server
	fileserverHits atomic.Int32
}

func newApp(args *args, public fs.FS) *app {
	router := http.NewServeMux()

	a := &app{
		args:   args,
		public: public,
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
