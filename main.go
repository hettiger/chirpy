package main

import (
	"fmt"
	"log"
)

func main() {
	args := newArgs()
	app := newApp(args)

	fmt.Printf("listen and serve on: http://%s:%d\n", args.displayHost(), args.port)
	log.Fatal(app.server.ListenAndServe())
}
