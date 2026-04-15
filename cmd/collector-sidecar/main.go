package main

import (
	"log"
	"os"

	collectionskills "github.com/minghao/project-filesystem-platform/internal/collection/skills"
	"github.com/minghao/project-filesystem-platform/internal/collector"
	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
)

func main() {
	cfg := platformconfig.MustLoad()
	root := os.Getenv("PLATFORM_SKILLS_ROOT")
	if root == "" {
		log.Printf("collector sidecar configured for api=%s", cfg.APIAddr)
		return
	}

	dirs, err := collector.DiscoverSkillDirs(root)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("collector sidecar discovered %d candidate skill directories under %s", len(dirs), root)
	_ = collectionskills.SkillOrigin{}
}