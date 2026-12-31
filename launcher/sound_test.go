package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const sounds = "assets/ui/sounds"

// request asks the page's server for something, as the launcher's own window does.
func request(t *testing.T, l *launcher, method, name string) *httptest.ResponseRecorder {
	t.Helper()
	files, err := fs.Sub(uiFiles, "assets/ui")
	if err != nil {
		t.Fatal(err)
	}
	u, w := &ui{l: l, host: "127.0.0.1:1", key: "secret", files: files}, httptest.NewRecorder()
	r := httptest.NewRequest(method, "http://"+u.host+"/"+name, nil)
	r.Header.Set("X-FleshCraft", u.key)
	u.ServeHTTP(w, r)
	return w
}

// TestSoundIsOnUnlessThePlayerTurnsItOff: also for a launcher.json from before the launcher had any sound.
func TestSoundIsOnUnlessThePlayerTurnsItOff(t *testing.T) {
	l := home(t)
	on := func(l *launcher) bool {
		t.Helper()
		var page struct{ Sound *bool }
		if err := json.Unmarshal(l.json(), &page); err != nil || page.Sound == nil {
			t.Fatalf("the page is not told about the sound: %v", err)
		}
		return *page.Sound
	}
	if !on(l) {
		t.Error("the sound is off on a new computer")
	}
	put(t, `{"memoryMB":4096,"rightAway":false,"motion":"calm","kitPath":"","wigoClear":true,"icon":""}`, l.lay.Root, "launcher.json")
	l = newLauncher()
	if !on(l) || l.memory() != 4096 || l.set.Motion != "calm" {
		t.Error("an older launcher.json turns the sound off, or was not read")
	}
	for _, want := range []bool{false, true, false} {
		w := request(t, l, "POST", "do/sound")
		if again := newLauncher(); w.Code != http.StatusOK || on(l) != want || on(again) != want || again.set.Motion != "calm" {
			t.Errorf("after pressing Sound: status %d, sound %v, after a new start %v, want %v", w.Code, on(l), on(again), want)
		}
	}
}

// TestSoundFiles: every sound the page plays is there and is served as what it is, and there is none that nobody plays.
func TestSoundFiles(t *testing.T) {
	js := source(t)["assets/ui/sound.js"]
	var played, there []string
	for _, m := range regexp.MustCompile(`'(sounds/[^']+)'`).FindAllStringSubmatch(js, -1) {
		played = append(played, m[1])
	}
	fs.WalkDir(uiFiles, sounds, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if !d.IsDir() && path.Base(p) != "licenses.txt" {
			there = append(there, strings.TrimPrefix(p, "assets/ui/"))
		}
		return nil
	})
	slices.Sort(played)
	if len(played) < 17 || !slices.Equal(played, there) {
		t.Errorf("the page plays\n%v\nand there are\n%v", played, there)
	}
	l, size := home(t), 0
	for _, f := range played {
		w := request(t, l, "GET", f)
		b := w.Body.Bytes()
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "audio/flac" || !bytes.HasPrefix(b, []byte("fLaC")) {
			t.Errorf("%s: %d %q", f, w.Code, w.Header().Get("Content-Type"))
			continue
		}
		size += len(b)
		rate, channels, bits, samples := flacInfo(b)
		if rate != 48000 || channels != 1 || bits != 16 || samples < 2000 {
			t.Errorf("%s: %d Hz, %d channels, %d bits, %d samples", f, rate, channels, bits, samples)
		}
		if f == "sounds/hum.flac" { // the page goes round in it from sample to sample, so both have to mean the same round
			round, spare := number(t, js, `ROUND = ([\d.]+)`), number(t, js, `SPARE = ([\d.]+)`)
			if want := int((round + 2*spare) * float64(rate)); samples != want || number(t, js, `RATE = (\d+)`) != float64(rate) {
				t.Errorf("the hum has %d samples, the page expects %d", samples, want)
			}
			maker := readText("tools/make-sounds.py")
			has(t, maker, "ROUND, SPARE = "+strconv.FormatFloat(round, 'f', -1, 64)+", "+strconv.FormatFloat(spare, 'f', -1, 64))
		}
	}
	if size > 1500*1000 {
		t.Errorf("the sounds have %d KB", size/1000)
	}
}

// flacInfo reads what a FLAC file says about itself at its beginning.
func flacInfo(b []byte) (rate, channels, bits, samples int) {
	v := binary.BigEndian.Uint64(b[18:26])
	return int(v >> 44), int(v>>41&7) + 1, int(v>>36&31) + 1, int(v & (1<<36 - 1))
}

func number(t *testing.T, text, pattern string) float64 {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no %s", pattern)
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	return v
}

// TestSoundCredits: every recording the sounds are made from is named, with its author and address, in both lists.
func TestSoundCredits(t *testing.T) {
	maker := readText("tools/make-sounds.py")
	recordings := regexp.MustCompile(`\((\d+), \d+, "([^"]+)", "([^"]+)", "[0-9a-f]{16}"\)`).FindAllStringSubmatch(maker, -1)
	if len(recordings) < 10 {
		t.Fatalf("found only %d recordings", len(recordings))
	}
	credits := readText(filepath.FromSlash(sounds + "/licenses.txt"))
	for _, m := range recordings {
		has(t, credits, `"`+m[3]+`" by `+m[2]+":", "https://freesound.org/people/"+m[2]+"/sounds/"+m[1]+"/\n")
	}
	has(t, credits, "https://creativecommons.org/publicdomain/zero/1.0/", "crimson_hum.ogg")
	has(t, readText("licenses/Launcher.txt"), "==== Sounds ====\n\n"+credits)
}

// TestPageTellsTheSound: sound.js hears about everything through these few calls, and the systems let it begin by itself.
func TestPageTellsTheSound(t *testing.T) {
	all := source(t)
	app := all["assets/ui/app.js"]
	has(t, app, "import { hear, turn, hush } from './sound.js';")
	for _, call := range []string{`\bhear\(s, `, `\bturn\(from, name\)`, `\bhush\(`, `row\('sound', s\.sound \?`} {
		if !regexp.MustCompile(call).MatchString(app) {
			t.Errorf("app.js has no %s", call)
		}
	}
	has(t, all["assets/ui/index.html"], `data-px="row" data-do="sound"`)
	has(t, all["assets/window.js"], "cfg.mediaTypesRequiringUserActionForPlayback = 0") // for the others see nonetwork_test.go
}

// TestOptionsFit: title, rows and Back stand below each other with some air between them, in the lowest window there is
// (212 cells) and in the lowest one that has normal margins (240).
func TestOptionsFit(t *testing.T) {
	all := source(t)
	css, rows := all["assets/ui/style.css"], strings.Count(all["assets/ui/index.html"], `data-px="row"`)
	tall := regexp.MustCompile(`tall = grid\.short \? (\d+) : (\d+);`).FindStringSubmatch(all["assets/ui/app.js"])
	if rows < 8 || tall == nil {
		t.Fatalf("%d rows, their height: %v", rows, tall)
	}
	const title, back, cells = 24, 19, `calc\(var\(--c\) \* \d+\)`
	margins := func(rules ...string) (sum int) {
		for _, r := range rules {
			sum += int(number(t, css, `(?m)^`+r+strings.Replace(cells, `\d+`, `(\d+)`, 1)))
		}
		return sum
	}
	short, _ := strconv.Atoi(tall[1])
	normal, _ := strconv.Atoi(tall[2])
	for _, w := range []struct{ window, row, margins int }{
		{240, normal, margins(`\.screen \{ .*?padding: `, `\.screen \{ .*?padding: `+cells+` `+cells+` `, `\.rows \{ margin-top: `, `#options \.raised \{ margin-bottom: `)},
		{212, short, margins(`\.short \.screen \{ padding-top: `, `\.short \.screen \{ .*?padding-bottom: `, `\.short #options \.rows \{ margin-top: `, `\.short #options \.raised \{ margin-bottom: `)},
	} {
		if air := w.window - w.margins - title - rows*w.row - back; air < 4 {
			t.Errorf("%d cells between the rows and Back in a window that is %d cells high", air, w.window)
		}
	}
}
