package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

type args struct {
	host string
	port uint
}

func newArgs() *args {
	args := &args{}
	flag.StringVar(&args.host, "host", "", "host to listen on")
	flag.UintVar(&args.port, "port", 8080, "port to listen on")
	flag.Parse()
	return args
}

func (a args) displayHost() string {
	switch a.host {
	case "":
		return "localhost"
	default:
		return a.host
	}
}

type app struct {
	args   *args
	server *http.Server
}

func newApp(args *args) *app {
	return &app{
		args:   args,
		server: newServer(args.host, args.port),
	}
}

func newServer(host string, port uint) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: http.NewServeMux(),
	}
}

func main() {
	args := newArgs()
	app := newApp(args)

	fmt.Printf("listen and serve on: http://%s:%d\n", args.displayHost(), app.args.port)
	log.Fatal(app.server.ListenAndServe())
}
