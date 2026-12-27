package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed assets/window.js
var windowJS []byte

// openWindow shows the page in a native window (WebKit, through macOS's own script runner), or in the browser when that
// does not work.
func openWindow(u *ui) {
	root := u.l.lay.Root
	os.MkdirAll(root, 0o755)
	js, icon := filepath.Join(root, "window.js"), filepath.Join(root, "FleshCraft.png")
	os.WriteFile(js, windowJS, 0o644)
	os.WriteFile(icon, logoPNG, 0o644)
	if os.Getenv("ML_NO_WEBVIEW") == "" {
		cmd := exec.Command("/usr/bin/osascript", "-l", "JavaScript", js, u.url, windowTitle, fmt.Sprint(windowW), fmt.Sprint(windowH), icon)
		var errs strings.Builder
		cmd.Stderr = &errs
		start := time.Now()
		if err := cmd.Start(); err == nil {
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case err := <-done:
				if time.Since(start) > 3*time.Second || u.asked.Load() > 0 {
					u.close()
					return
				}
				u.l.say(fmt.Sprintf("The window did not open (%v %s); using the browser", err, strings.TrimSpace(errs.String())))
			case <-u.quit:
				cmd.Process.Kill()
				return
			}
		}
	}
	exec.Command("/usr/bin/open", u.url).Run()
	go u.watch()
	<-u.quit
}

func uiFatal(msg string) {
	exec.Command("/usr/bin/osascript", "-e", "display dialog "+fmt.Sprintf("%q", msg)+" with title \"FleshCraft\" buttons {\"OK\"}").Run()
}
