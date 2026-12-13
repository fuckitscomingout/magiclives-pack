package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func desktopDir() string {
	if v := os.Getenv("ML_DESKTOP"); v != "" {
		return v
	}
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		return p
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Desktop")
}

// copySelf puts this program at lay.Starter (the Desktop icon runs that copy).
func copySelf(lay layout) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Clean(exe), filepath.Clean(lay.Starter)) {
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
	os.Remove(lay.Starter + ".old")
	if fileExists(lay.Starter) {
		if err := os.Rename(lay.Starter, lay.Starter+".old"); err != nil {
			os.Remove(lay.Starter + ".new")
			return err
		}
	}
	if err := os.Rename(lay.Starter+".new", lay.Starter); err != nil {
		os.Rename(lay.Starter+".old", lay.Starter)
		return err
	}
	os.Remove(lay.Starter + ".old")
	return nil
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

func makeShortcuts(st *state, lay layout) error {
	if err := copySelf(lay); err != nil {
		return err
	}
	ico := filepath.Join(lay.Root, "FleshCraft.ico")
	os.WriteFile(ico, iconICO, 0o644)
	desk := desktopDir()
	// an icon left by the old MagicLives setup that points into our folder
	old := filepath.Join(desk, "MagicLives.lnk")
	if fileExists(old) && strings.HasPrefix(strings.ToLower(lnkTarget(old)), strings.ToLower(lay.Root)) {
		os.Remove(old)
		st.say("   Replaced the old MagicLives icon in " + desk)
	}
	desc := "Play FleshCraft (updates itself)"
	return makeLnk(filepath.Join(desk, "FleshCraft.lnk"), lay.Starter, "--play", lay.Root, ico, desc)
}

func fixStarterIcon(st *state, lay layout) {}
