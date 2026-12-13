package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func runSetup(st *state, ramMB int) error {
	lay := getLayout()
	if err := os.MkdirAll(lay.Root, 0o755); err != nil {
		return err
	}
	st.openLog("setup-log.txt", false)
	st.say(fmt.Sprintf("FleshCraft Setup %s (%s/%s, %s).", launcherVersion, runtime.GOOS, runtime.GOARCH, time.Now().Format("2006-01-02 15:04")))
	st.say("Everything goes into " + lay.Root + ". An old CurseForge install is not touched.")
	if prismRunning(lay) {
		return fmt.Errorf("Prism Launcher or the game is still open")
	}
	if err := installPrism(st, lay); err != nil {
		return err
	}
	if err := configurePrism(st, lay, ramMB); err != nil {
		return err
	}
	if err := makeInstance(st, lay, ramMB); err != nil {
		return err
	}
	if err := addServerListAndUpdater(st, lay); err != nil {
		return err
	}
	st.step(5, 5, "Putting the FleshCraft icon on your Desktop")
	if err := makeShortcuts(st, lay); err != nil {
		st.say(fmt.Sprintf("   (Couldn't make the Desktop icon: %v. You can still start Prism Launcher from %s.)", err, lay.PrismDir))
	}
	st.set(func(s *state) { s.Step, s.Percent, s.Installed = 6, 100, true })
	st.say("")
	st.say("FleshCraft is installed!")
	st.say("   The FleshCraft server (" + serverAddr + ") is in your Multiplayer list.")
	st.say("From now on, just double-click \"FleshCraft\" on your Desktop. It updates itself.")
	if !hasAccount(lay) {
		st.set(func(s *state) { s.FirstSignIn = true })
		st.say("First time only: Prism asks you to sign in with your Microsoft account. Do that, then press Launch.")
	}
	return nil
}

func launchAfterSetup(st *state) error {
	if os.Getenv("ML_NO_LAUNCH") != "" {
		return nil
	}
	st.say("Starting FleshCraft now...")
	if err := startPrism(getLayout()); err != nil {
		st.say(fmt.Sprintf("   (Couldn't start Prism: %v)", err))
		return err
	}
	return nil
}
