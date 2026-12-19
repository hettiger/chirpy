package app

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

	a := newApp(args, public)

	fmt.Printf("listen and serve on: http://%s:%d\n", args.displayHost(), args.port)
	return a.server.ListenAndServe()
}
