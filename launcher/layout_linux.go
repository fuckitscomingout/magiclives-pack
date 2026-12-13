package main

import (
	"os"
	"path/filepath"
)

// Linux players use the fleshcraft-setup-linux script; this layout exists so the program builds and tests run on Linux.
func getLayout() layout {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, ".local", "share")
	}
	root := rootFromEnv(filepath.Join(base, "FleshCraft"))
	prism := filepath.Join(root, "prism")
	return finishLayout(layout{
		Root: root, PrismDir: prism, PrismExe: filepath.Join(prism, "PrismLauncher"), Data: prism,
		Starter: filepath.Join(root, "fleshcraft-launcher"),
	})
}
