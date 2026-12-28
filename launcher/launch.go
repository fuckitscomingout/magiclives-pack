package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// marks are lines that Prism and the game write while they start. Each one moves the progress on, so what the player
// sees is where the game really is. The last one means that the game's own window is up.
var marks = []struct {
	log, text string
	percent   float64
	status    string
}{
	{"prism", "Settings loaded", 12, "Opening the engine"},
	{"prism", "Accounts loaded", 20, "Opening the engine"},
	{"prism", "\" launching", 28, "Checking the game"},
	{"prism", "Java checker succeeded", 38, "Checking the game"},
	{"prism", "Applying \"net.minecraftforge\"", 46, "Checking the game"},
	{"prism", "-Djava.library.path=", 54, "Starting the game"},
	{"game", "ModLauncher running", 66, "Starting the game"},
	{"game", "ModLauncher 1", 74, "Loading the mods"},
	{"game", "Loading ImmediateWindowProvider", 82, "Loading the mods"},
	{"game", "Trying GL version", 90, "Opening its eye"},
	{"game", "got version", 100, "It is awake"},
	{"game", "Backend library: LWJGL", 100, "It is awake"}, // for a game that has Forge's early window turned off
}

const (
	gameBegins    = 54               // the mark where Prism starts the game itself
	javaTimeout   = 8 * time.Second  // after that mark the game must be there, or it is gone again
	windowTimeout = 90 * time.Second // the game runs but never said that its window is up
	quietTimeout  = 25 * time.Second // nothing new happened: Prism is probably asking something
	startTimeout  = 20 * time.Second // Prism did not even start
)

// play starts the game with files that are already on this computer, through the offline profile, and follows it until
// its window is up.
func (l *launcher) play() error {
	l.openLog("play-log.txt")
	lay := l.lay
	l.mu.Lock()
	stop := l.stop
	l.mu.Unlock()
	defer func() { l.mu.Lock(); l.stop = nil; l.mu.Unlock() }()
	l.progress(3, "Waking it up", "Everything it needs is on this computer")
	if _, game := running(lay); game {
		return &problem{"It is already open", "FleshCraft is running. Look for its window, or close it and try again."}
	}
	if missing := missingGameFiles(lay); len(missing) > 0 {
		l.say("Missing: " + strings.Join(missing, ", "))
		what := "One of Minecraft's own files is missing"
		if len(missing) > 1 {
			what = fmt.Sprintf("%d of Minecraft's own files are missing", len(missing))
		}
		return &problem{"Something is missing", what + ". Open Options, then Account, and press Launch in Prism once so it can fetch what is missing."}
	}
	name := accountName(lay)
	if name == "" {
		return &problem{"Nobody has signed in", "Open Options, then Account, and sign in once with your Microsoft account."}
	}
	if findJava(lay) == "" {
		return &problem{"Java is missing", "Minecraft runs on Java 17. Open Options, then Game files, and choose FleshCraft-Files to put it back."}
	}
	mem, vers := l.memory(), componentVersions(lay.Inst)
	if err := writeOfflineProfile(lay, mem); err != nil {
		return err
	}
	about := fmt.Sprintf("Minecraft %s, Forge %s, %.3g GB of memory", vers["net.minecraft"], vers["net.minecraftforge"], float64(mem)/1024)
	l.say(fmt.Sprintf("Starting FleshCraft offline as %s: %s", name, about))

	select {
	case <-stop:
		return errStopped
	default:
	}
	if prism, _ := running(lay); prism {
		l.say("Closing the Prism Launcher that the last start left open")
		stopAll(lay) // after a crash it stays open to show its log, and would take our start over: then nobody could follow it
	}
	os.Remove(prismLog(lay))
	earlier := firstLine(gameLog(lay))
	if err := startPrism(lay, "-d", offlineDir(lay), "--launch", instanceName, "--offline", name); err != nil {
		return err
	}
	began, moved, seen, ran, asked, gone, next := time.Now(), time.Now(), false, false, false, 0, 0
	for tick := 0; ; tick++ {
		select {
		case <-stop:
			l.say("Stopped by the player")
			stopAll(lay)
			return errStopped
		case <-time.After(150 * time.Millisecond):
		}
		logs := map[string]string{"prism": readText(prismLog(lay))}
		if first := firstLine(gameLog(lay)); first != "" && first != earlier {
			logs["game"] = readText(gameLog(lay))
		}
		for i := len(marks) - 1; i >= next; i-- {
			if m := marks[i]; strings.Contains(logs[m.log], m.text) {
				l.progress(m.percent, m.status, about)
				l.say(fmt.Sprintf("   %5.1f s  %s (%.0f%%)", time.Since(began).Seconds(), m.status, m.percent))
				next, moved = i+1, time.Now()
				if m.percent == 100 {
					return nil
				}
				break
			}
		}
		if tick%5 != 0 {
			continue
		}
		prism, game := running(lay)
		seen = seen || prism || game
		begun := next > 0 && marks[next-1].percent >= gameBegins // before that, Prism only tries out Java
		ran = ran || begun && (game || time.Since(moved) > javaTimeout)
		if game || prism && !ran {
			gone = 0
		} else {
			gone++
		}
		noJava := logs["game"] == "" && javaBox(lay)
		switch {
		case !seen && time.Since(began) > startTimeout:
			return &problem{"Prism did not start", "Prism Launcher did not open. Your virus scanner may be holding it back. Try again, or choose the game files again under Options."}
		case seen && gone >= 3 || noJava:
			stopAll(lay) // Prism stays open after a crash to show its log; the launcher tells it in its own window
			return l.whyItStopped(logs["prism"], noJava || ran && logs["game"] == "")
		case game && time.Since(began) > windowTimeout:
			l.say("The game is running, but it did not say that its window is up")
			return nil
		case !game && time.Since(moved) > quietTimeout && !asked:
			asked = true
			l.progress(marks[max(next-1, 0)].percent, "Prism has a question", "Look for the Prism Launcher window")
			showPrism(lay)
		}
	}
}

// whyItStopped finds the most likely reason. A game that never wrote a line had no working Java.
func (l *launcher) whyItStopped(log string, silent bool) error {
	for _, line := range strings.Split(log, "\n") {
		if strings.Contains(line, "Critical") && !strings.Contains(line, "launcher.task.net") && !strings.Contains(line, "Translations") { // not the tries that end in the dead end
			l.say("   Prism: " + strings.TrimSpace(line))
		}
	}
	if silent {
		return &problem{"Java could not start", "Most often that means too much memory for this computer. Choose less under Memory, then try again."}
	}
	return &problem{"It closed again", "The game stopped before its window opened. Try again. If it happens twice, copy the details and send them to Idir."}
}

func firstLine(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, 300)
	n, _ := f.Read(b)
	line, _, _ := strings.Cut(string(b[:n]), "\n")
	return line
}

// openPrism opens Prism the normal way, with the internet, for signing in. It only happens when the player asks for it.
// The update command and the server join of older launchers are taken out first, so Launch in Prism uses neither.
func (l *launcher) openPrism() error {
	lay := l.lay
	p := filepath.Join(lay.Inst, "instance.cfg")
	if text := readText(p); text != "" {
		clean, _ := removeAutoJoin(setCfg(text, "PreLaunchCommand", ""))
		if clean != text {
			os.WriteFile(p, []byte(clean), 0o644)
		}
	}
	l.say("Opening Prism Launcher for the player's account")
	if runtime.GOOS == "darwin" {
		return startPrism(lay, "-d", lay.Data)
	}
	return startPrism(lay)
}
