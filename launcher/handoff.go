package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The game brings a first window of its own (fleshcraft-window in its mods folder). It goes on with the picture of the
// launcher's window: in the same place, in the same size and with the heart in the same beat, so the two look like one.
// For that the launcher leaves a note in the game folder while the game starts, a few times a second. A game without
// that window, from before FleshCraft 1.0.3, never reads the note, and the launcher then takes its leave as it used to.

const noteName = "fleshcraft-handoff.txt"

// How much of the way from PLAY to the title screen the launcher shows, when the game's own window shows the rest. The
// first start fetches Minecraft, and that is most of it.
const launchersPart, launchersFirstPart = 0.18, 0.5

// noted is what the page tells about itself: when it was, where the window is, and everything that moves in the picture.
var noted = []string{"when", "calm", "x", "y", "width", "height", "maximized", "clock", "heart", "travel", "end", "progress", "blood", "vein", "lampX", "lampY", "lamp"}

func gameGoesOn(lay layout) bool {
	jars, _ := filepath.Glob(filepath.Join(lay.MC, "mods", "fleshcraft-window*.jar"))
	return len(jars) > 0
}

// leaveNote writes down what the page shows at this moment.
func (l *launcher) leaveNote(look string) {
	l.mu.Lock()
	on, words := l.goesOn && l.phase == "launching", l.job.Status
	l.mu.Unlock()
	var is map[string]float64
	if !on || json.Unmarshal([]byte(look), &is) != nil {
		return
	}
	if at := windowPlace(); at != nil { // the program knows its window better than the page does
		is["x"], is["y"], is["width"], is["height"], is["maximized"] = at[0], at[1], at[2], at[3], at[4]
	}
	note := "text=" + words + "\n"
	for _, k := range noted {
		if v, ok := is[k]; ok {
			note += fmt.Sprintf("%s=%.4f\n", k, v)
		}
	}
	p := filepath.Join(l.lay.MC, noteName)
	if os.WriteFile(p+".new", []byte(note), 0o644) == nil && os.Rename(p+".new", p) != nil {
		os.Remove(p + ".new") // the game is reading it right now
	}
}

// goodbye is how long the launcher's window stays behind the game's: until that has certainly come up.
const goodbye = 450 * time.Millisecond
