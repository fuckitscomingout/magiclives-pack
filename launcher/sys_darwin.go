package main

import (
	"os/exec"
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

func startPrism(lay layout, args ...string) error {
	return exec.Command("/usr/bin/open", append([]string{"-n", "-a", lay.PrismApp, "--args"}, args...)...).Run()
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
