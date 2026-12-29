//go:build !darwin

package main

import (
	"os/exec"
	"time"
)

// follow waits until the browser that serves as our window is closed, or until the launcher wants to end.
func (u *ui) follow(browser *exec.Cmd) {
	started, closed := time.Now(), make(chan struct{})
	go func() { browser.Wait(); close(closed) }()
	go u.watch()
	select {
	case <-closed:
		if time.Since(started) < 3*time.Second {
			<-u.quit // a launcher window was open already, and the browser added this one to it
		}
		u.close()
	case <-u.quit:
	}
}
