//go:build !darwin

package main

import (
	"slices"
	"testing"
)

// A browser that serves as the window warns about --host-resolver-rules in a white bar, unless --test-type is there too.
func TestBrowserWindowIsOfflineWithoutAWarning(t *testing.T) {
	for _, flag := range append([]string{"--test-type"}, noNetwork...) {
		if !slices.Contains(browserFlags, flag) {
			t.Errorf("the browser window is started without %s", flag)
		}
	}
}

// The hum begins with the window only because the engine is told that it may.
func TestTheHumNeedsNoClick(t *testing.T) {
	const flag = "--autoplay-policy=no-user-gesture-required"
	if !slices.Contains(engineFlags, flag) || !slices.Contains(browserFlags, flag) {
		t.Errorf("no %s", flag)
	}
}
