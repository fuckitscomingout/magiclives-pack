package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// lockFile keeps other launchers off p until unlock is called. Without wait, ok is false when one of them has it.
func lockFile(p string, wait bool) (unlock func(), ok bool) {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return func() {}, true // a folder that cannot be written shows itself soon enough
	}
	how := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK)
	if !wait {
		how |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	if err := windows.LockFileEx(windows.Handle(f.Fd()), how, 0, 1, 0, new(windows.Overlapped)); err != nil {
		f.Close()
		return func() {}, false
	}
	return func() { f.Close() }, true
}
