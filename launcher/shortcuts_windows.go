package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

const desktopIconName = "FleshCraft.lnk"

func systemDesktop() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		return p
	}
	return homeDir("Desktop")
}

func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func makeLnk(path, target, args, dir, icon, desc string) error {
	script := fmt.Sprintf("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(%s);$s.TargetPath=%s;$s.Arguments=%s;$s.WorkingDirectory=%s;$s.IconLocation=%s;$s.Description=%s;$s.Save()",
		psq(path), psq(target), psq(args), psq(dir), psq(icon+",0"), psq(desc))
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func lnkTarget(path string) string {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		"(New-Object -ComObject WScript.Shell).CreateShortcut("+psq(path)+").TargetPath")
	hideWindow(cmd)
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func makeShortcuts(l *launcher, lay layout) error {
	if err := copySelf(lay); err != nil {
		return err
	}
	ico := filepath.Join(lay.Root, "FleshCraft.ico")
	os.WriteFile(ico, iconICO, 0o644)
	desk := desktopDir()
	// an icon left by the old MagicLives setup that points into our folder
	if old := filepath.Join(desk, "MagicLives.lnk"); fileExists(old) && hasPrefixFold(lnkTarget(old), lay.Root) {
		os.Remove(old)
		l.say("   Replaced the old MagicLives icon in " + desk)
	}
	// made in our own folder first: Windows' script object cannot write to a Desktop whose path has letters from
	// another alphabet, for example in the player's name
	made := filepath.Join(lay.Root, desktopIconName)
	defer os.Remove(made)
	if err := makeLnk(made, lay.Starter, "--play", lay.Root, ico, "Play FleshCraft"); err != nil {
		return err
	}
	b, err := os.ReadFile(made)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(desk, desktopIconName), b, 0o644)
}
