package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Updates. When the window opens, and again before every start, the launcher asks the update channel which FleshCraft
// is current: one small file, channel.json, in the GitHub release "fleshcraft-channel" of the pack's repository. It
// lists every file of the pack with its size, SHA-256 and address, and the newest launcher for each system.
// tools/make-downloads.py writes it.
//
//   - A newer launcher replaces the installed copy that the Desktop icon opens, which then starts and goes on with PLAY.
//   - The pack follows the channel, also back to an earlier version: that is how a bad update is rolled back. Only files
//     that differ from what is on this computer are downloaded. They wait in <Root>/update until all of them have
//     arrived and match their checksums. Only then are they installed, the same way as from a download (kit.go).
//   - What the opened window finds is fetched at once, without a press on PLAY. An older download never installs or
//     offers its own files while the channel has newer ones.
//   - Without the internet, or before there is a channel, the game starts as it is. When a newer FleshCraft is known
//     and cannot be had, the player is told so, can try again, or can go back and play what is there.
//
// Besides shader.go, this is the only file of the launcher that may use the internet (TestNoNetworkCode).

var (
	updateURL     = env("ML_UPDATE_URL", "https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-channel/channel.json")
	updateHosts   = []string{"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"}
	updateAsk     = 6 * time.Second  // for channel.json: without an answer by then, the game starts as it is
	updateFile    = 30 * time.Minute // for one file
	updateNet     http.RoundTripper  // nil: the system's own
	restartInto   = startLauncher
	errRestarted  = fmt.Errorf("the new launcher goes on: %w", errStopped)
	errNoChannel  = errors.New("no update channel")
	launcherSaved = "launcher-version.txt" // in Root: the version of the copy the Desktop icon opens
	latestSaved   = "latest-version.txt"   // in Root: the FleshCraft that the channel named last
)

const updateMost = 1 << 30

// channel is channel.json.
type channel struct {
	kitList
	URLs     map[string]string `json:"urls"` // a file of the list, and where it is
	Launcher struct {
		Version  string                `json:"version"`
		Programs map[string]remoteFile `json:"programs"` // by platformKey
	} `json:"launcher"`
}

type remoteFile struct {
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func allowed(u *url.URL) bool {
	if u.Scheme != "https" {
		return false
	}
	own, _ := url.Parse(updateURL)
	return slices.Contains(updateHosts, u.Hostname()) || own != nil && u.Host == own.Host
}

// get asks for one address. Every address on the way has to be HTTPS on GitHub.
func get(address string, wait time.Duration) (*http.Response, error) {
	u, err := url.Parse(address)
	if err != nil || !allowed(u) {
		return nil, fmt.Errorf("not an address for updates: %q", address)
	}
	c := http.Client{Timeout: wait, Transport: updateNet, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if !allowed(r.URL) || len(via) > 5 {
			return errors.New("the update was sent to another address")
		}
		return nil
	}}
	req, _ := http.NewRequest("GET", address, nil)
	req.Header.Set("User-Agent", "FleshCraft-Launcher/"+launcherVersion)
	req.Header.Set("Cache-Control", "no-cache")
	r, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != http.StatusOK {
		r.Body.Close()
		if r.StatusCode == http.StatusNotFound {
			return nil, errNoChannel
		}
		return nil, fmt.Errorf("the releases answered %s", r.Status)
	}
	return r, nil
}

func readChannel() (*channel, error) {
	r, err := get(updateURL, updateAsk)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	var ch channel
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&ch); err != nil {
		return nil, fmt.Errorf("channel.json cannot be read: %w", err)
	}
	if ch.Format != 1 || ch.Version == "" || ch.Minecraft == "" || ch.Forge == "" || len(ch.Files) == 0 {
		return nil, errors.New("channel.json is not for this launcher")
	}
	for _, f := range ch.Files {
		u, err := url.Parse(ch.URLs[f.Path])
		if !safePath(f.Path) || !strings.HasPrefix(f.Path, "pack/") && !strings.HasPrefix(f.Path, "licenses/") || err != nil || !allowed(u) || len(f.SHA256) != 64 {
			return nil, fmt.Errorf("channel.json has a file it may not have: %q", f.Path)
		}
	}
	for _, d := range ch.Downloads {
		if !safePath(d.Path) {
			return nil, fmt.Errorf("channel.json has a file it may not have: %q", d.Path)
		}
	}
	ch.Engine, ch.Java = nil, nil // Prism and Java come with the downloads only
	return &ch, nil
}

// askChannel reads the channel and remembers what it said, for the page and for a later time without the internet.
func (l *launcher) askChannel() (*channel, error) {
	ch, err := readChannel()
	if err == nil {
		l.mu.Lock()
		l.live = ch
		l.mu.Unlock()
		os.MkdirAll(l.lay.Root, 0o755)
		os.WriteFile(filepath.Join(l.lay.Root, latestSaved), []byte(ch.Version), 0o644)
	}
	return ch, err
}

// checkOnOpen asks the channel while the window opens, and fetches what is newer than an installed FleshCraft.
func (l *launcher) checkOnOpen() {
	l.mu.Lock()
	l.checking = true
	l.mu.Unlock()
	go func() {
		l.mu.Lock()
		ready := l.ready
		l.mu.Unlock()
		// the Desktop icon gets this launcher, so that the one that asks on opening is what opens next time
		if ready && fileExists(l.lay.Starter) {
			if err := copySelf(l.lay); err != nil {
				l.say("The copy for the Desktop icon stays as it was: " + err.Error())
			}
		}
		ch, err := l.askChannel()
		l.mu.Lock()
		l.checking = false
		l.mu.Unlock()
		l.look()
		if err != nil {
			l.say("No update: " + err.Error())
			return
		}
		var in installed
		json.Unmarshal([]byte(readText(l.installedFile())), &in)
		l.mu.Lock()
		due := l.ready && l.phase == "idle" && (in.Version != ch.Version || l.launcherDue(ch))
		l.mu.Unlock()
		if due {
			unlock, free := lockFile(l.updateLock(), false)
			unlock()
			if free { // otherwise another launcher is at it already
				l.startUpdate()
			}
		}
	}()
}

func (l *launcher) updateLock() string {
	os.MkdirAll(l.lay.Root, 0o755)
	return filepath.Join(l.lay.Root, "update.lock")
}

// launcherDue says whether the channel has a newer launcher for the copy that the Desktop icon opens.
func (l *launcher) launcherDue(ch *channel) bool {
	_, ok := ch.Launcher.Programs[platformKey()]
	return ok && !l.updated && newer(ch.Launcher.Version, launcherVersion) && fileExists(l.lay.Starter)
}

// missed is for a time without an answer from the channel: a newer FleshCraft that it named before is not passed over
// without a word. Who has heard it may go on.
func (l *launcher) missed() error {
	l.mu.Lock()
	told := l.told
	l.mu.Unlock()
	latest := strings.TrimSpace(readText(filepath.Join(l.lay.Root, latestSaved)))
	var in installed
	json.Unmarshal([]byte(readText(l.installedFile())), &in)
	if told || !newer(latest, in.Version) {
		return nil
	}
	return notFetched(latest)
}

func notFetched(version string) error {
	return skippable{&problem{"Update failed", fmt.Sprintf("FleshCraft %s is out, but it did not download. Check your internet, then try again. To play what you have, press Back, then PLAY.", version)}}
}

// bringUpToDate brings FleshCraft and the launcher up to date before a start. nil means: start the game now.
func (l *launcher) bringUpToDate(self bool) error {
	lay := l.lay
	if _, game := running(lay); game {
		return nil // play says so
	}
	l.progress(2, "Looking for updates", "")
	unlock, _ := lockFile(l.updateLock(), true) // two launchers opened at once take turns
	defer unlock()
	ch, err := l.askChannel()
	if err != nil {
		l.say("No update: " + err.Error())
		none := errors.Is(err, errNoChannel)
		if err := l.finishStaged(); err != nil {
			return err
		}
		if none {
			return nil
		}
		return l.missed()
	}
	var in installed
	json.Unmarshal([]byte(readText(l.installedFile())), &in)
	l.mu.Lock()
	told, before := l.told, l.phase
	self = self && !told && l.launcherDue(ch)
	l.mu.Unlock()
	if self {
		l.setPhase("working")
		// without a press on PLAY, a launcher that does not arrive holds nothing up: FleshCraft is updated without it
		if err := l.updateLauncher(ch, !l.lastJobWas("update")); err == nil || errors.Is(err, errRestarted) || !l.lastJobWas("update") {
			return err
		}
	}
	stage := filepath.Join(lay.Root, "update", ch.Version)
	var need []kitFile
	var total int64
	for _, f := range ch.Files {
		if dest, keep := l.destOf(f, ch.Keep); keep && fileExists(dest) || matches(dest, f) || matches(filepath.Join(stage, filepath.FromSlash(f.Path)), f) {
			continue
		}
		need, total = append(need, f), total+f.Size
	}
	if len(need) == 0 && in.Version == ch.Version {
		return nil
	}
	l.setPhase("working")
	defer l.setPhase(before)
	l.openLog("setup-log.txt")
	l.say(fmt.Sprintf("Updating FleshCraft %s to %s: %d files, %.0f MB", in.Version, ch.Version, len(need), float64(total)/1e6))
	failed := func(err error) error {
		l.say("The update did not arrive: " + err.Error())
		if told {
			return nil
		}
		return notFetched(ch.Version)
	}
	var did int64
	for _, f := range need {
		err := fetchFile(ch.URLs[f.Path], f, filepath.Join(stage, filepath.FromSlash(f.Path)), func(n int64) {
			did += n
			l.progress(2+90*float64(did)/float64(max(total, 1)), "Updating FleshCraft", fmt.Sprintf("%s: %.0f of %.0f MB", ch.Version, float64(did)/1e6, float64(total)/1e6))
		})
		if err != nil {
			return failed(err)
		}
	}
	b, _ := json.Marshal(ch.kitList)
	os.MkdirAll(stage, 0o755)
	if err := os.WriteFile(filepath.Join(stage, kitListFile), b, 0o644); err != nil {
		return failed(err)
	}
	return l.installStaged(stage)
}

// finishStaged installs an update that arrived completely, but was not installed: the computer went off in between, for
// example. That needs no internet.
func (l *launcher) finishStaged() error {
	var in installed
	json.Unmarshal([]byte(readText(l.installedFile())), &in)
	lists, _ := filepath.Glob(filepath.Join(l.lay.Root, "update", "*", kitListFile))
	for _, list := range lists {
		if k, err := readKit(list); err == nil && k.Version != in.Version {
			l.setPhase("working")
			defer l.setPhase("launching")
			l.openLog("setup-log.txt")
			l.say("Finishing the update to " + k.Version)
			return l.installStaged(filepath.Dir(list))
		}
	}
	return nil
}

func (l *launcher) installStaged(stage string) error {
	k, err := readKit(stage)
	if err != nil {
		return err
	}
	closePrism(l.lay) // one the player left open for the account would block the install
	l.mu.Lock()
	before, chosen := l.kit, l.set.KitPath
	l.kit = k
	l.mu.Unlock()
	err = l.install()
	l.mu.Lock()
	l.kit = before
	l.mu.Unlock()
	l.change(func(s *settings) { s.KitPath = chosen })
	if err != nil {
		return err
	}
	os.RemoveAll(filepath.Join(l.lay.Root, "update")) // only after the install: until then it is what an interrupted update goes on with
	return nil
}

// destOf is where a file of the pack goes, and whether it is a settings file that stays as the player left it.
func (l *launcher) destOf(f kitFile, keep []string) (string, bool) {
	if rest, ok := strings.CutPrefix(f.Path, "pack/"); ok {
		return filepath.Join(l.lay.MC, filepath.FromSlash(rest)), slices.Contains(keep, rest)
	}
	return filepath.Join(l.lay.Root, filepath.FromSlash(f.Path)), false
}

func matches(p string, f kitFile) bool {
	if fi, err := os.Stat(p); err != nil || fi.Size() != f.Size {
		return false
	}
	sum, err := sha256Of(p)
	return err == nil && strings.EqualFold(sum, f.SHA256)
}

// fetchFile downloads one file next to its place, and puts it there only when it is complete and right.
func fetchFile(address string, f kitFile, dest string, tick func(int64)) error {
	if f.Size > updateMost {
		return fmt.Errorf("%s is too big", f.Path)
	}
	r, err := get(address, updateFile)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	part := dest + ".part"
	defer os.Remove(part)
	sum := newSHA()
	if err := writeFrom(part, io.TeeReader(&ticking{io.LimitReader(r.Body, f.Size+1), tick}, sum), 0o644); err != nil {
		return err
	}
	if fi, _ := os.Stat(part); fi == nil || fi.Size() != f.Size || !strings.EqualFold(sum.hex(), f.SHA256) {
		return fmt.Errorf("%s is not the file it should be", path.Base(f.Path))
	}
	return os.Rename(part, dest)
}

// updateLauncher puts the newer launcher where the Desktop icon finds it, and starts it. With play it goes on with PLAY.
func (l *launcher) updateLauncher(ch *channel, play bool) error {
	lay, version, prog := l.lay, ch.Launcher.Version, ch.Launcher.Programs[platformKey()]
	l.openLog("setup-log.txt")
	l.say("Updating the launcher to " + version)
	fresh := lay.Starter + ".new"
	err := fetchFile(prog.URL, kitFile{"launcher", prog.Size, prog.SHA256}, fresh, func(n int64) {
		l.progress(2+90*float64(fileSize(fresh+".part"))/float64(max(prog.Size, 1)), "New launcher", "For FleshCraft "+ch.Version)
	})
	if err == nil {
		err = os.Chmod(fresh, 0o755)
	}
	if err == nil {
		old := lay.Starter + ".old"
		os.Remove(old)
		os.Rename(lay.Starter, old) // Windows cannot replace a program that runs, but it can rename it
		if err = os.Rename(fresh, lay.Starter); err != nil {
			os.Rename(old, lay.Starter)
		}
		os.Remove(old)
	}
	os.Remove(fresh)
	if err != nil {
		l.say("The new launcher did not arrive: " + err.Error())
		return skippable{&problem{"Update failed", "The new launcher did not download. Check your internet, then try again. To go on without it, press Back, then PLAY."}}
	}
	os.WriteFile(filepath.Join(lay.Root, launcherSaved), []byte(version), 0o644)
	l.progress(100, "New launcher", "For FleshCraft "+ch.Version)
	if err := restartInto(lay.Starter, play); err != nil {
		return err
	}
	l.say("The launcher " + version + " goes on")
	return errRestarted
}

func startLauncher(p string, play bool) error {
	args := []string{"--go"}
	if play {
		args = []string{"--play", "--go"}
	}
	cmd := exec.Command(p, args...)
	cmd.Dir = filepath.Dir(p)
	return cmd.Start()
}

// savedIsNewer says whether an update put a newer launcher where the Desktop icon finds it. An older download that is
// opened later must not put itself back there.
func savedIsNewer(lay layout) bool {
	return newer(strings.TrimSpace(readText(filepath.Join(lay.Root, launcherSaved))), launcherVersion)
}
