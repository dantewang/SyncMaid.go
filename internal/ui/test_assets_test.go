package ui

import (
	"os"
	"path/filepath"
)

func init() {
	root, err := findRepoRoot()
	if err != nil {
		panic(err)
	}
	appIcon, err := os.ReadFile(filepath.Join(root, "assets", "syncmaid.png"))
	if err != nil {
		panic(err)
	}
	mygoJSON, err := os.ReadFile(filepath.Join(root, "mygo.json"))
	if err != nil {
		panic(err)
	}
	rootFS := os.DirFS(root)
	InitAssets(Assets{
		Locales:  rootFS,
		Icons:    rootFS,
		AppIcon:  appIcon,
		MygoJSON: mygoJSON,
	})
}

func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}
