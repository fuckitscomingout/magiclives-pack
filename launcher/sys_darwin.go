package main

import (
	"fmt"
	"os/exec"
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
		if ours, game := ofFleshCraft(lay, line); ours && !strings.HasPrefix(line, "/usr/bin/open") {
			pid, _ := strconv.Atoi(id)
			list = append(list, process{pid, game})
		}
	}
	return list
}

// startPrism starts Prism. When it only starts the game, it stays behind the launcher and does not take the keyboard.
func startPrism(lay layout, args ...string) error {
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
		if !p.game {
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

func chooseFile() (string, error) {
	const script = `POSIX path of (choose file with prompt "Choose FleshCraft-Files: the zip, or fleshcraft-files.json in the folder")`
	out, _ := exec.Command("/usr/bin/osascript", "-e", script).Output()
	return strings.TrimSpace(string(out)), nil
}
