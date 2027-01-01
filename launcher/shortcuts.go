package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// copySelf keeps a copy of this program in the FleshCraft folder. The Desktop icon opens that copy, so the file the
// player downloaded can be thrown away.
func copySelf(lay layout) error {
	exe, err := os.Executable()
	if err != nil || samePath(exe, lay.Starter) || savedIsNewer(lay) && fileExists(lay.Starter) {
		return err
	}
	b, err := readProgram(exe)
	if err != nil {
		return err
	}
	// an older download that is opened later reads this, and leaves the copy alone
	note := func() { os.WriteFile(filepath.Join(lay.Root, launcherSaved), []byte(launcherVersion), 0o644) }
	if cur, err := os.ReadFile(lay.Starter); err == nil && bytes.Equal(cur, b) {
		note()
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(lay.Starter), 0o755); err != nil {
		return err
	}
	fresh, old := lay.Starter+".new", lay.Starter+".old"
	if err := os.WriteFile(fresh, b, 0o755); err != nil {
		return err
	}
	// Windows cannot replace a program that is running, but it can rename it out of the way
	os.Remove(old)
	os.Rename(lay.Starter, old)
	if err := os.Rename(fresh, lay.Starter); err != nil {
		os.Rename(old, lay.Starter)
		os.Remove(fresh)
		return err
	}
	os.Remove(old)
	note()
	return nil
}

func desktopDir() string {
	if v := os.Getenv("ML_DESKTOP"); v != "" {
		return v
	}
	return systemDesktop()
}

func homeDir(p ...string) string {
	h, _ := os.UserHomeDir()
	return filepath.Join(append([]string{h}, p...)...)
}

func hasPrefixFold(s, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
}
