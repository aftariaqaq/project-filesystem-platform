package main

import (
	"log"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
)

func main() {
	cfg := platformconfig.MustLoad()
	log.Printf("collector sidecar configured for api=%s", cfg.APIAddr)
}
