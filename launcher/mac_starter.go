package main

import (
	"fmt"
	"strings"
)

func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

// starterScript is the program inside Desktop/FleshCraft.app. It opens the installed launcher and does nothing else.
func starterScript(lay layout) string {
	return fmt.Sprintf("#!/bin/bash\n# FleshCraft starter (made by FleshCraft Setup)\nL=%s\n"+
		"if [ -x \"$L\" ]; then exec \"$L\" --play; fi\n"+
		"exec osascript -e 'display dialog \"The FleshCraft launcher is missing. Open FleshCraft Launcher again to put it back.\" with title \"FleshCraft\" buttons {\"OK\"} default button 1'\n",
		shq(lay.Starter))
}

const starterPlist = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n<plist version=\"1.0\"><dict>\n<key>CFBundleExecutable</key><string>FleshCraft</string>\n<key>CFBundleIdentifier</key><string>com.magiclives.play</string>\n<key>CFBundleName</key><string>FleshCraft</string>\n<key>CFBundleDisplayName</key><string>FleshCraft</string>\n<key>CFBundlePackageType</key><string>APPL</string>\n<key>CFBundleIconFile</key><string>FleshCraft</string>\n<key>LSUIElement</key><true/>\n</dict></plist>\n"
