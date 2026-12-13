package main

import (
	"os"
	"path/filepath"
)

func getLayout() layout {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, "AppData", "Local")
	}
	return windowsLayout(base, os.Getenv("ML_ROOT"))
}
