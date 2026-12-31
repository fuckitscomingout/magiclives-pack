package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// A mark is a line that Prism or the game writes while it starts. Each one moves the progress on, so what the player
// sees is where the game really is.
type mark struct {
	log, text string
	percent   float64
	status    string
}

// marks ends with the game's own window being up.
var marks = []mark{
	{"prism", "Settings loaded", 12, "Opening the engine"},
	{"prism", "Accounts loaded", 20, "Opening the engine"},
	{"prism", "\" launching", 28, "Checking the game"},
	{"prism", signedIn, 34, "Checking the game"},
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

// onwardMarks is for a game whose first window goes on with our picture. That window shows the way to the title screen,
// so this one never says that the game is awake. Forge's red window still ends it, in case that one opened instead.
var onwardMarks = append(slices.Clone(marks[:len(marks)-4]),
	mark{"game", "Loading ImmediateWindowProvider", 86, "Loading the mods"},
	mark{"game", "[FleshCraft/Window/]: Trying GL version", 93, "Loading the mods"},
	mark{"game", "[FleshCraft/Window/]: The window is open", 100, "Loading the mods"},
	mark{"game", "[EARLYDISPLAY/]: Requested GL version", 100, "It is awake"},
	mark{"game", "Backend library: LWJGL", 100, "It is awake"})

const (
	gameBegins    = 54               // the mark where Prism starts the game itself
	javaTimeout   = 8 * time.Second  // after that mark the game must be there, or it is gone again
	windowTimeout = 90 * time.Second // the game runs but never said that its window is up
	quietTimeout  = 25 * time.Second // nothing new happened: Prism is probably asking something
	startTimeout  = 20 * time.Second // Prism did not even start
	signTimeout   = 30 * time.Second // Microsoft does not answer
	firstTimeout  = 5 * time.Minute  // how long the first start may be silent: Forge puts itself together then
	fetchTimeout  = 90 * time.Second // the first start fetches Minecraft, and nothing more arrives
)

// play starts the game and follows it until its window is up. Prism signs the player in on the way, so Minecraft can
// join servers. When Prism cannot reach the sign-in, the game starts again through the offline profile, for one player.
func (l *launcher) play() error {
	l.openLog("play-log.txt")
	lay := l.lay
	l.mu.Lock()
	stop := l.stop
	l.mu.Unlock()
	defer func() { l.mu.Lock(); l.stop = nil; l.mu.Unlock() }()
	missing := missingGameFiles(lay)
	l.mu.Lock()
	l.goesOn, l.alone, l.share = gameGoesOn(lay), false, 1
	if l.goesOn && len(missing) > 0 {
		l.share = launchersFirstPart
	} else if l.goesOn {
		l.share = launchersPart
	}
	l.mu.Unlock()
	l.way(3, "Waking it up", "")
	if _, game := running(lay); game {
		return &problem{"It is already open", "FleshCraft is running. Look for its window, or close it and try again."}
	}
	name := accountName(lay)
	if name == "" {
		return &problem{"Nobody has signed in", "Open Options, then Account, and sign in once with your Microsoft account."}
	}
	if findJava(lay) == "" {
		return &problem{"Java is missing", "Minecraft runs on Java 17. Open Options, then Game files, and choose the FleshCraft file you downloaded to put it back."}
	}
	mem, vers := l.memory(), componentVersions(lay.Inst)
	about := fmt.Sprintf("Minecraft %s, Forge %s, %.3g GB of memory", vers["net.minecraft"], vers["net.minecraftforge"], float64(mem)/1024)
	l.clearPanels()

	select {
	case <-stop:
		return errStopped
	default:
	}
	if len(missing) > 0 {
		l.say(fmt.Sprintf("First start: Prism fetches Minecraft (%d parts are missing)", len(missing)))
	}
	l.say(fmt.Sprintf("Starting FleshCraft as %s: %s", name, about))
	s := start{online: true, first: len(missing) > 0, about: about, log: prismLog(lay.Data)}
	guests := closePrism(lay)
	if guests { // another Minecraft runs in the player's Prism. That Prism takes our start over and goes on writing its log
		if fi, err := os.Stat(s.log); err == nil {
			s.from = fi.Size()
		}
	} else {
		os.Remove(s.log)
	}
	if err := prepareInstance(lay, mem); err != nil {
		return err
	}
	s.args = append(prismArgs(lay), "--launch", filepath.Base(lay.Inst), "--profile", name)
	err := l.follow(s, stop)
	if !errors.Is(err, errNoInternet) {
		return err
	}
	stopAll(lay)
	l.say("No sign-in: " + err.Error())
	if missing = missingGameFiles(lay); len(missing) > 0 {
		l.say("Missing: " + strings.Join(missing, ", "))
		return &problem{"No internet", "The first start fetches Minecraft itself, and that needs the internet. Connect this computer, then try again. After that, single-player works without it."}
	}
	about = "No internet: single-player works, servers do not."
	l.say("Starting again without the internet")
	l.way(5, "Starting offline", about)
	if err := writeOfflineProfile(lay, mem); err != nil {
		return err
	}
	s = start{about: about, log: prismLog(offlineDir(lay)), args: []string{"-d", offlineDir(lay), "--launch", instanceName, "--offline", name}}
	os.Remove(s.log)
	return l.follow(s, stop)
}

// start is one try to get the game going.
type start struct {
	args   []string
	log    string // Prism's log, and how much of it is from before
	from   int64
	about  string
	online bool
	first  bool // Prism still has to fetch Minecraft
}

// follow starts Prism and stays with it until the game's window is up.
func (l *launcher) follow(s start, stop chan struct{}) error {
	lay := l.lay
	earlier := firstLine(gameLog(lay))
	if err := startPrism(lay, s.args...); err != nil {
		return err
	}
	marks := marks
	if l.goesOn {
		marks = onwardMarks
	}
	began, moved, waits, seen, ran, asked, refused, gone, next, size, have := time.Now(), time.Now(), time.Now(), false, false, false, false, 0, 0, 0, 0
	for tick := 0; ; tick++ {
		select {
		case <-stop:
			l.say("Stopped by the player")
			stopAll(lay)
			return errStopped
		case <-time.After(150 * time.Millisecond):
		}
		text := readText(s.log)
		if int64(len(text)) >= s.from {
			text = text[s.from:]
		}
		if len(text) != size {
			size, moved = len(text), time.Now()
		}
		logs := map[string]string{"prism": text}
		if first := firstLine(gameLog(lay)); first != "" && first != earlier {
			logs["game"] = readText(gameLog(lay))
		}
		for i := len(marks) - 1; i >= next; i-- {
			if m := marks[i]; strings.Contains(logs[m.log], m.text) {
				l.way(m.percent, m.status, s.about)
				l.say(fmt.Sprintf("   %5.1f s  %s (%.0f%%)", time.Since(began).Seconds(), m.status, m.percent))
				next, moved = i+1, time.Now()
				if m.percent == 100 {
					l.mu.Lock()
					l.goesOn = l.goesOn && strings.HasPrefix(m.text, "[FleshCraft/Window/]")
					l.mu.Unlock()
					return nil
				}
				if l.goesOn && m.log == "game" { // from here on the page shows only what the game's window will show too
					l.mu.Lock()
					l.alone = true
					l.mu.Unlock()
				}
				break
			}
		}
		sign := signNone
		if s.online {
			sign = signState(text)
		}
		if sign != signWaits {
			waits = time.Now()
		}
		switch {
		case sign == signOffline:
			return fmt.Errorf("%w: Prism could not reach the sign-in", errNoInternet)
		case sign == signRefused && !refused:
			asked, refused = true, true
			l.say("Microsoft wants the player to sign in again")
			l.ask("Sign in again", "Press Yes in the Prism window")
			showPrism(lay)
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
		quiet, window := quietTimeout, windowTimeout
		if s.first {
			quiet, window = fetchTimeout, firstTimeout
			if n, all := fetched(lay); sign == signDone && !begun && all > 0 {
				if n != have {
					have, moved = n, time.Now()
				}
				if n < all {
					l.way(38+16*float64(n)/float64(all), "Fetching Minecraft", fmt.Sprintf("Only this first time: %d of %d files", n, all))
				}
			} else if begun && logs["game"] == "" {
				l.way(58, "Putting it together", "Only this first time. It can take a few minutes.")
			}
		}
		noJava := logs["game"] == "" && javaBox(lay)
		switch {
		case !seen && time.Since(began) > startTimeout:
			return &problem{"Prism did not start", "Prism Launcher did not open. Your virus scanner may be holding it back. Try again, or choose the game files again under Options."}
		case sign == signWaits && !refused && time.Since(waits) > signTimeout:
			return fmt.Errorf("%w: Microsoft did not answer", errNoInternet)
		case seen && gone >= 3 || noJava:
			stopAll(lay) // Prism stays open after a crash to show its log; the launcher tells it in its own window
			if refused && !begun {
				return &problem{"You are not signed in", "Microsoft wants you to sign in again. Try again, and press Yes when the Prism window asks."}
			}
			if s.first && !begun {
				l.whyItStopped(text, false)
				return &problem{"Something is missing", "Not everything arrived from Mojang. Check your internet, then try again. It goes on where it stopped."}
			}
			return l.whyItStopped(text, noJava || ran && logs["game"] == "")
		case game && time.Since(began) > windowTimeout && time.Since(moved) > window:
			l.say("The game is running, but it did not say that its window is up")
			return nil
		case !game && time.Since(moved) > quiet && !asked && sign != signWaits:
			asked = true
			l.ask("Prism has a question", "Look for the Prism Launcher window")
			showPrism(lay)
		}
	}
}

// way is progress on the way to the game's window. When that one goes on with the picture, it is only the first part.
func (l *launcher) way(percent float64, status, detail string) {
	l.mu.Lock()
	percent *= l.share
	l.mu.Unlock()
	l.progress(percent, status, detail)
}

func (l *launcher) ask(status, what string) {
	l.mu.Lock()
	l.job.Status, l.job.Ask = status, what
	l.mu.Unlock()
}

var errNoInternet = errors.New("no internet")

const signedIn = "Background account refresh succeeded"

// What Prism's log says about signing in.
const (
	signNone    = iota
	signWaits   // Microsoft has been asked
	signDone    // the player is signed in
	signOffline // nobody answered, or the servers have trouble: nothing the player can do
	signRefused // Microsoft answered no, and Prism asks the player to sign in again
)

var (
	signReply = regexp.MustCompile(`OAuth2 request failed: "(.*)"`)
	signError = regexp.MustCompile(`(?:Reply error:|Internal error no\.:) QNetworkReply::(\w+)`)
	signNo    = regexp.MustCompile(`^(ProtocolInvalidOperationError|AuthenticationRequiredError|ContentNotFoundError|ContentOperationNotPermittedError|ContentConflictError|ContentGoneError|UnknownContentError)$`)
)

// signState reads the last sign-in in Prism's log. A player who has to answer Prism may sign in there again, so a later
// success counts more than an earlier refusal.
func signState(log string) int {
	at := strings.LastIndex(log, `AuthFlow: "Logging in with Microsoft account."`)
	if at < 0 {
		return signNone
	}
	log = log[at:]
	if strings.Contains(log, signedIn) || strings.Contains(log, "Java checker succeeded") {
		return signDone
	}
	if m := signReply.FindStringSubmatch(log); m != nil { // Microsoft says no in JSON. Anything else comes from something in between
		if strings.HasPrefix(m[1], "{") && strings.Contains(m[1], "error") {
			return signRefused
		}
		return signOffline
	}
	if m := signError.FindStringSubmatch(log); m != nil && !signNo.MatchString(m[1]) {
		return signOffline
	}
	if strings.Contains(log, "account refresh failed") {
		return signRefused
	}
	return signWaits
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

// prepareInstance brings the settings of FleshCraft in the player's Prism up to date. The update command and the server
// join of older launchers are taken out, so Prism only starts the game.
func prepareInstance(lay layout, memMB int) error {
	p := filepath.Join(lay.Inst, "instance.cfg")
	return os.WriteFile(p, []byte(instanceCfg(readText(p), memMB, findJava(lay))), 0o644)
}

// prismArgs is what Prism needs to find the player's own data. On Windows and Linux it is in Prism's folder.
func prismArgs(lay layout) []string {
	if runtime.GOOS == "darwin" {
		return []string{"-d", lay.Data}
	}
	return nil
}

// openPrism opens Prism for signing in. It only happens when the player asks for it. A Prism without an account greets
// the player with one button, for adding it.
func (l *launcher) openPrism() error {
	if err := prepareInstance(l.lay, l.memory()); err != nil {
		return err
	}
	l.say("Opening Prism Launcher for the player's account")
	l.mu.Lock()
	first := l.phase == "signin"
	l.mu.Unlock()
	if first { // a Prism that is still open, after Cancel for example, no longer shows that one button
		fresh := !closePrism(l.lay)
		l.mu.Lock()
		l.signing = fresh
		l.mu.Unlock()
	}
	return startPrism(l.lay, prismArgs(l.lay)...)
}
