package chirpy

import (
	"fmt"
	"io/fs"
	"os"
)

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
