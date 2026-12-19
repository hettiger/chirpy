package chirpy

import (
	"fmt"
	"io/fs"
	"net/http"
	"sync/atomic"
)

type server struct {
	config config
	public fs.FS
	router *http.ServeMux
	server *http.Server
	state  state
}

type state struct {
	fileserverHits atomic.Int32
}

func newServer(args config, public fs.FS) *server {
	router := http.NewServeMux()

	srv := &server{
		config: args,
		public: public,
		router: router,
		server: newHttpServer(args.host, args.port, router),
		state:  state{},
	}

	srv.registerRoutes()

	return srv
}

func newHttpServer(host string, port uint, router *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}
