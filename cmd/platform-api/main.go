package main

import (
	"context"
	"log"
	"net/http"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
	platformhttp "github.com/minghao/project-filesystem-platform/internal/platform/http"
)

func main() {
	cfg := platformconfig.MustLoad()
	deps := platformhttp.Dependencies{}
	if cfg.DatabaseURL != "" {
		db, err := platformdb.Open(context.Background(), cfg.DatabaseURL)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		deps.DB = db
	}

	router := platformhttp.NewRouter(cfg, deps)

	log.Printf("platform api listening on %s", cfg.APIAddr)
	log.Fatal(http.ListenAndServe(cfg.APIAddr, router))
}
