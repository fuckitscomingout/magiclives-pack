//go:build !windows

package main

import (
	"os"
	"syscall"
)

// lockFile keeps other launchers off p until unlock is called. Without wait, ok is false when one of them has it.
func lockFile(p string, wait bool) (unlock func(), ok bool) {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return func() {}, true // a folder that cannot be written shows itself soon enough
	}
	how := syscall.LOCK_EX
	if !wait {
		how |= syscall.LOCK_NB
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		f.Close()
		return func() {}, false
	}
	return func() { f.Close() }, true
}
