package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func desktopDir() string {
	if v := os.Getenv("ML_DESKTOP"); v != "" {
		return v
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Desktop")
}

func copySelf(lay layout) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe == lay.Starter {
		return nil
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	if cur, err := os.ReadFile(lay.Starter); err == nil && bytes.Equal(cur, b) {
		return nil
	}
	if err := os.WriteFile(lay.Starter+".new", b, 0o755); err != nil {
		return err
	}
	return os.Rename(lay.Starter+".new", lay.Starter)
}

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
	os.WriteFile(filepath.Join(app, "Contents", "Resources", "FleshCraft.icns"), iconICNS, 0o644)
	exec.Command("/usr/bin/touch", app).Run()
	return nil
}

func makeShortcuts(st *state, lay layout) error {
	if err := copySelf(lay); err != nil {
		return err
	}
	h, _ := os.UserHomeDir()
	old := filepath.Join(h, "Applications", "MagicLives.app")
	if b, err := os.ReadFile(filepath.Join(old, "Contents", "MacOS", "MagicLives")); err == nil && strings.Contains(string(b), "made by MagicLives Setup") {
		os.RemoveAll(old)
	}
	return writeStarterApp(filepath.Join(desktopDir(), "FleshCraft.app"), lay)
}

// fixStarterIcon rewrites a Desktop FleshCraft.app made by an older setup whose fallback still joined the server.
func fixStarterIcon(st *state, lay layout) {
	app := filepath.Join(desktopDir(), "FleshCraft.app")
	p := filepath.Join(app, "Contents", "MacOS", "FleshCraft")
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), "made by FleshCraft Setup") || !strings.Contains(string(b), "--server") {
		return
	}
	if os.WriteFile(p, []byte(starterScript(lay)), 0o755) == nil {
		st.say("   Updated the FleshCraft icon on your Desktop.")
	}
}

func lnkTarget(string) string { return "" }
