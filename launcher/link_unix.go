//go:build !windows

package main

import "os"

func makeLink(to, at string) error { return os.Symlink(to, at) }
