package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// launcher.json, the file every installed launcher checks:
// {"version":"1.1.2","windows":{"url":...,"sha256":...,"size":...},"mac":{...},"linux":{...}}
type updAsset struct {
	URL    string
	SHA256 string
	Size   int64
}

type launcherManifest struct {
	Version             string
	Windows, Mac, Linux updAsset
}

func parseManifest(b []byte) (launcherManifest, error) {
	var raw map[string]json.RawMessage
	var m launcherManifest
	if err := json.Unmarshal(b, &raw); err != nil {
		return m, err
	}
	if v, ok := raw["version"]; ok {
		json.Unmarshal(v, &m.Version)
	}
	asset := func(k string) updAsset {
		var a struct {
			URL    string `json:"url"`
			SHA256 string `json:"sha256"`
			Size   int64  `json:"size"`
		}
		if v, ok := raw[k]; ok {
			json.Unmarshal(v, &a)
		}
		return updAsset{a.URL, a.SHA256, a.Size}
	}
	m.Windows, m.Mac, m.Linux = asset("windows"), asset("mac"), asset("linux")
	if m.Version == "" {
		return m, fmt.Errorf("no version")
	}
	return m, nil
}

func (m launcherManifest) forThisOS() updAsset {
	switch runtime.GOOS {
	case "windows":
		return m.Windows
	case "darwin":
		return m.Mac
	}
	return m.Linux
}

// newerVersion says whether a is newer than b ("1.1.10" > "1.1.9").
func newerVersion(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func checkLauncherUpdate(st *state) (launcherManifest, bool) {
	if os.Getenv("ML_NO_SELFUPDATE") != "" || os.Getenv("ML_SELFUPDATED") != "" {
		return launcherManifest{}, false
	}
	b, err := get(env("ML_UPDATE_URL", updateURLDefault))
	if err != nil {
		st.say(fmt.Sprintf("   (launcher update check skipped: %v)", err))
		return launcherManifest{}, false
	}
	m, err := parseManifest(b)
	if err != nil {
		st.say("   (launcher update check: unreadable launcher.json)")
		return launcherManifest{}, false
	}
	if !newerVersion(m.Version, launcherVersion) || m.forThisOS().URL == "" {
		st.say(fmt.Sprintf("   Launcher %s is up to date (newest %s).", launcherVersion, m.Version))
		return m, false
	}
	return m, true
}

// selfUpdate downloads a newer launcher, checks it, swaps it in and restarts. It returns only when nothing changed.
func selfUpdate(st *state) {
	m, ok := checkLauncherUpdate(st)
	if !ok {
		return
	}
	a := m.forThisOS()
	st.say(fmt.Sprintf("Updating FleshCraft launcher %s -> %s ...", launcherVersion, m.Version))
	st.set(func(s *state) { s.Phase, s.Status = "updating", "Updating FleshCraft..." })
	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("fleshcraft-update-%s-%d", m.Version, os.Getpid()))
	dl := tmp + ".download"
	err := download(st, a.URL, dl, a.SHA256, func(done, total int64) {
		if total > 0 {
			st.setPercent(float64(done) * 100 / float64(total))
		}
	})
	if err == nil && a.Size > 0 {
		if fi, e := os.Stat(dl); e != nil || fi.Size() != a.Size {
			err = fmt.Errorf("size mismatch")
		}
	}
	if err != nil {
		os.Remove(dl)
		st.say(fmt.Sprintf("   (launcher update skipped: %v)", err))
		st.setPhase("working")
		return
	}
	st.setStatus("Restarting FleshCraft...")
	if err := swapAndRelaunch(dl); err != nil {
		os.Remove(dl)
		st.say(fmt.Sprintf("   (launcher update not applied: %v; carrying on with %s)", err, launcherVersion))
		st.setPhase("working")
		return
	}
	st.say(fmt.Sprintf("   Launcher updated to %s, restarted.", m.Version))
	os.Exit(0)
}

func relaunchEnv() []string {
	return append(os.Environ(), "ML_SELFUPDATED=1")
}
