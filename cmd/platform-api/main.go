package main

import (
	"context"
	"log"
	"net/http"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
	platformhttp "github.com/minghao/project-filesystem-platform/internal/platform/http"
	blobstore "github.com/minghao/project-filesystem-platform/internal/storage/blob"
)

func main() {
	cfg := platformconfig.MustLoad()
	store, err := blobstore.NewStore(blobstore.Config{
		Driver: cfg.BlobDriver,
		S3: blobstore.S3Config{
			Endpoint:  cfg.BlobS3Endpoint,
			Region:    cfg.BlobS3Region,
			Bucket:    cfg.BlobS3Bucket,
			AccessKey: cfg.BlobS3AccessKey,
			SecretKey: cfg.BlobS3SecretKey,
			UseSSL:    cfg.BlobS3UseSSL,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	deps := platformhttp.Dependencies{
		BlobStore: store,
	}
	if cfg.DatabaseURL != "" {
		db, err := platformdb.Open(context.Background(), cfg.DatabaseURL)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		if err := platformdb.ApplyEmbeddedMigrations(context.Background(), db); err != nil {
			log.Fatal(err)
		}
		deps.DB = db
	}

	router := platformhttp.NewRouter(cfg, deps)

	log.Printf("platform api listening on %s", cfg.APIAddr)
	log.Fatal(http.ListenAndServe(cfg.APIAddr, router))
}