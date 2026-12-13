package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// openWindow shows the page in a small native window (WebKit via JavaScript for Automation), or the browser.
func openWindow(u *ui, title string, w, h int) {
	lay := getLayout()
	os.MkdirAll(lay.Root, 0o755)
	js := filepath.Join(lay.Root, "window.js")
	icon := filepath.Join(lay.Root, "FleshCraft.png")
	os.WriteFile(js, windowJS, 0o644)
	os.WriteFile(icon, logoPNG, 0o644)
	if os.Getenv("ML_NO_WEBVIEW") == "" {
		cmd := exec.Command("/usr/bin/osascript", "-l", "JavaScript", js, u.url, title, fmt.Sprint(w), fmt.Sprint(h), icon)
		var errb strings.Builder
		cmd.Stderr = &errb
		start := time.Now()
		if err := cmd.Start(); err == nil {
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case err := <-done:
				if time.Since(start) > 3*time.Second {
					u.close()
					return
				}
				u.st.say(fmt.Sprintf("   (window: %v %s; using the browser instead)", err, strings.TrimSpace(errb.String())))
			case <-u.quit:
				cmd.Process.Kill()
				return
			}
		}
	}
	exec.Command("/usr/bin/open", u.url).Run()
	go u.watchHeartbeat()
	select {
	case <-u.quit:
	case <-time.After(2 * time.Hour):
	}
}

func uiFatal(msg string) {
	exec.Command("/usr/bin/osascript", "-e", "display dialog "+fmt.Sprintf("%q", msg)+" with title \"FleshCraft\" buttons {\"OK\"}").Run()
}
