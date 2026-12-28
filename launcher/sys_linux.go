package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func launcherFolder() string { exe, _ := os.Executable(); return filepath.Dir(exe) }

func totalRAMMB() int {
	for _, l := range strings.Split(readText("/proc/meminfo"), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemTotal:" {
			kb, _ := strconv.Atoi(f[1])
			return kb / 1024
		}
	}
	return 8192
}

// processes lists our own Prism and the game it started, by the paths in their command lines.
func processes(lay layout) (list []process) {
	all, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, p := range all {
		line := strings.ReplaceAll(readText(p), "\x00", " ")
		if ours, game := ofFleshCraft(lay, line); ours {
			pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(p)))
			list = append(list, process{pid, game})
		}
	}
	return list
}

func startPrism(lay layout, args ...string) error {
	cmd := exec.Command(lay.PrismExe, args...)
	cmd.Dir = lay.PrismDir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // it stays open when the launcher closes
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func javaBox(layout) bool { return false } // only on Windows
func showPrism(layout)    {}               // it opens in front by itself

func copyToClipboard(text string) error {
	var err error
	for _, tool := range [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "-ib"}} {
		if tool[0] == "wl-copy" && os.Getenv("WAYLAND_DISPLAY") == "" {
			continue
		}
		cmd := exec.Command(tool[0], tool[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if err = cmd.Run(); err == nil {
			return nil
		}
	}
	return err
}

func openFolder(p string) error { return exec.Command("xdg-open", p).Start() }

func chooseFile() (string, error) {
	const title = "Choose FleshCraft-Files (the zip, or fleshcraft-files.json in the folder)"
	for _, tool := range [][]string{
		{"zenity", "--file-selection", "--title=" + title, "--file-filter=FleshCraft files | *.zip fleshcraft-files.json"},
		{"kdialog", "--title", title, "--getopenfilename", ".", "FleshCraft files (*.zip fleshcraft-files.json)"},
	} {
		if _, err := exec.LookPath(tool[0]); err == nil {
			out, _ := exec.Command(tool[0], tool[1:]...).Output()
			return strings.TrimSpace(string(out)), nil
		}
	}
	return "", &problem{"No file window here", "Put the FleshCraft-Files folder next to this launcher; it finds it there by itself."}
}
