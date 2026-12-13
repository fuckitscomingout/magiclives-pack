package main

import _ "embed"

//go:embed assets/index.html
var indexHTML []byte

//go:embed assets/logo.png
var logoPNG []byte

//go:embed assets/prism-icon.png
var prismIconPNG []byte

//go:embed assets/FleshCraft.ico
var iconICO []byte

//go:embed assets/FleshCraft.icns
var iconICNS []byte

//go:embed assets/window.js
var windowJS []byte
