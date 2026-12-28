package main

import (
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

func getLayout() layout {
	if own := os.Getenv("ML_ROOT"); own != "" {
		return windowsLayout("", own)
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, "AppData", "Local")
	}
	lay := windowsLayout(base, "")
	if shared := os.Getenv("ProgramData"); shared != "" && !javaCanRead(base) && !fileExists(filepath.Join(lay.MC, "saves")) {
		return windowsLayout(shared, "") // no worlds yet, so the game never ran in the player's own folder
	}
	return lay
}

// javaCanRead says whether Java 17 can run from this folder. It knows only the letters of the alphabet that Windows is
// set to: a Russian user name on an English Windows stops it before it says a word.
func javaCanRead(dir string) bool {
	text, err := windows.UTF16FromString(dir)
	if err != nil {
		return true
	}
	// Windows may give a short form without such letters, like C:\Users\E431~1. Java looks up the real name behind it.
	long := make([]uint16, windows.MAX_LONG_PATH)
	if n, err := windows.GetLongPathName(&text[0], &long[0], uint32(len(long))); err == nil && int(n) < len(long) {
		text = long[:n+1]
	}
	var lost uint32
	const ansi, exactly = 0, 0x400 // CP_ACP, WC_NO_BEST_FIT_CHARS
	windows.NewLazySystemDLL("kernel32.dll").NewProc("WideCharToMultiByte").Call(ansi, exactly, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)), 0, 0, 0, uintptr(unsafe.Pointer(&lost)))
	return lost == 0
}
