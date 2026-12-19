package chirpy

import (
	"fmt"
	"io/fs"
	"os"
)

func Run(public fs.FS) error {
	cfg := newConfig()

	if cfg.dev {
		public = os.DirFS("public")
	}

	s := newServer(cfg, public)

	fmt.Printf("listen and serve on: http://%s:%d\n", cfg.displayHost(), cfg.port)
	return s.server.ListenAndServe()
}
