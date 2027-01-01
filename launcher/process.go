package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// process is a program that runs from FleshCraft's own Prism folder, or the game. A Prism or a Minecraft that the player
// has elsewhere never counts.
type process struct {
	pid   int
	game  bool // the game itself, not Prism
	ours  bool // this launcher started it. The rest is the player's: a Prism open for the account, another Minecraft in it
	guest bool // another Minecraft that the player runs in the same Prism
}

// fromLine tells by its command line what a process is. ok is false when it has nothing to do with FleshCraft.
func fromLine(lay layout, pid int, line string) (p process, ok bool) {
	in := func(dir string) bool { return strings.Contains(line, dir+string(filepath.Separator)) }
	engine := lay.PrismDir
	if lay.PrismApp != "" {
		engine = lay.PrismApp
	}
	p = process{pid: pid, ours: isOurs(lay, line)}
	java := strings.Contains(line, "-Djava.library.path=")
	p.game = java && (in(offlineInst(lay)) || in(lay.Inst))
	p.guest = java && !p.game
	return p, p.game || in(engine)
}

// isOurs: only this launcher starts anything with the offline profile, and only it asks Prism for FleshCraft and a player.
func isOurs(lay layout, line string) bool {
	return strings.Contains(filepath.FromSlash(line), offlineDir(lay)) || strings.Contains(line, " --launch "+filepath.Base(lay.Inst)+" --profile ")
}

// running says whether the Prism this launcher started is there, and whether the game is, no matter who started it.
func running(lay layout) (prism, game bool) {
	for _, p := range processes(lay) {
		prism, game = prism || p.ours && !p.game, game || p.game
	}
	return prism, game
}

// stopAll closes the game and the Prism that was starting it. What the player opened himself stays open.
func stopAll(lay layout) { stop(lay, func(p process) bool { return p.ours || p.game }) }

// closePrism closes FleshCraft's Prism before a start, or it would take the start over and nobody could follow it: one that
// a crash left open to show its log, or one the player opened for the account. It says true when it has to stay, because
// the player runs another Minecraft in it.
func closePrism(lay layout) (stays bool) {
	for _, p := range processes(lay) {
		stays = stays || p.guest
	}
	stop(lay, func(p process) bool { return p.ours || !stays })
	return stays
}

func stop(lay layout, which func(process) bool) {
	for i := 0; i < 20; i++ {
		left := false
		for _, p := range processes(lay) {
			if h, err := os.FindProcess(p.pid); err == nil && which(p) {
				h.Kill()
				left = true
			}
		}
		if !left {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
}
