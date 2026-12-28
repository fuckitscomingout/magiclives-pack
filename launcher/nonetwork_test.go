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
