package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

type process struct {
	pid  int
	game bool // the game itself, not Prism
}

// ofFleshCraft says whether a command line belongs to FleshCraft's own Prism or to the game it started. A Prism or a
// Minecraft that the player has elsewhere never counts.
func ofFleshCraft(lay layout, line string) (ours, game bool) {
	in := func(dir string) bool { return strings.Contains(line, dir+string(filepath.Separator)) }
	game = strings.Contains(line, "-Djava.library.path=") && (in(offlineInst(lay)) || in(lay.Inst))
	engine := lay.PrismDir
	if lay.PrismApp != "" {
		engine = lay.PrismApp
	}
	return game || in(engine), game
}

func running(lay layout) (prism, game bool) {
	for _, p := range processes(lay) {
		if p.pid == os.Getpid() {
			continue
		}
		prism, game = prism || !p.game, game || p.game
	}
	return prism, game
}

// stopAll closes the game and the Prism that was starting it.
func stopAll(lay layout) {
	for i := 0; i < 20; i++ {
		list := processes(lay)
		if len(list) == 0 {
			return
		}
		for _, p := range list {
			if h, err := os.FindProcess(p.pid); err == nil && p.pid != os.Getpid() {
				h.Kill()
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
}
