package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const desktopIconName = "FleshCraft.desktop"

func systemDesktop() string {
	if out, err := exec.Command("xdg-user-dir", "DESKTOP").Output(); err == nil {
		if p := strings.TrimSpace(string(out)); p != "" && p != homeDir() {
			return p
		}
	}
	return homeDir("Desktop")
}

// makeShortcuts puts FleshCraft into the apps menu and, when there is a Desktop folder, on the Desktop.
func makeShortcuts(_ *launcher, lay layout) error {
	if err := copySelf(lay); err != nil {
		return err
	}
	png := filepath.Join(lay.Root, "FleshCraft.png")
	os.WriteFile(png, logoPNG, 0o644)
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=FleshCraft\nComment=Play FleshCraft\nExec=\"%s\" --play\nIcon=%s\nTerminal=false\nCategories=Game;\nStartupWMClass=FleshCraft\n", lay.Starter, png)
	menu := filepath.Join(filepath.Dir(lay.Root), "applications")
	if os.Getenv("ML_ROOT") != "" {
		menu = lay.Root
	}
	os.MkdirAll(menu, 0o755)
	if err := os.WriteFile(filepath.Join(menu, "fleshcraft.desktop"), []byte(entry), 0o755); err != nil {
		return err
	}
	if !fileExists(desktopDir()) {
		return nil
	}
	icon := filepath.Join(desktopDir(), desktopIconName)
	if err := os.WriteFile(icon, []byte(entry), 0o755); err != nil {
		return err
	}
	exec.Command("gio", "set", icon, "metadata::trusted", "true").Run() // GNOME asks first otherwise
	return nil
}
