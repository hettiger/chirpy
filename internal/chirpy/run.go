package chirpy

import (
	"fmt"
	"io/fs"
	"os"
)

func Run(public fs.FS) error {
	args := newArgs()

	if args.dev {
		public = os.DirFS("public")
	}

	cfg := newConfig(args, public)

	fmt.Printf("listen and serve on: http://%s:%d\n", args.displayHost(), args.port)
	return cfg.server.ListenAndServe()
}
