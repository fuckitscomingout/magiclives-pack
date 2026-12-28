package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const desktopIconName = "FleshCraft.app"

func systemDesktop() string { return homeDir("Desktop") }

func writeStarterApp(app string, lay layout) error {
	os.RemoveAll(app)
	if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755); err != nil {
		return err
	}
	os.MkdirAll(filepath.Join(app, "Contents", "Resources"), 0o755)
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(starterPlist), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "MacOS", "FleshCraft"), []byte(starterScript(lay)), 0o755); err != nil {
		return err
	}
	for name, b := range map[string][]byte{"FleshCraft.icns": iconICNS, "window.js": windowJS,
		"missing.html": messagePage("The launcher is gone", "Open FleshCraft Launcher again. Then press Options and Desktop icon.")} {
		os.WriteFile(filepath.Join(app, "Contents", "Resources", name), b, 0o644)
	}
	exec.Command("/usr/bin/touch", app).Run()
	return nil
}

func makeShortcuts(_ *launcher, lay layout) error {
	if err := copySelf(lay); err != nil {
		return err
	}
	old := homeDir("Applications", "MagicLives.app")
	if strings.Contains(readText(filepath.Join(old, "Contents", "MacOS", "MagicLives")), "made by MagicLives Setup") {
		os.RemoveAll(old)
	}
	return writeStarterApp(filepath.Join(desktopDir(), desktopIconName), lay)
}
