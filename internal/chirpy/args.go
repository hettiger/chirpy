package chirpy

import "flag"

type args struct {
	host string
	port uint
	dev  bool
}

func newArgs() *args {
	args := &args{}
	flag.StringVar(&args.host, "host", "", "host to listen on")
	flag.UintVar(&args.port, "port", 8080, "port to listen on")
	flag.BoolVar(&args.dev, "dev", false, "serve public/ from disk instead of the embedded copy")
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
