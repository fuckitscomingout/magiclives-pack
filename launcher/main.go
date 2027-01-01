// The FleshCraft launcher.
//
// It installs FleshCraft from files that are already on this computer, lets the player choose the game's memory, and
// starts the game. Before each start it brings FleshCraft and itself up to date from the pack's GitHub releases (see
// update.go). While it installs, the shader comes from Modrinth (see shader.go). Without the internet it installs and starts
// what it has. There is no server address in this program. Its window is a page this program serves to itself on
// 127.0.0.1 (see ui.go).
//
// The game is started by Prism Launcher, which signs the player in with Microsoft, so Minecraft can join servers. Without
// the internet it starts in a separate offline profile instead (see launch.go and profile.go).
package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

const (
	launcherVersion = "1.6.1"
	instanceFolder  = "MagicLives" // folder name inside Prism's instances (kept from the first installs)
	instanceName    = "FleshCraft" // name shown in Prism, and the folder name in the offline profile
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	l := newLauncher()
	l.updated = slices.Contains(os.Args[1:], "--go")
	l.goOn = l.updated && slices.Contains(os.Args[1:], "--play")
	// for scripts and tests: ML_NO_GUI=install or ML_NO_GUI=play does the job without a window
	if job := os.Getenv("ML_NO_GUI"); job != "" {
		l.echo = true
		var err error
		if job == "install" {
			err = l.install()
		}
		if job == "play" {
			err = l.updateThenPlay()
		}
		if errors.Is(err, errRestarted) {
			return
		}
		if err != nil {
			fmt.Println("Something went wrong:", err)
			os.Exit(1)
		}
		return
	}
	runGUI(l)
}
