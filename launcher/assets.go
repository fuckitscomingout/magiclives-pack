package main

import "embed"

// ui is the launcher's page: layout, drawing code, letters. It is served from inside this program (see ui.go).
//
//go:embed assets/ui
var uiFiles embed.FS

//go:embed assets/logo.png
var logoPNG []byte

//go:embed assets/prism-icon.png
var prismIconPNG []byte

//go:embed assets/FleshCraft.ico
var iconICO []byte

//go:embed assets/FleshCraft.icns
var iconICNS []byte
