package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/hettiger/chirpy/internal/chirpy"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

//go:embed templates
var embeddedTemplates embed.FS

//go:embed all:public
var embeddedPublic embed.FS

//go:embed docs
var embeddedDocs embed.FS

func main() {
	godotenv.Load()

	templates, err := fs.Sub(embeddedTemplates, "templates")
	if err != nil {
		log.Fatal(err)
	}

	public, err := fs.Sub(embeddedPublic, "public")
	if err != nil {
		log.Fatal(err)
	}

	docs, err := fs.Sub(embeddedDocs, "docs")
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(chirpy.Run(templates, public, docs))
}
