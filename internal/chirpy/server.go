package chirpy

import (
	"fmt"
	"io/fs"
	"net/http"
	"sync/atomic"
)

type server struct {
	config     *config
	state      *state
	filesystem *filesystem
	router     *http.ServeMux
	server     *http.Server
}

type state struct {
	fileserverHits atomic.Int32
}

type filesystem struct {
	public fs.FS
}

func newServer(args *config, public fs.FS) *server {
	router := http.NewServeMux()

	s := &server{
		config:     args,
		state:      &state{},
		filesystem: &filesystem{public: public},
		router:     router,
		server:     newHttpServer(args.host, args.port, router),
	}

	s.registerRoutes()

	return s
}

func newHttpServer(host string, port uint, router *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}
