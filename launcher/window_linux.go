package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// openWindow uses a Chrome-family browser as the window, in its own profile, with all of its own networking off.
func openWindow(u *ui) {
	dir := filepath.Join(u.l.lay.Root, "window")
	os.MkdirAll(dir, 0o755)
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable", "brave-browser"} {
		exe, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		args := append([]string{"--app=" + u.url, "--user-data-dir=" + dir, "--class=FleshCraft", "--ozone-platform-hint=auto",
			fmt.Sprintf("--window-size=%d,%d", windowW, windowH)}, browserFlags...)
		args = append(args, strings.Fields(os.Getenv("ML_BROWSER_FLAGS"))...) // for tests on computers without a graphics card
		cmd := exec.Command(exe, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if cmd.Start() != nil {
			continue
		}
		started, closed := time.Now(), make(chan struct{})
		go func() { cmd.Wait(); close(closed) }()
		go u.watch()
		select {
		case <-closed:
			if time.Since(started) < 3*time.Second {
				<-u.quit // a launcher window was open already, and the browser added this one to it
			}
			u.close()
		case <-u.quit:
			syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
			<-closed
		}
		return
	}
	u.l.say("No Chrome, Chromium, Edge or Brave here; opening the launcher in the normal browser")
	exec.Command("xdg-open", u.url).Start()
	go u.watch()
	<-u.quit
}

func uiFatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	exec.Command("zenity", "--error", "--title=FleshCraft", "--text="+msg).Run()
}
