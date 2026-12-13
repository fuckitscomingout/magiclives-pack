package main

import (
	"fmt"
	"os"
	"time"
)

func openWindow(u *ui, title string, w, h int) {
	fmt.Println("Open", u.url)
	openURL(u.url)
	go u.watchHeartbeat()
	select {
	case <-u.quit:
	case <-time.After(2 * time.Hour):
	}
}

func uiFatal(msg string) { fmt.Fprintln(os.Stderr, msg) }
