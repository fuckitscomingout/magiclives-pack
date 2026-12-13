//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func swapAndRelaunch(dl string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, e := filepath.EvalSymlinks(exe); e == nil {
		exe = r
	}
	defer os.Remove(dl)
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 && runtime.GOOS == "darwin" {
		// running inside an .app: swap the whole bundle
		app := exe[:i+4]
		stage := app + ".update"
		os.RemoveAll(stage)
		if err := unzipTo(dl, stage, ""); err != nil {
			os.RemoveAll(stage)
			return err
		}
		apps, _ := filepath.Glob(filepath.Join(stage, "*.app"))
		if len(apps) == 0 {
			os.RemoveAll(stage)
			return fmt.Errorf("no .app in the update")
		}
		old := app + ".old"
		os.RemoveAll(old)
		if err := os.Rename(app, old); err != nil {
			os.RemoveAll(stage)
			return err
		}
		if err := os.Rename(apps[0], app); err != nil {
			os.Rename(old, app)
			os.RemoveAll(stage)
			return err
		}
		os.RemoveAll(stage)
		exec.Command("/usr/bin/xattr", "-dr", "com.apple.quarantine", app).Run()
		args := append([]string{"-n", app, "--args"}, os.Args[1:]...)
		cmd := exec.Command("/usr/bin/open", args...)
		cmd.Env = relaunchEnv()
		if err := cmd.Run(); err != nil {
			os.RemoveAll(app)
			os.Rename(old, app)
			return err
		}
		os.RemoveAll(old)
		return nil
	}
	// a plain copy (the starter in Application Support): swap just the program
	zb, err := os.ReadFile(dl)
	if err != nil {
		return err
	}
	bin := zb
	if len(zb) > 4 && string(zb[:4]) == "PK\x03\x04" {
		if bin, err = binFromZip(zb); err != nil {
			return err
		}
	}
	if err := os.WriteFile(exe+".new", bin, 0o755); err != nil {
		return err
	}
	if err := os.Rename(exe+".new", exe); err != nil {
		os.Remove(exe + ".new")
		return err
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = relaunchEnv()
	return cmd.Start()
}

func cleanupOldLauncher() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	os.Remove(exe + ".new")
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
		os.RemoveAll(exe[:i+4] + ".old")
		os.RemoveAll(exe[:i+4] + ".update")
	}
}
