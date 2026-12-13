package main

import (
	"os/exec"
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

func hideWindow(cmd *exec.Cmd) {}

func prismRunning(lay layout) bool {
	return exec.Command("/usr/bin/pgrep", "-f", lay.PrismApp+"/").Run() == nil
}

func startPrism(lay layout) error {
	args := append([]string{"-n", "-a", lay.PrismApp, "--args"}, prismArgs(lay, hasAccount(lay))...)
	return exec.Command("/usr/bin/open", args...).Run()
}

func copyToClipboard(text string) error {
	cmd := exec.Command("/usr/bin/pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func openURL(u string) error { return exec.Command("/usr/bin/open", u).Start() }
