package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func totalRAMMB() int {
	b, err := os.ReadFile("/proc/meminfo")
	if err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemTotal:" {
				kb, _ := strconv.Atoi(f[1])
				return kb / 1024
			}
		}
	}
	return 8192
}

func hideWindow(cmd *exec.Cmd) {}

func prismRunning(lay layout) bool {
	return exec.Command("pgrep", "-f", lay.PrismDir+"/").Run() == nil
}

func startPrism(lay layout) error {
	return exec.Command(lay.PrismExe, prismArgs(lay, hasAccount(lay))...).Start()
}

func copyToClipboard(text string) error {
	cmd := exec.Command("xclip", "-selection", "clipboard")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func openURL(u string) error { return exec.Command("xdg-open", u).Start() }
