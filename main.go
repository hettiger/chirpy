package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/hettiger/chirpy/internal/chirpy"
)

//go:embed all:public
var embedded embed.FS

func main() {
	public, err := fs.Sub(embedded, "public")
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(chirpy.Run(public))
}
