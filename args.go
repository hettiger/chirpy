package main

import "flag"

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
