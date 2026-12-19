package chirpy

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sync/atomic"
)

type server struct {
	config    config
	templates fs.FS
	public    fs.FS
	router    *http.ServeMux
	server    *http.Server
	logger    *log.Logger
	state     state
}

type state struct {
	fileserverHits atomic.Int32
}

func newServer(args config, templates, public fs.FS) *server {
	router := http.NewServeMux()

	srv := &server{
		config:    args,
		templates: templates,
		public:    public,
		router:    router,
		server:    newHTTPServer(args.host, args.port, router),
		logger:    log.Default(),
		state:     state{},
	}

	srv.registerRoutes()

	return srv
}

func newHTTPServer(host string, port uint, router *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}

func Run(templates, public fs.FS) error {
	cfg := newConfig()

	if cfg.dev {
		templates = os.DirFS("templates")
		public = os.DirFS("public")
	}

	srv := newServer(cfg, templates, public)

	fmt.Printf("listen and serve on: http://%s:%d\n", cfg.displayHost(), cfg.port)
	return srv.server.ListenAndServe()
}
