// FleshCraft Setup / FleshCraft starter.
//
// One program does both jobs:
//   - run with no arguments it installs or repairs FleshCraft (Prism Launcher, Java, the pack, a Desktop icon);
//   - run with --play (the Desktop / Start Menu icon) it updates the launcher and the pack, then opens FleshCraft.
//
// The game opens to the Minecraft main menu. The FleshCraft server stays in the Multiplayer list.
package main

import (
	"fmt"
	"os"
)

const (
	launcherVersion  = "1.1.2"
	packURLDefault   = "https://raw.githubusercontent.com/fuckitscomingout/magiclives-pack/main/pack.toml"
	updateURLDefault = "https://github.com/fuckitscomingout/magiclives-pack/releases/latest/download/launcher.json"
	prismAPIDefault  = "https://api.github.com/repos/PrismLauncher/PrismLauncher/releases/latest"
	prismFallback    = "11.1.1"
	instanceFolder   = "MagicLives" // folder name inside Prism's instances (kept from the first installs)
	instanceName     = "FleshCraft" // name shown in Prism
	serverAddr       = "15.235.4.37:25628"
)

// download locations (variables so tests can point them at a local server)
var (
	bootstrapPinned = "https://github.com/packwiz/packwiz-installer-bootstrap/releases/download/v0.0.3/packwiz-installer-bootstrap.jar"
	bootstrapSHA256 = "a8fbb24dc604278e97f4688e82d3d91a318b98efc08d5dbfcbcbcab6443d116c"
	bootstrapLatest = "https://github.com/packwiz/packwiz-installer-bootstrap/releases/latest/download/packwiz-installer-bootstrap.jar"
	installerLatest = "https://github.com/packwiz/packwiz-installer/releases/latest/download/packwiz-installer.jar"
)

func packURL() string { return env("ML_PACK_URL", packURLDefault) }

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func modeFromArgs(args []string) string {
	for _, a := range args {
		if a == "--play" || a == "-play" {
			return "play"
		}
	}
	return "setup"
}

func main() {
	mode := modeFromArgs(os.Args[1:])
	cleanupOldLauncher()
	st := newState(mode)
	if os.Getenv("ML_NO_GUI") != "" {
		var err error
		if mode == "play" {
			err = runPlay(st, true)
		} else {
			err = runSetup(st, 0)
			if err == nil {
				err = launchAfterSetup(st)
			}
		}
		if err != nil {
			st.say(fmt.Sprintf("Something went wrong: %v", err))
			os.Exit(1)
		}
		return
	}
	runGUI(st)
}
