package main

import "os"

func getLayout() layout {
	h, _ := os.UserHomeDir()
	return macLayout(h, os.Getenv("ML_ROOT"))
}
