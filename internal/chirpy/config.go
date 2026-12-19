package chirpy

import (
	"fmt"
	"io/fs"
	"net/http"
	"sync/atomic"
)

type config struct {
	args   *args
	api    *apiConfig
	app    *appConfig
	router *http.ServeMux
	server *http.Server
}

type apiConfig struct {
	fileserverHits atomic.Int32
}

type appConfig struct {
	public fs.FS
}

func newConfig(args *args, public fs.FS) *config {
	router := http.NewServeMux()

	cfg := &config{
		args:   args,
		api:    &apiConfig{},
		app:    &appConfig{public: public},
		router: router,
		server: newServer(args.host, args.port, router),
	}

	cfg.registerRoutes()

	return cfg
}

func newServer(host string, port uint, router *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}
