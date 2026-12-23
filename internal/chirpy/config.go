package chirpy

import (
	"flag"
	"os"
)

type config struct {
	host        string
	port        uint
	dev         bool
	chirpMaxLen int
	platform    string
	jwtSecret   string
	polkaKey    string
}

func newConfig() config {
	cfg := config{
		jwtSecret: os.Getenv("JWT_SECRET"),
		polkaKey:  os.Getenv("POLKA_KEY"),
	}
	flag.StringVar(&cfg.host, "host", "", "host to listen on")
	flag.UintVar(&cfg.port, "port", 8080, "port to listen on")
	flag.BoolVar(&cfg.dev, "dev", false, "serve templates/ and public/ from disk instead of the embedded copy")
	flag.IntVar(&cfg.chirpMaxLen, "max", 140, "max length of a chirp")
	flag.StringVar(&cfg.platform, "platform", env("PLATFORM", "prod"), "platform (dev, prod)")
	flag.Parse()
	return cfg
}

func (cfg config) displayHost() string {
	switch cfg.host {
	case "":
		return "localhost"
	default:
		return cfg.host
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		value = fallback
	}

	return value
}
