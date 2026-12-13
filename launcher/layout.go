package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// layout is where everything lives. The paths match the 1.1.x launchers so existing installs upgrade in place.
type layout struct {
	Root     string // launcher home: logs, the starter copy, icons
	PrismDir string // Windows/Linux: portable Prism folder. macOS: folder that holds "Prism Launcher.app"
	PrismApp string // macOS only: the .app bundle
	PrismExe string // the Prism executable
	Data     string // Prism's data folder (instances, accounts, java, prismlauncher.cfg)
	Inst     string // the FleshCraft instance folder
	MC       string // the instance's game folder (.minecraft)
	Starter  string // the installed copy of this program that the Desktop icon runs
}

func rootFromEnv(def string) string {
	if v := os.Getenv("ML_ROOT"); v != "" {
		return v
	}
	return def
}

// windowsLayout: LOCALAPPDATA/MagicLives with a portable Prism in Prism (same as 1.1.x).
// Built with plain string joins so the layout can be tested on any system.
func windowsLayout(localAppData, mlRoot string) layout {
	j := func(p ...string) string { return strings.Join(p, "\\") }
	root := mlRoot
	if root == "" {
		root = j(localAppData, "MagicLives")
	}
	prism := j(root, "Prism")
	inst := j(prism, "instances", instanceFolder)
	return layout{Root: root, PrismDir: prism, PrismExe: j(prism, "prismlauncher.exe"), Data: prism,
		Starter: j(root, "FleshCraft.exe"), Inst: inst, MC: j(inst, ".minecraft")}
}

// macLayout: ~/Library/Application Support/MagicLives with "Prism Launcher.app" and its data in PrismData (same as 1.1.x).
func macLayout(home, mlRoot string) layout {
	j := func(p ...string) string { return strings.Join(p, "/") }
	root := mlRoot
	if root == "" {
		root = j(home, "Library", "Application Support", "MagicLives")
	}
	app := j(root, "Prism Launcher.app")
	data := j(root, "PrismData")
	inst := j(data, "instances", instanceFolder)
	return layout{Root: root, PrismDir: root, PrismApp: app, PrismExe: j(app, "Contents", "MacOS", "prismlauncher"),
		Data: data, Starter: j(root, "fleshcraft-launcher"), Inst: inst, MC: j(inst, ".minecraft")}
}

func finishLayout(l layout) layout {
	l.Inst = filepath.Join(l.Data, "instances", instanceFolder)
	l.MC = filepath.Join(l.Inst, ".minecraft")
	return l
}

func platformKey() string {
	if runtime.GOOS == "darwin" {
		return "darwin"
	}
	return runtime.GOOS + "-" + runtime.GOARCH
}
