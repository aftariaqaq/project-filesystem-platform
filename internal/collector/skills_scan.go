package collector

import (
	"io/fs"
	"path/filepath"
)

func DiscoverSkillDirs(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(current string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(current) == ".skill-origin.json" {
			dirs = append(dirs, filepath.Dir(current))
		}
		return nil
	})
	return dirs, err
}