package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/hettiger/chirpy/internal/chirpy"
)

//go:embed templates
var embeddedTemplates embed.FS

//go:embed all:public
var embeddedPublic embed.FS

func main() {
	templates, err := fs.Sub(embeddedTemplates, "templates")
	if err != nil {
		log.Fatal(err)
	}

	public, err := fs.Sub(embeddedPublic, "public")
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(chirpy.Run(templates, public))
}
