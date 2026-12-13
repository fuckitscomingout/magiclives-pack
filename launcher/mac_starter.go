package main

import (
	"fmt"
	"strings"
)

func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

// starterScript is the program inside Desktop/FleshCraft.app. It runs the installed launcher; if that copy is
// missing it opens Prism directly. No server join either way.
func starterScript(lay layout) string {
	return fmt.Sprintf("#!/bin/bash\n# FleshCraft starter (made by FleshCraft Setup)\nL=%s\nAPP=%s\nDATA=%s\n"+
		"if [ -x \"$L\" ]; then exec \"$L\" --play; fi\n"+
		"if grep -q '\"type\"' \"$DATA/accounts.json\" 2>/dev/null; then\n  exec open -n -a \"$APP\" --args -d \"$DATA\" --launch %s\n"+
		"else\n  exec open -n -a \"$APP\" --args -d \"$DATA\"\nfi\n", shq(lay.Starter), shq(lay.PrismApp), shq(lay.Data), instanceFolder)
}

const starterPlist = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n<plist version=\"1.0\"><dict>\n<key>CFBundleExecutable</key><string>FleshCraft</string>\n<key>CFBundleIdentifier</key><string>com.magiclives.play</string>\n<key>CFBundleName</key><string>FleshCraft</string>\n<key>CFBundleDisplayName</key><string>FleshCraft</string>\n<key>CFBundlePackageType</key><string>APPL</string>\n<key>CFBundleIconFile</key><string>FleshCraft</string>\n<key>LSUIElement</key><true/>\n</dict></plist>\n"
