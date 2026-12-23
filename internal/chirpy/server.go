package chirpy

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/hettiger/chirpy/internal/database"
)

type server struct {
	config    config
	database  *database.Queries
	templates fs.FS
	public    fs.FS
	docs      fs.FS
	router    *http.ServeMux
	server    *http.Server
	logger    *log.Logger
	state     state
}

type state struct {
	fileserverHits atomic.Int32
}

func newServer(cfg config, db *database.Queries, templates, public, docs fs.FS) *server {
	router := http.NewServeMux()

	srv := &server{
		config:    cfg,
		database:  db,
		templates: templates,
		public:    public,
		docs:      docs,
		router:    router,
		logger:    log.Default(),
		state:     state{},
	}
	srv.server = newHTTPServer(cfg.host, cfg.port, srv.middlewareRecover(router))

	srv.registerRoutes()

	return srv
}

func newHTTPServer(host string, port uint, router http.Handler) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}

var (
	ErrMissingJWTSecret = errors.New("JWT_SECRET is required (run: make key-generate)")
	ErrMissingPolkaKey  = errors.New("POLKA_KEY is required")
)

func Run(templates, public fs.FS, docs fs.FS) error {
	cfg := newConfig()

	if cfg.jwtSecret == "" {
		return ErrMissingJWTSecret
	}

	if cfg.polkaKey == "" {
		return ErrMissingPolkaKey
	}

	if cfg.dev {
		templates = os.DirFS("templates")
		public = os.DirFS("public")
		docs = os.DirFS("docs")
	}

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return err
	}
	defer db.Close()
	dbQueries := database.New(db)

	srv := newServer(cfg, dbQueries, templates, public, docs)

	fmt.Printf("listen and serve on: http://%s:%d\n", cfg.displayHost(), cfg.port)
	return srv.server.ListenAndServe()
}
