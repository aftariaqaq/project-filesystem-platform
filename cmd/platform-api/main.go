package main

import (
	"log"
	"net/http"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformhttp "github.com/minghao/project-filesystem-platform/internal/platform/http"
)

func main() {
	cfg := platformconfig.MustLoad()
	router := platformhttp.NewRouter(cfg)

	log.Printf("platform api listening on %s", cfg.APIAddr)
	log.Fatal(http.ListenAndServe(cfg.APIAddr, router))
}
