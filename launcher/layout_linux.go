package main

import (
	"os"
	"path/filepath"
)

// getLayout: the same folders the fleshcraft-setup-linux script used, so those installs keep working. The script called
// the instance FleshCraft; test installs of the 1.1 launcher called it MagicLives.
func getLayout() layout {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = homeDir(".local", "share")
	}
	root := env("ML_ROOT", filepath.Join(base, "FleshCraft"))
	prism := filepath.Join(root, "prism")
	inst := filepath.Join(prism, "instances", instanceName)
	if old := filepath.Join(prism, "instances", instanceFolder); !fileExists(inst) && fileExists(old) {
		inst = old
	}
	return layout{Root: root, PrismDir: prism, PrismExe: filepath.Join(prism, "PrismLauncher"), Data: prism,
		Starter: filepath.Join(root, "fleshcraft-launcher"), Inst: inst, MC: filepath.Join(inst, ".minecraft")}
}
