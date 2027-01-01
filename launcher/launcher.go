package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// settings is <Root>/launcher.json: what the player chose in this launcher.
type settings struct {
	MemoryMB  int    `json:"memoryMB"`  // 0 means automatic
	RightAway bool   `json:"rightAway"` // start the game as soon as the launcher opens
	Motion    string `json:"motion"`    // "full" or "calm"; empty follows the computer's own setting
	SoundOff  bool   `json:"soundOff"`  // the wrong way round, so that a file from before there was sound means on
	KitPath   string `json:"kitPath"`   // where the FleshCraft files were last found
	WigoClear bool   `json:"wigoClear"` // clearPanels has been here
	Icon      string `json:"icon"`      // the Desktop icon that was made last, on a Mac
}

// job is what the launcher is doing at the moment, for the page to show.
type job struct {
	Percent float64 `json:"percent"`
	Status  string  `json:"status"`
	Detail  string  `json:"detail"`
	Ask     string  `json:"ask"` // what the player should do now
}

// problem is an error with a short heading, both written for the player.
type problem struct{ title, text string }

func (p *problem) Error() string { return p.text }

// skippable is a problem with something that did not arrive: after Back, PLAY goes on without it.
type skippable struct{ p *problem }

func (s skippable) Error() string { return s.p.text }
func (s skippable) Unwrap() error { return s.p }

var errStopped = errors.New("stopped")

type launcher struct {
	lay layout

	mu       sync.Mutex
	set      settings
	phase    string // idle, working, launching, playing, signin, error
	job      job
	trouble  problem
	lastJob  string // what "Try again" repeats
	kit      *kit
	locked   bool   // the kit is there, but the system does not let us read it
	asked    bool   // our window is open and has asked how things are
	needs    string // "" ready, "account" nobody has signed in yet
	first    bool   // the next start fetches Minecraft's own files
	signing  bool   // this launcher opened Prism for the sign-in, and closes it when that is done
	account  string
	ready    bool     // FleshCraft is installed
	update   bool     // and this download has a newer one
	have     string   // the FleshCraft version that is installed
	live     *channel // what the channel said last, in this run
	checking bool     // the channel is being asked since the window opened
	told     bool     // the player has heard that an update did not arrive, and went back
	canSkip  bool     // the problem on the screen is one the player may go past
	later    bool     // which the player does not want now
	icon     bool     // the Desktop icon exists and opens this version
	note     string
	looked   time.Time
	stop     chan struct{}
	goesOn   bool    // the game's own first window goes on with our picture (see handoff.go)
	alone    bool    // the game itself is running: the page shows nothing any more that this window won't have
	share    float64 // how much of the way ours is, 1 without such a window
	lines    []string
	logFile  *os.File
	echo     bool
	totalRAM int

	onPlaying func() // called when the game's window is up
	onRestart func() // called when a newer launcher has taken over
	updated   bool   // this launcher was started by an older one that updated it
	goOn      bool   // and that one was asked to play
}

func newLauncher() *launcher {
	l := &launcher{lay: getLayout(), phase: "idle", share: 1, totalRAM: totalRAMMB()}
	if b, err := os.ReadFile(l.settingsFile()); err != nil || json.Unmarshal(b, &l.set) != nil {
		l.set = settings{MemoryMB: memoryOf(readText(filepath.Join(l.lay.Inst, "instance.cfg")), l.totalRAM)}
	}
	l.look()
	return l
}

// memoryOf reads the memory an earlier launcher had set. The automatic amount counts as "automatic".
func memoryOf(instanceCfg string, totalMB int) int {
	mb := 0
	fmt.Sscan(getCfg(instanceCfg, "MaxMemAlloc"), &mb)
	if mb == autoRAM(totalMB) {
		return 0
	}
	return mb
}

func (l *launcher) settingsFile() string { return filepath.Join(l.lay.Root, "launcher.json") }

func (l *launcher) change(f func(*settings)) {
	l.mu.Lock()
	f(&l.set)
	b, _ := json.MarshalIndent(l.set, "", "  ")
	l.mu.Unlock()
	os.MkdirAll(l.lay.Root, 0o755)
	os.WriteFile(l.settingsFile(), append(b, '\n'), 0o644)
}

func (l *launcher) memory() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.set.MemoryMB > 0 {
		return l.set.MemoryMB
	}
	return autoRAM(l.totalRAM)
}

// look checks what is on this computer: is FleshCraft installed, is Minecraft complete, are the install files near.
func (l *launcher) look() {
	l.lay = getLayout()
	ready := fileExists(l.lay.PrismExe) && fileExists(filepath.Join(l.lay.Inst, "instance.cfg"))
	needs, account, first := "", accountName(l.lay), len(missingGameFiles(l.lay)) > 0
	if account == "" {
		needs = "account"
	}
	icon := fileExists(filepath.Join(desktopDir(), desktopIconName)) && isThisProgram(l.lay.Starter)
	l.mu.Lock()
	chosen, have, locked, asked := l.set.KitPath, l.kit, l.locked, l.asked
	l.mu.Unlock()
	var in installed
	if json.Unmarshal([]byte(readText(l.installedFile())), &in); have == nil && ownKit() != nil {
		have, locked = ownKit(), false
	} else if asked && !ready && (have == nil || !fileExists(have.Path)) { // not without need: macOS may ask the player about the folder, in front of our window
		have, locked = findKit(chosen, l.lay)
	}
	l.mu.Lock()
	l.ready, l.needs, l.first, l.account, l.icon, l.kit, l.locked, l.looked = ready, needs, first, account, icon, have, locked, time.Now()
	// an older download offers nothing while the channel has newer files, and a repeat of what is installed is no news
	own := ownKit()
	l.have = in.Version
	l.update = ready && !l.later && !l.checking && own.brings(in) && (l.live == nil || newer(own.Version, l.live.Version)) &&
		(newer(own.Version, in.Version) || l.lacksMods(own))
	done := l.signing && needs == ""
	if l.phase == "signin" && needs == "" {
		l.phase = "idle" // the sign-in is done
	}
	if done {
		l.signing = false
	}
	l.mu.Unlock()
	if done {
		l.say("Signed in as " + account)
		closePrism(l.lay)
	}
}

func (l *launcher) json() []byte {
	l.mu.Lock()
	idle, old := l.phase == "idle" || l.phase == "signin", !l.asked || time.Since(l.looked) > 2*time.Second
	l.asked = true
	l.mu.Unlock()
	if idle && old {
		l.look() // so a kit folder dropped next to the launcher, or a finished sign-in, is noticed by itself
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var k any
	game := "" // the FleshCraft version that is here, or else the one INSTALL brings
	if l.kit != nil {
		version, minecraft := l.kit.Version, l.kit.Minecraft
		if l.live != nil && newer(l.live.Version, version) {
			version, minecraft = l.live.Version, l.live.Minecraft
		}
		k = map[string]any{"name": l.kit.Name, "version": version, "minecraft": minecraft, "own": l.kit == ownKit()}
		if !l.checking {
			game = version
		}
	}
	if l.ready {
		game = l.have
	}
	b, _ := json.Marshal(map[string]any{
		"game": game, "checking": l.checking, "phase": l.phase, "job": l.job, "errorTitle": l.trouble.title, "error": l.trouble.text,
		"installed": l.ready, "update": l.update, "needs": l.needs, "first": l.first, "account": l.account, "icon": l.icon, "kit": k, "locked": l.locked, "auto": l.set.RightAway, "motion": l.set.Motion, "sound": !l.set.SoundOff,
		"canStop": l.stop != nil, "note": l.note, "goesOn": l.goesOn, "alone": l.goesOn && l.alone, "share": l.share,
		"ram": map[string]int{"total": l.totalRAM, "auto": autoRAM(l.totalRAM), "chosen": l.set.MemoryMB},
	})
	return b
}

func (l *launcher) setPhase(p string) { l.mu.Lock(); l.phase = p; l.mu.Unlock() }
func (l *launcher) progress(percent float64, status, detail string) {
	l.mu.Lock()
	l.job = job{Percent: percent, Status: status, Detail: detail}
	l.mu.Unlock()
}

// start runs one job in the background and sorts out how it ended. A second press while one runs does nothing.
func (l *launcher) start(name, phase string, run func() error) {
	l.mu.Lock()
	if l.phase == "working" || l.phase == "launching" {
		l.mu.Unlock()
		return
	}
	l.phase, l.job, l.trouble, l.lastJob = phase, job{}, problem{}, name
	if name == "play" {
		l.stop = make(chan struct{}) // the Stop button works from the first moment
	}
	l.mu.Unlock()
	go func() {
		err := run()
		if err != nil {
			l.mu.Lock()
			l.alone = false // the game's window didn't come: this one is itself again, with its Stop button and its hum
			l.mu.Unlock()
		}
		l.look()
		switch {
		case err == nil && name == "play":
			l.setPhase("playing")
			if l.onPlaying != nil {
				l.onPlaying()
			}
		case errors.Is(err, errRestarted):
			l.setPhase("idle")
			if l.onRestart != nil {
				l.onRestart()
			}
		case err == nil, errors.Is(err, errStopped):
			l.setPhase("idle")
		default:
			l.fail(name, err)
		}
	}()
}

// fail shows the error screen for a job.
func (l *launcher) fail(name string, err error) {
	var p *problem
	if !errors.As(err, &p) {
		f := friendly(name, err)
		p = &f
	}
	l.say("Stopped: " + err.Error())
	l.mu.Lock()
	l.phase, l.trouble, l.lastJob, l.canSkip = "error", *p, name, errors.As(err, new(skippable))
	l.mu.Unlock()
}

func (l *launcher) busy() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.phase == "working" || l.phase == "launching"
}

func (l *launcher) lastJobWas(name string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lastJob == name
}

func (l *launcher) startPlay() {
	l.mu.Lock()
	needs, ready := l.needs, l.ready
	l.mu.Unlock()
	if !ready {
		l.setPhase("idle")
		return
	}
	if needs != "" {
		l.mu.Lock()
		l.phase, l.note = "signin", ""
		l.mu.Unlock()
		return
	}
	l.start("play", "launching", l.updateThenPlay)
}

// updateThenPlay is PLAY: first the updates, then the game.
func (l *launcher) updateThenPlay() error {
	if err := l.bringUpToDate(!l.updated); err != nil {
		return err
	}
	return l.play()
}
func (l *launcher) startInstall() { l.start("install", "working", l.installCurrent) }
func (l *launcher) startUpdate() {
	l.start("update", "working", func() error { return l.bringUpToDate(!l.updated) })
}

// installCurrent installs the files at hand, and goes straight on to the current FleshCraft when the channel has another.
func (l *launcher) installCurrent() error {
	if err := l.install(); err != nil {
		return err
	}
	return l.bringUpToDate(false)
}

// retry repeats the job that failed.
func (l *launcher) retry() {
	l.mu.Lock()
	last := l.lastJob
	l.mu.Unlock()
	switch last {
	case "install":
		l.startInstall()
	case "update":
		l.startUpdate()
	default:
		l.startPlay()
	}
}

// useKit takes the folder or zip the player chose. With FleshCraft already installed it repairs or updates it at once.
func (l *launcher) useKit(p string) error {
	k, err := readKit(p)
	if err != nil {
		l.say("Not a kit: " + p + ": " + err.Error())
		return &problem{"Those are not the files", "Choose the FleshCraft file you downloaded. A FleshCraft-Files zip works too, or the file fleshcraft-files.json in such a folder."}
	}
	l.change(func(s *settings) { s.KitPath = k.Path })
	l.mu.Lock()
	l.kit = k
	if l.phase == "error" {
		l.phase = "idle"
	}
	ready := l.ready
	l.mu.Unlock()
	if ready {
		l.startInstall()
	}
	return nil
}

// checkSignIn is the button "Check again" on the sign-in screen. The launcher also looks by itself every two seconds.
func (l *launcher) checkSignIn() {
	l.look()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.needs == "" {
		l.phase, l.note = "idle", ""
	} else {
		l.note = "Not yet: Prism has no account that owns Minecraft. Finish signing in there first."
	}
}

func (l *launcher) back() {
	l.mu.Lock()
	if l.phase == "error" && l.canSkip {
		l.told = true
	}
	if l.phase == "error" || l.phase == "signin" {
		l.phase = "idle"
	}
	l.mu.Unlock()
}

func (l *launcher) stopPlay() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stop == nil {
		return
	}
	select {
	case <-l.stop: // pressed twice
	default:
		close(l.stop)
	}
}

// friendly turns a technical error into a sentence a player can act on.
func friendly(name string, err error) problem {
	s := strings.ToLower(err.Error())
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(s, w) {
				return true
			}
		}
		return false
	}
	p := problem{title: "It would not start"}
	if name == "install" {
		p.title = "It would not install"
	}
	switch {
	case has("no space", "not enough space", "disk full"):
		p.text = "This disk is full. FleshCraft needs about 3 GB of free space. Make some room, then try again."
	case has("used by another process", "access is denied", "in use", "text file busy"):
		p.text = "A FleshCraft file is in use. Close Minecraft and Prism Launcher, then try again."
	case has("permission denied", "read-only"):
		p.text = "This computer would not let the launcher write to its folder. Check that " + getLayout().Root + " is not read-only, then try again."
	default:
		p.text = "Something got in the way. Try again. If it keeps happening, copy the details and send them to Idir. The computer said: " + err.Error()
	}
	return p
}

// ---- the log: what the launcher did, for "Copy details" ------------------------------------------------------------

func (l *launcher) openLog(name string) {
	os.MkdirAll(l.lay.Root, 0o755)
	p := filepath.Join(l.lay.Root, name)
	if b, err := os.ReadFile(p); err == nil && len(b) > 400_000 {
		os.WriteFile(p, b[len(b)-200_000:], 0o644)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	l.mu.Lock()
	if l.logFile != nil {
		l.logFile.Close()
	}
	l.logFile = f
	l.mu.Unlock()
	l.say(fmt.Sprintf("FleshCraft launcher %s (%s/%s, %s)", launcherVersion, runtime.GOOS, runtime.GOARCH, time.Now().Format("2006-01-02")))
}

func (l *launcher) say(msg string) {
	line := time.Now().Format("15:04:05") + " " + msg
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, line)
	if len(l.lines) > 2000 {
		l.lines = l.lines[len(l.lines)-1500:]
	}
	if l.logFile != nil {
		fmt.Fprintln(l.logFile, line)
	}
	if l.echo {
		fmt.Println(line)
	}
}

func (l *launcher) details() string {
	l.mu.Lock()
	out := fmt.Sprintf("FleshCraft launcher %s (%s/%s), %d MB memory in this computer\n", launcherVersion, runtime.GOOS, runtime.GOARCH, l.totalRAM)
	if l.trouble.text != "" {
		out += l.trouble.title + ": " + l.trouble.text + "\n"
	}
	out += "\n" + strings.Join(l.lines, "\n") + "\n"
	l.mu.Unlock()
	if missing := missingGameFiles(l.lay); len(missing) > 0 {
		out += "\nMinecraft files that are missing:\n" + strings.Join(missing, "\n") + "\n"
	}
	for _, p := range []string{prismLog(l.lay.Data), prismLog(offlineDir(l.lay)), gameLog(l.lay)} {
		if t := tail(p, 60); t != "" {
			out += "\nEnd of " + p + ":\n" + t + "\n"
		}
	}
	return out
}

func tail(p string, n int) string {
	lines := strings.Split(strings.TrimRight(readText(p), "\r\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

var starterSeen struct {
	sync.Mutex
	at   time.Time
	size int64
	same bool
}

// isThisProgram says whether the file at p is a copy of the running program. It reads the file only when it changed.
func isThisProgram(p string) bool {
	fi, err := os.Stat(p)
	exe, err2 := os.Executable()
	if err != nil || err2 != nil {
		return false
	}
	s := &starterSeen
	s.Lock()
	defer s.Unlock()
	if !fi.ModTime().Equal(s.at) || fi.Size() != s.size {
		s.at, s.size, s.same = fi.ModTime(), fi.Size(), programSum(p) == programSum(exe)
	}
	return s.same
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func readText(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}
