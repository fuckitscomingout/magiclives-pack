package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

func makeShortcuts(l *launcher, lay layout) error {
	if err := copySelf(lay); err != nil {
		return err
	}
	old := homeDir("Applications", "MagicLives.app")
	if strings.Contains(readText(filepath.Join(old, "Contents", "MacOS", "MagicLives")), "made by MagicLives Setup") {
		os.RemoveAll(old)
	}
	app := filepath.Join(desktopDir(), desktopIconName)
	h := sha256.Sum256(slices.Concat([]byte(starterPlist+starterScript(lay)+app), windowJS, iconICNS))
	made := hex.EncodeToString(h[:8])
	if l.set.Icon == made && fileExists(app) {
		return nil // macOS asks the player before a program may change something on the Desktop
	}
	if err := writeStarterApp(app, lay); err != nil {
		return err
	}
	l.change(func(s *settings) { s.Icon = made })
	return nil
}
