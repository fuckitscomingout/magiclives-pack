package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// No test may ask the real channel: what is published there would decide whether it passes.
func init() { updateURL = "https://127.0.0.1:1/channel.json" }

// standIn is a stand-in for GitHub's releases: channel.json and the files it names.
type standIn struct {
	srv   *httptest.Server
	mu    sync.Mutex
	files map[string]string // address path -> content
	asked []string
	bad   map[string]bool // these answer with something else
}

func newStandIn(t *testing.T) *standIn {
	s := &standIn{files: map[string]string{}, bad: map[string]bool{}}
	s.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.asked = append(s.asked, r.URL.Path)
		body, ok := s.files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if s.bad[r.URL.Path] {
			body = strings.ToUpper(body)
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(s.srv.Close)
	was, net, ask := updateURL, updateNet, updateAsk
	updateURL, updateNet, updateAsk = s.srv.URL+"/channel.json", s.srv.Client().Transport, 2*time.Second
	t.Cleanup(func() { updateURL, updateNet, updateAsk = was, net, ask })
	return s
}

// publish puts a version on the stand-in, as tools/make-downloads.py would.
func (s *standIn) publish(t *testing.T, version string, files map[string]string, launcher string) {
	ch := channel{kitList: kitList{Format: 1, Version: version, Minecraft: "1.20.1", Forge: "47.4.26", Keep: []string{"config/mine.toml"}}, URLs: map[string]string{}}
	s.mu.Lock()
	defer s.mu.Unlock()
	for p, b := range files {
		sum := newSHA()
		sum.Write([]byte(b))
		at := "/" + version + "/" + strings.ReplaceAll(p, "/", ".")
		s.files[at] = b
		ch.Files = append(ch.Files, kitFile{p, int64(len(b)), sum.hex()})
		ch.URLs[p] = s.srv.URL + at
	}
	if launcher != "" {
		sum := newSHA()
		sum.Write([]byte(launcher))
		s.files["/launcher"] = launcher
		ch.Launcher.Version = "99.0.0"
		ch.Launcher.Programs = map[string]remoteFile{platformKey(): {s.srv.URL + "/launcher", int64(len(launcher)), sum.hex()}}
	}
	b, _ := json.Marshal(ch)
	s.files["/channel.json"] = string(b)
	s.asked = nil
}

func mods(t *testing.T, l *launcher) []string {
	found, _ := filepath.Glob(filepath.Join(l.lay.MC, "mods", "*"))
	var out []string
	for _, f := range found {
		out = append(out, filepath.Base(f)+"="+readText(f))
	}
	return out
}

func TestUpdates(t *testing.T) {
	l := home(t)
	makeTestKit(t, filepath.Join(l.lay.Root, "one"), "1.0.0", map[string]string{"pack/mods/magiclives-1.0.0.jar": "flesh 1.0.0", "pack/mods/gone.jar": "gone", "pack/mods/geckolib.jar": "gecko", "pack/config/mine.toml": "kit", "licenses/READ-ME.txt": "thanks"})
	l.kit, _ = readKit(filepath.Join(l.lay.Root, "one"))
	if err := l.install(); err != nil {
		t.Fatal(err)
	}
	l.kit = nil
	put(t, "my world", l.lay.MC, "saves", "W", "level.dat")
	put(t, "mine", l.lay.MC, "mods", "my-own.jar")
	put(t, "my settings", l.lay.MC, "config", "mine.toml")
	put(t, "shaderPack=Mine.zip\n", l.lay.MC, "config", "oculus.properties")
	installedVersion := func() string {
		var in installed
		json.Unmarshal([]byte(readText(l.installedFile())), &in)
		return in.Version
	}

	// no channel yet, and no internet: the game starts as it is, at once
	s := newStandIn(t)
	began := time.Now()
	if err := l.bringUpToDate(true); err != nil || time.Since(began) > time.Second {
		t.Errorf("without a channel: %v after %v", err, time.Since(began))
	}
	s.srv.Close()
	if err := l.bringUpToDate(true); err != nil {
		t.Errorf("without the internet: %v", err)
	}

	// a patch: only the changed jar is downloaded, there is one FleshCraft jar, the rest stays
	s = newStandIn(t)
	v101 := map[string]string{"pack/mods/magiclives-1.0.1.jar": "flesh 1.0.1", "pack/mods/geckolib.jar": "gecko", "pack/config/mine.toml": "kit 2", "licenses/READ-ME.txt": "thanks"}
	s.publish(t, "1.0.1", v101, "")
	if err := l.bringUpToDate(true); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(s.asked); got != "[/channel.json /1.0.1/pack.mods.magiclives-1.0.1.jar]" {
		t.Errorf("downloaded %s", got)
	}
	if got := fmt.Sprint(mods(t, l)); got != "[geckolib.jar=gecko magiclives-1.0.1.jar=flesh 1.0.1 my-own.jar=mine]" || installedVersion() != "1.0.1" {
		t.Errorf("after the patch: %s, version %s", got, installedVersion())
	}
	for p, want := range map[string]string{"saves/W/level.dat": "my world", "config/mine.toml": "my settings", "config/oculus.properties": "shaderPack=Mine.zip\n"} {
		if got := readText(filepath.Join(l.lay.MC, filepath.FromSlash(p))); got != want {
			t.Errorf("%s: %q", p, got)
		}
	}
	if old, _ := filepath.Glob(filepath.Join(l.lay.Root, "replaced", "mods", "magiclives-*")); len(old) != 1 {
		t.Errorf("kept aside: %v", old)
	}
	if fileExists(filepath.Join(l.lay.Root, "update")) {
		t.Error("the downloaded files were not cleared away")
	}
	if s.asked = nil; l.bringUpToDate(true) != nil || len(s.asked) != 1 {
		t.Errorf("up to date, and still downloaded %v", s.asked)
	}

	// a damaged download: the player is told, and nothing changes
	s.publish(t, "1.0.2", map[string]string{"pack/mods/magiclives-1.0.2.jar": "flesh 1.0.2", "pack/mods/geckolib.jar": "gecko"}, "")
	s.bad["/1.0.2/pack.mods.magiclives-1.0.2.jar"] = true
	err := l.bringUpToDate(true)
	if err == nil || !strings.Contains(err.Error(), "1.0.2 is out, but it did not download") {
		t.Errorf("a damaged download: %v", err)
	}
	if got := fmt.Sprint(mods(t, l)); !strings.Contains(got, "magiclives-1.0.1.jar") || strings.Contains(got, "1.0.2") {
		t.Errorf("a failed update changed the game: %s", got)
	}
	s.bad = map[string]bool{}
	if err := l.bringUpToDate(true); err != nil || installedVersion() != "1.0.2" {
		t.Errorf("try again: %v, %s", err, installedVersion())
	}

	// rolled back on purpose: the channel names the earlier version again
	s.publish(t, "1.0.1", v101, "")
	if err := l.bringUpToDate(true); err != nil || installedVersion() != "1.0.1" || !strings.Contains(fmt.Sprint(mods(t, l)), "magiclives-1.0.1.jar=flesh 1.0.1") || strings.Contains(fmt.Sprint(mods(t, l)), "1.0.2") {
		t.Errorf("rollback: %v, %s, %v", err, installedVersion(), mods(t, l))
	}

	// interrupted after the download: the next PLAY finishes it without the internet
	s.publish(t, "1.0.3", map[string]string{"pack/mods/magiclives-1.0.3.jar": "flesh 1.0.3", "pack/mods/geckolib.jar": "gecko"}, "")
	ch, _ := readChannel()
	stage := filepath.Join(l.lay.Root, "update", "1.0.3")
	f := ch.Files[0]
	if !strings.Contains(f.Path, "magiclives") {
		f = ch.Files[1]
	}
	if err := fetchFile(ch.URLs[f.Path], f, filepath.Join(stage, filepath.FromSlash(f.Path)), func(int64) {}); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ch.kitList)
	os.WriteFile(filepath.Join(stage, kitListFile), b, 0o644)
	s.srv.Close()
	if err := l.bringUpToDate(true); err != nil || installedVersion() != "1.0.3" {
		t.Errorf("an interrupted update: %v, %s", err, installedVersion())
	}

	// a newer launcher replaces the copy that the Desktop icon opens, and goes on with PLAY
	s = newStandIn(t)
	s.publish(t, "1.0.3", map[string]string{"pack/mods/magiclives-1.0.3.jar": "flesh 1.0.3", "pack/mods/geckolib.jar": "gecko"}, "the new launcher")
	started := ""
	restartInto = func(p string, _ bool) error { started = p; return nil }
	t.Cleanup(func() { restartInto = startLauncher })
	if err := l.bringUpToDate(true); err != errRestarted || started != l.lay.Starter || readText(l.lay.Starter) != "the new launcher" {
		t.Errorf("self-update: %v, started %q, %q", err, started, readText(l.lay.Starter))
	}
	if err := copySelf(l.lay); err != nil || readText(l.lay.Starter) != "the new launcher" {
		t.Error("an older launcher put itself back")
	}
	if err := l.bringUpToDate(false); err != nil {
		t.Errorf("the new launcher must not update itself again: %v", err)
	}

	// only HTTPS on the expected hosts
	for _, bad := range []string{"http://github.com/x", "https://example.com/x", "file:///etc/passwd"} {
		if _, err := get(bad, time.Second); err == nil {
			t.Errorf("followed %s", bad)
		}
	}
}
