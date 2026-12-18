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
	router *http.ServeMux
	server *http.Server
}

func newApp(args *args) *app {
	router := http.NewServeMux()

	return &app{
		args:   args,
		router: router,
		server: newServer(args.host, args.port, router),
	}
}

func newServer(host string, port uint, router *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: router,
	}
}

func main() {
	args := newArgs()
	app := newApp(args)

	app.router.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	app.router.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("public"))))

	fmt.Printf("listen and serve on: http://%s:%d\n", args.displayHost(), args.port)
	log.Fatal(app.server.ListenAndServe())
}
