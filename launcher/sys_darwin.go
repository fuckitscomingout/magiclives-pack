package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func totalRAMMB() int {
	v, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 8192
	}
	return int(v / (1 << 20))
}

func processes(lay layout) (list []process) {
	out, _ := exec.Command("/bin/ps", "-axww", "-o", "pid=,command=").Output()
	for _, l := range strings.Split(string(out), "\n") {
		id, line, _ := strings.Cut(strings.TrimSpace(l), " ")
		pid, _ := strconv.Atoi(id)
		if p, ok := fromLine(lay, pid, line); ok && !strings.HasPrefix(line, "/usr/bin/open") {
			list = append(list, p)
		}
	}
	return list
}

// startPrism starts Prism. When it only starts the game, it stays behind the launcher and does not take the keyboard.
func startPrism(lay layout, args ...string) error {
	// Prism's updater asks from the second start on whether it may look for updates, in front of the game. The answer is no,
	// unless the player has given another one. It is not in Prism's own settings file
	const prism, updates = "org.prismlauncher.PrismLauncher", "SUEnableAutomaticChecks"
	if exec.Command("/usr/bin/defaults", "read", prism, updates).Run() != nil {
		exec.Command("/usr/bin/defaults", "write", prism, updates, "-bool", "false").Run()
	}
	how := []string{"-n", "-a", lay.PrismApp, "--args"}
	if slices.Contains(args, "--launch") {
		how = append([]string{"-g"}, how...)
	}
	return exec.Command("/usr/bin/open", append(how, args...)...).Run()
}

func javaBox(layout) bool { return false } // only on Windows

// showPrism brings Prism's windows to the front.
func showPrism(lay layout) {
	for _, p := range processes(lay) {
		if p.ours && !p.game {
			exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", fmt.Sprintf(
				"ObjC.import('AppKit'); $.NSRunningApplication.runningApplicationWithProcessIdentifier(%d).activateWithOptions(3)", p.pid)).Run()
		}
	}
}

func copyToClipboard(text string) error {
	cmd := exec.Command("/usr/bin/pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func openFolder(p string) error { return exec.Command("/usr/bin/open", p).Start() }

// launcherFolder is the folder that holds our app in the Finder. macOS runs an app that was just downloaded from a hidden
// read-only copy, with nothing next to it. That copy is a mount, and the mount knows where the app really is.
func launcherFolder() string {
	exe, _ := os.Executable()
	app, _, _ := strings.Cut(exe, ".app/Contents/MacOS/")
	var fs unix.Statfs_t
	if unix.Statfs(exe, &fs) == nil && unix.ByteSliceToString(fs.Fstypename[:]) == "nullfs" {
		app = unix.ByteSliceToString(fs.Mntfromname[:])
	}
	return filepath.Dir(app)
}

func chooseFile() (string, error) {
	const script = `POSIX path of (choose file with prompt "Choose the FleshCraft file you downloaded")`
	out, _ := exec.Command("/usr/bin/osascript", "-e", script).Output()
	return strings.TrimSpace(string(out)), nil
}
