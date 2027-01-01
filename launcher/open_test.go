package main

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

type shown struct {
	Game, Phase, Error string
	Installed, Update  bool
	Checking           bool
	Kit                *struct{ Version string }
}

func page(l *launcher) (s shown) {
	json.Unmarshal(l.json(), &s)
	return s
}

// settled waits until the check of an opened window, and what it started, is over.
func settled(t *testing.T, l *launcher) shown {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if s := page(l); !s.Checking && s.Phase != "working" {
			time.Sleep(100 * time.Millisecond) // the job that a check starts begins right after it
			if s = page(l); s.Phase != "working" {
				return s
			}
		}
	}
	t.Fatal("still busy")
	return shown{}
}

// TestOpeningBringsTheCurrentVersion: an opened window asks the channel and fetches a newer FleshCraft without a press,
// and an older download neither offers its own files nor installs them for good.
func TestOpeningBringsTheCurrentVersion(t *testing.T) {
	l := home(t)
	dir := filepath.Join(t.TempDir(), kitFolder)
	makeTestKit(t, dir, "1.0.1", map[string]string{"pack/mods/magiclives-1.0.1.jar": "flesh 1.0.1"})
	old, err := readKit(dir)
	if err != nil {
		t.Fatal(err)
	}
	brought(t, old)
	s := newStandIn(t)
	current := map[string]string{"pack/mods/magiclives-1.0.3.jar": "flesh 1.0.3"}
	s.publish(t, "1.0.3", current, "")

	// an old download on a computer without FleshCraft: it names the current version, and INSTALL brings that one
	l.look()
	l.checkOnOpen()
	if got := settled(t, l); got.Installed || got.Update || got.Kit == nil || got.Kit.Version != "1.0.3" || got.Game != "1.0.3" {
		t.Errorf("before the install: %+v %+v", got, got.Kit)
	}
	if err := l.installCurrent(); err != nil {
		t.Fatal(err)
	}
	l.look()
	if got := page(l); got.Update || got.Game != "1.0.3" {
		t.Errorf("after the install: %+v", got)
	}

	// the channel moves on: opening is enough
	s.publish(t, "1.0.4", map[string]string{"pack/mods/magiclives-1.0.4.jar": "flesh 1.0.4"}, "")
	l.checkOnOpen()
	if got := settled(t, l); got.Phase != "idle" || got.Game != "1.0.4" || got.Update {
		t.Errorf("opened with 1.0.4 out: %+v", got)
	}

	// the same download again, and one with the installed files but another record, offer nothing, also without the internet
	s.srv.Close()
	l.live = nil
	l.look()
	if got := page(l); got.Update || got.Game != "1.0.4" {
		t.Errorf("an old download without the internet: %+v", got)
	}
	same := filepath.Join(t.TempDir(), kitFolder)
	makeTestKit(t, same, "1.0.4", map[string]string{"pack/mods/magiclives-1.0.4.jar": "flesh 1.0.4"})
	k, _ := readKit(same)
	brought(t, k)
	l.kit = nil
	l.look()
	if got := page(l); got.Update {
		t.Errorf("a pointless reinstall is offered: %+v", got)
	}
}

// TestAMissedUpdateIsSaid: a newer FleshCraft that cannot be had is not passed over, and who has heard it may play.
func TestAMissedUpdateIsSaid(t *testing.T) {
	l := home(t)
	dir := filepath.Join(l.lay.Root, "one")
	makeTestKit(t, dir, "1.0.1", map[string]string{"pack/mods/magiclives-1.0.1.jar": "flesh 1.0.1"})
	l.kit, _ = readKit(dir)
	if err := l.install(); err != nil {
		t.Fatal(err)
	}
	l.kit = nil
	s := newStandIn(t)
	s.publish(t, "1.0.3", map[string]string{"pack/mods/magiclives-1.0.3.jar": "flesh 1.0.3"}, "")
	s.bad["/1.0.3/pack.mods.magiclives-1.0.3.jar"] = true

	l.checkOnOpen()
	if got := settled(t, l); got.Phase != "error" || got.Game != "1.0.1" {
		t.Errorf("a damaged download on opening: %+v", got)
	}
	l.back()

	l.told = false
	s.srv.Close()
	err := l.bringUpToDate(true)
	if !errors.As(err, new(skippable)) {
		t.Fatalf("without an answer, with 1.0.3 known to be out: %v", err)
	}
	l.fail("play", err)
	l.back()
	if err := l.bringUpToDate(true); err != nil {
		t.Errorf("having heard it, the player goes on: %v", err)
	}

	// the same when the channel answers and its files still do not arrive
	s = newStandIn(t)
	s.publish(t, "1.0.3", map[string]string{"pack/mods/magiclives-1.0.3.jar": "flesh 1.0.3"}, "")
	s.bad["/1.0.3/pack.mods.magiclives-1.0.3.jar"] = true
	if err := l.bringUpToDate(true); err != nil {
		t.Errorf("having heard it, the player goes on: %v", err)
	}
}
