package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// zipKit packs a kit folder the way tools/make-downloads.py does. prefix goes in front of every name.
func zipKit(t *testing.T, dir, prefix, comment string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			f, _ := w.CreateHeader(&zip.FileHeader{Name: prefix + filepath.ToSlash(rel), Method: zip.Store})
			body, _ := os.ReadFile(p)
			f.Write(body)
		}
		return nil
	})
	w.SetComment(comment)
	w.Close()
	return b.Bytes()
}

func brought(t *testing.T, k *kit) {
	before := ownKit
	ownKit = func() *kit { return k }
	t.Cleanup(func() { ownKit = before })
}

// TestOwnKit: a download is the program with its kit behind it. The kit is read from there, and the copy that the Desktop
// icon opens is the program alone.
func TestOwnKit(t *testing.T) {
	l := home(t)
	dir := filepath.Join(t.TempDir(), kitFolder)
	makeTestKit(t, dir, "12.0.0", map[string]string{"pack/mods/a.jar": "a", "licenses/READ-ME.txt": "thanks"})
	program := strings.Repeat("the program ", 1000)
	one := filepath.Join(t.TempDir(), "FleshCraft-Windows.exe")
	put(t, program+string(zipKit(t, dir, "", ownMark+fmt.Sprint(len(program)))), one)
	if b, err := readProgram(one); err != nil || string(b) != program {
		t.Errorf("the program alone: %d bytes, %v", len(b), err)
	}
	alone := filepath.Join(t.TempDir(), "FleshCraft.exe")
	put(t, program, alone)
	if programSum(one) != programSum(alone) {
		t.Error("the copy for the Desktop icon does not count as the same program")
	}
	for name, comment := range map[string]string{"no comment": "", "another comment": "12", "too long": ownMark + "99999999", "negative": ownMark + "-5"} {
		p := filepath.Join(t.TempDir(), "x.exe")
		put(t, program+string(zipKit(t, dir, "", comment)), p)
		if n, err := programSize(p); err != nil || n != fileSize(p) {
			t.Errorf("%s: cut at %d", name, n)
		}
	}

	k, err := readKit(one)
	if err != nil {
		t.Fatal(err)
	}
	l.kit = k
	if err := l.install(); err != nil {
		t.Fatal(err)
	}
	if readText(filepath.Join(l.lay.MC, "mods", "a.jar")) != "a" || readText(filepath.Join(l.lay.Root, "licenses", "READ-ME.txt")) != "thanks" {
		t.Error("not everything was installed")
	}
}

// TestMacKit: the kit sits inside the app, and the player may choose the app or the zip it came in.
func TestMacKit(t *testing.T) {
	app := filepath.Join(t.TempDir(), "FleshCraft Launcher.app")
	inside := filepath.Join(app, "Contents", "Resources", kitFolder)
	makeTestKit(t, inside, "12.0.0", nil)
	zipped := filepath.Join(t.TempDir(), "FleshCraft-Mac.zip")
	put(t, string(zipKit(t, app, "FleshCraft Launcher.app/", "")), zipped)
	for _, p := range []string{app, app + "/", inside, zipped} {
		if k, err := readKit(p); err != nil || k.Version != "12.0.0" {
			t.Errorf("%s: %v", p, err)
		}
	}
}

// TestUpdate: a newer download that is opened over an existing FleshCraft offers itself once, an older one never does.
func TestUpdate(t *testing.T) {
	l := home(t)
	kitOf := func(version, mod string) *kit {
		dir := filepath.Join(t.TempDir(), kitFolder)
		makeTestKit(t, dir, version, map[string]string{"pack/mods/a.jar": mod})
		k, err := readKit(dir)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	first := kitOf("1.0.0", "a")
	brought(t, first)
	l.look()
	if l.update || l.kit != first {
		t.Fatal("a first install is not an update, and it knows its kit")
	}
	if err := l.install(); err != nil {
		t.Fatal(err)
	}
	put(t, "x", l.lay.MC, "saves", "World", "level.dat")
	for _, c := range []struct {
		name string
		k    *kit
		want bool
	}{{"the same", first, false}, {"older", kitOf("0.9.1.2", "a"), false}, {"newer", kitOf("1.0.1", "a"), true}, {"same number, other files", kitOf("1.0.0", "b"), true}, {"none", nil, false}} {
		brought(t, c.k)
		l.kit = nil
		if l.look(); l.update != c.want {
			t.Errorf("%s: update = %v", c.name, l.update)
		}
	}
	brought(t, kitOf("1.0.1", "b"))
	l.kit = nil
	l.look()
	var s struct{ Update bool }
	if json.Unmarshal(l.json(), &s); !s.Update {
		t.Error("the page does not hear of the update")
	}
	l.later = true
	if l.look(); l.update {
		t.Error("asks again after Later")
	}
	l.later = false
	if err := l.install(); err != nil {
		t.Fatal(err)
	}
	if l.look(); l.update || readText(filepath.Join(l.lay.MC, "mods", "a.jar")) != "b" || !fileExists(filepath.Join(l.lay.MC, "saves", "World", "level.dat")) {
		t.Error("the update did not go in, or took the world with it")
	}
	if runtime.GOOS == "linux" && !l.icon {
		t.Error("no Desktop icon")
	}
}
