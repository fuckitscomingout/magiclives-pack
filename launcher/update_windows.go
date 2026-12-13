package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// swapAndRelaunch replaces the running .exe with the downloaded one and starts it with the same arguments.
func swapAndRelaunch(dl string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, e := filepath.EvalSymlinks(exe); e == nil {
		exe = r
	}
	staged := exe + ".download"
	if err := copyFile(dl, staged); err != nil {
		return err
	}
	os.Remove(dl)
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(staged)
		return err
	}
	if err := os.Rename(staged, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = relaunchEnv()
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		os.Remove(exe)
		os.Rename(old, exe)
		return err
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

// cleanupOldLauncher removes what an update leaves behind (the old .exe can only go once it has exited).
func cleanupOldLauncher() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	for _, suf := range []string{".old", ".download", ".download.part"} {
		os.Remove(exe + suf)
	}
	if strings.HasSuffix(strings.ToLower(exe), ".exe") {
		base := exe[:len(exe)-4]
		os.Remove(base + ".exe.download")
		os.Remove(base + ".exe.download.part")
	}
}
