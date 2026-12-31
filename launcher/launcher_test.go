package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// instance.cfg as Prism saves it on a real 1.1.x install
const oldInstanceCfg = "[General]\nInstanceType=OneSix\nname=FleshCraft\niconKey=fleshcraft\nnotes=Updates itself every time you press Launch. Just play.\nOverrideCommands=true\nPreLaunchCommand=\\\"$INST_JAVA\\\" -jar packwiz-installer-bootstrap.jar -g https://raw.githubusercontent.com/fuckitscomingout/magiclives-pack/main/pack.toml\nOverrideMemory=true\nMinMemAlloc=2048\nMaxMemAlloc=6144\nLowMemWarning=false\nAutomaticJava=true\nOverrideConsole=true\nShowConsole=false\nShowConsoleOnError=true\nOverrideMiscellaneous=true\nJoinServerOnLaunch=true\nJoinServerOnLaunchAddress=15.235.4.37:25628\nConfigVersion=1.3\nJavaPath=C:/x/javaw.exe\ntotalTimePlayed=11810\n\n[UI]\nmods_Page\\Columns=\"AAAA\"\n"

// ---- small helpers -------------------------------------------------------------------------------------------------

func has(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("missing %q in\n%s", w, text)
		}
	}
}

func hasNot(t *testing.T, text string, bad ...string) {
	t.Helper()
	for _, w := range bad {
		if strings.Contains(text, w) {
			t.Errorf("must not contain %q:\n%s", w, text)
		}
	}
}

func put(t *testing.T, text string, path ...string) {
	t.Helper()
	p := filepath.Join(path...)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

// home gives a test its own empty FleshCraft folder and Desktop.
func home(t *testing.T) *launcher {
	root := t.TempDir()
	t.Setenv("ML_ROOT", root)
	t.Setenv("ML_DESKTOP", filepath.Join(root, "desk"))
	os.MkdirAll(filepath.Join(root, "desk"), 0o755)
	l := newLauncher()
	t.Cleanup(func() {
		if l.logFile != nil {
			l.logFile.Close() // Windows cannot delete an open file
		}
	})
	return l
}

func zipOf(t *testing.T, files map[string]string, modes map[string]os.FileMode) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		m := modes[name]
		if m == 0 {
			m = 0o644
		}
		h.SetMode(m)
		w, _ := zw.CreateHeader(h)
		io.WriteString(w, body)
	}
	zw.Close()
	return buf.Bytes()
}

type tarEntry struct {
	name, body, link string
	kind             byte
}

func tgzOf(entries ...tarEntry) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		if e.kind == 0 {
			e.kind = tar.TypeReg
		}
		tw.WriteHeader(&tar.Header{Name: e.name, Mode: 0o755, Size: int64(len(e.body)), Typeflag: e.kind, Linkname: e.link})
		io.WriteString(tw, e.body)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// makeKit writes a small but complete kit for this system into a folder.
func makeTestKit(t *testing.T, dir, version string, files map[string]string) {
	t.Helper()
	engine, java := "engine/prism.zip", "java/java.zip"
	all := map[string]string{}
	switch runtime.GOOS {
	case "windows":
		all[engine] = string(zipOf(t, map[string]string{"prismlauncher.exe": "MZ " + version, "share/a.txt": "a"}, nil))
		all[java] = string(zipOf(t, map[string]string{"jdk-17/bin/javaw.exe": "MZ", "jdk-17/release": `JAVA_VERSION="17.0.1"`}, nil))
	case "darwin":
		all[engine] = string(zipOf(t, map[string]string{"Prism Launcher.app/Contents/MacOS/prismlauncher": "x"}, map[string]os.FileMode{"Prism Launcher.app/Contents/MacOS/prismlauncher": 0o755}))
		java = "java/java.tar.gz"
		all[java] = string(tgzOf(tarEntry{name: "jdk-17/Contents/Home/bin/java", body: "x"}, tarEntry{name: "jdk-17/Contents/Home/release", body: `JAVA_VERSION="17.0.1"`}))
	default:
		engine, java = "engine/prism.tar.gz", "java/java.tar.gz"
		all[engine] = string(tgzOf(tarEntry{name: "PrismLauncher", body: "#!/bin/sh\n# " + version + "\n"}, tarEntry{name: "portable.txt"}))
		all[java] = string(tgzOf(tarEntry{name: "jdk-17/bin/java", body: "#!/bin/sh\n"}, tarEntry{name: "jdk-17/release", body: `JAVA_VERSION="17.0.1"`}))
	}
	for p, b := range files {
		all[p] = b
	}
	list := kitList{Format: 1, Version: version, Minecraft: "1.20.1", Forge: "47.4.26", Keep: []string{"config/mine.toml"},
		Engine: map[string]kitPart{platformKey(): {engine, version}}, Java: map[string]kitPart{javaKey: {java, "17.0.1"}}}
	for p, b := range all {
		s := newSHA()
		io.WriteString(s, b)
		list.Files = append(list.Files, kitFile{p, int64(len(b)), s.hex()})
		put(t, b, dir, p)
	}
	b, _ := json.Marshal(list)
	put(t, string(b), dir, kitListFile)
}

// ---- Prism's settings files ----------------------------------------------------------------------------------------

func TestRemoveAutoJoin(t *testing.T) {
	out, changed := removeAutoJoin(oldInstanceCfg)
	if !changed {
		t.Error("nothing removed")
	}
	hasNot(t, out, "JoinServerOnLaunch", "15.235.4.37")
	has(t, out, "JavaPath=C:/x/javaw.exe", "totalTimePlayed=11810", "[UI]", "mods_Page", "ConfigVersion=1.3")
	if _, again := removeAutoJoin(out); again {
		t.Error("second pass changed something")
	}
	crlf, _ := removeAutoJoin(strings.ReplaceAll(oldInstanceCfg, "\n", "\r\n"))
	hasNot(t, crlf, "JoinServer")
	has(t, crlf, "\r\n")
}

func TestInstanceCfgUsesNoNetwork(t *testing.T) {
	java := `/opt/Jörg's "Java"/bin/java`
	for name, old := range map[string]string{"old install": oldInstanceCfg, "fresh": ""} {
		out := instanceCfg(old, 4096, java)
		hasNot(t, out, "http", "packwiz", "JoinServer", "15.235.4.37")
		has(t, out, "PreLaunchCommand=\n", "OverrideCommands=true\n", "AutomaticJava=false\n", "name=FleshCraft\n", "MaxMemAlloc=4096\n", `JavaPath="/opt/Jörg's \"Java\"/bin/java"`)
		if strings.Count(out, "MaxMemAlloc=") != 1 {
			t.Errorf("%s: memory not set once:\n%s", name, out)
		}
	}
	out := instanceCfg(oldInstanceCfg, 4096, "")
	if strings.Index(out, "MaxMemAlloc=") > strings.Index(out, "[UI]") {
		t.Error("General keys must stay before [UI]")
	}
}

func TestSetCfgSections(t *testing.T) {
	out := setCfg("[General]\nA=1\n\n[UI]\nB=2\n", "C", "3")
	if out != "[General]\nA=1\nC=3\n\n[UI]\nB=2\n" {
		t.Errorf("got %q", out)
	}
	if setCfg(out, "B", "9") == out {
		t.Error("B in [UI] must not be edited; a General B must be added")
	}
	if got := setCfg("A=1\n", "A", "2"); got != "A=2\n" {
		t.Errorf("got %q", got)
	}
}

func TestMemory(t *testing.T) {
	for total, want := range map[int]int{4096: 3072, 8000: 4096, 16384: 6144} {
		if got := autoRAM(total); got != want {
			t.Errorf("%d MB: got %d, want %d", total, got, want)
		}
	}
	if memoryOf(oldInstanceCfg, 16384) != 0 || memoryOf(strings.Replace(oldInstanceCfg, "6144", "8192", 1), 16384) != 8192 {
		t.Error("the memory of an earlier launcher is not taken over")
	}
}

func TestLayouts(t *testing.T) {
	w := windowsLayout("C:\\Users\\a\\AppData\\Local", "")
	if w.Root != "C:\\Users\\a\\AppData\\Local\\MagicLives" || w.PrismExe != "C:\\Users\\a\\AppData\\Local\\MagicLives\\Prism\\prismlauncher.exe" ||
		w.Inst != "C:\\Users\\a\\AppData\\Local\\MagicLives\\Prism\\instances\\MagicLives" || w.Starter != "C:\\Users\\a\\AppData\\Local\\MagicLives\\FleshCraft.exe" {
		t.Errorf("windows layout %+v", w)
	}
	m := macLayout("/Users/a", "")
	if m.Root != "/Users/a/Library/Application Support/MagicLives" || m.PrismApp != "/Users/a/Library/Application Support/MagicLives/Prism Launcher.app" ||
		m.Data != "/Users/a/Library/Application Support/MagicLives/PrismData" || m.Starter != "/Users/a/Library/Application Support/MagicLives/fleshcraft-launcher" ||
		m.Inst != "/Users/a/Library/Application Support/MagicLives/PrismData/instances/MagicLives" {
		t.Errorf("mac layout %+v", m)
	}
}

func TestMacStarterScript(t *testing.T) {
	s := starterScript(macLayout("/Users/o'neil", ""))
	has(t, s, "#!/bin/bash\n", "made by FleshCraft Setup", "exec \"$L\" --play", "L='/Users/o'\\''neil/Library/Application Support/MagicLives/fleshcraft-launcher'",
		`R="$(cd "$(dirname "$0")/../Resources" && pwd)"`, `"$R/window.js" "file://${R// /%20}/missing.html" FleshCraft 1180 740`)
	hasNot(t, s, "--server", "--launch", "Prism", "http")
}

// ---- unpacking -----------------------------------------------------------------------------------------------------

func TestUnzipKeepsProgramsAndLinks(t *testing.T) {
	const prog, link = "X.app/Contents/MacOS/X", "X.app/Contents/Frameworks/Current"
	dir := t.TempDir()
	put(t, string(zipOf(t, map[string]string{prog: "BINARY", link: "A", "../evil": "no", "C:/evil": "no"}, map[string]os.FileMode{prog: 0o755, link: os.ModeSymlink | 0o777})), dir, "u.zip")
	if err := unzipTo(filepath.Join(dir, "u.zip"), filepath.Join(dir, "out"), ""); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(dir, "evil")) || fileExists(filepath.Join(dir, "out", "evil")) {
		t.Error("wrote outside its folder")
	}
	if runtime.GOOS == "windows" {
		return // no exec bits or symlinks there
	}
	if fi, err := os.Stat(filepath.Join(dir, "out", prog)); err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Error("the program must stay executable")
	}
	if to, _ := os.Readlink(filepath.Join(dir, "out", link)); to != "A" {
		t.Errorf("link lost: %q", to)
	}
}

func TestUntarKeepsHardLinks(t *testing.T) {
	dir := t.TempDir()
	put(t, string(tgzOf(tarEntry{name: "./sharun", body: "PROGRAM"}, tarEntry{name: "./bin/", kind: tar.TypeDir}, tarEntry{name: "./bin/prismlauncher", link: "./sharun", kind: tar.TypeLink}, tarEntry{name: "../evil", body: "no"})), dir, "p.tar.gz")
	for i := 0; i < 2; i++ { // the second time over an existing copy
		if err := untarGz(filepath.Join(dir, "p.tar.gz"), filepath.Join(dir, "out")); err != nil {
			t.Fatal(err)
		}
	}
	if got := readText(filepath.Join(dir, "out", "bin", "prismlauncher")); got != "PROGRAM" {
		t.Errorf("the hard link was dropped: %q", got)
	}
	if fileExists(filepath.Join(dir, "evil")) {
		t.Error("wrote outside its folder")
	}
}

// ---- installing from files on this computer ------------------------------------------------------------------------

func TestInstallFromFolderAndZip(t *testing.T) {
	files := map[string]string{"pack/mods/flesh-1.jar": "flesh one", "pack/config/mine.toml": "from the kit", "pack/config/fixed.toml": "one"}
	for _, zipped := range []bool{false, true} {
		l := home(t)
		src := filepath.Join(l.lay.Root, "src", kitFolder)
		makeTestKit(t, src, "12.0.0", files)
		if zipped {
			all := map[string]string{}
			filepath.WalkDir(src, func(p string, d fs.DirEntry, _ error) error {
				if rel, _ := filepath.Rel(filepath.Dir(src), p); !d.IsDir() {
					all[filepath.ToSlash(rel)] = readText(p)
				}
				return nil
			})
			src += "-9.zip"
			put(t, string(zipOf(t, all, nil)), src)
		}
		if err := l.useKit(src); err != nil {
			t.Fatal(err)
		}
		if err := l.install(); err != nil {
			t.Fatal(err)
		}
		l.look()
		lay := l.lay
		if !l.ready || findJava(lay) == "" || readText(filepath.Join(lay.MC, "mods", "flesh-1.jar")) != "flesh one" {
			t.Fatalf("zip=%v: not installed (ready %v, java %q)", zipped, l.ready, findJava(lay))
		}
		cfg := readText(filepath.Join(lay.Inst, "instance.cfg"))
		has(t, cfg, "PreLaunchCommand=\n", "AutomaticJava=false", "JavaPath=")
		hasNot(t, cfg+readText(filepath.Join(lay.Data, "prismlauncher.cfg")), "http", "Join")
		has(t, readText(filepath.Join(lay.Inst, "mmc-pack.json")), `"version": "47.4.26"`)
		if fileExists(filepath.Join(lay.MC, "servers.dat")) {
			t.Error("a server list was written")
		}
		if l.needs != "account" || !l.first {
			t.Errorf("nobody has signed in and Minecraft's own files are missing, got %q, %v", l.needs, l.first)
		}
		if !fileExists(filepath.Join(l.lay.Root, "desk", desktopIconName)) || !l.icon {
			t.Error("no Desktop icon")
		}
		has(t, readText(filepath.Join(lay.Root, "setup-log.txt")), "FleshCraft 12.0.0 is installed")
	}
}

func TestUpdateKeepsWhatIsThePlayers(t *testing.T) {
	l := home(t)
	first, second := filepath.Join(l.lay.Root, "one"), filepath.Join(l.lay.Root, "two")
	makeTestKit(t, first, "12.0.0", map[string]string{"pack/mods/flesh-1.jar": "flesh one", "pack/mods/old.jar": "old", "pack/config/mine.toml": "kit 1", "pack/config/fixed.toml": "one"})
	makeTestKit(t, second, "12.0.1", map[string]string{"pack/mods/flesh-2.jar": "flesh two", "pack/config/mine.toml": "kit 2", "pack/config/fixed.toml": "two"})
	install := func(p string) {
		t.Helper()
		k, err := readKit(p)
		if err != nil {
			t.Fatal(err)
		}
		l.kit = k
		if err := l.install(); err != nil {
			t.Fatal(err)
		}
		l.look()
	}
	install(first)
	mc := l.lay.MC
	put(t, "my settings", mc, "config", "mine.toml")
	put(t, "changed", mc, "config", "fixed.toml")
	put(t, "my mod", mc, "mods", "my-own.jar")
	put(t, "my world", mc, "saves", "World", "level.dat")
	put(t, "my servers", mc, "servers.dat")
	install(second)
	for p, want := range map[string]string{"config/mine.toml": "my settings", "config/fixed.toml": "two", "mods/my-own.jar": "my mod", "saves/World/level.dat": "my world",
		"servers.dat": "my servers", "mods/flesh-2.jar": "flesh two", "mods/flesh-1.jar": "", "mods/old.jar": ""} {
		if got := readText(filepath.Join(mc, filepath.FromSlash(p))); got != want {
			t.Errorf("%s: got %q, want %q", p, got, want)
		}
	}
	if readText(filepath.Join(l.lay.Root, "replaced", "mods", "flesh-1.jar")) != "flesh one" {
		t.Error("a replaced mod must be kept aside, not deleted")
	}
	if runtime.GOOS == "linux" {
		has(t, readText(l.lay.PrismExe), "12.0.1") // the newer engine was unpacked over the older one
	}
}

func TestTakesOverAnInstallFromTheOldLauncher(t *testing.T) {
	l := home(t)
	put(t, oldInstanceCfg, l.lay.Inst, "instance.cfg")
	put(t, "old flesh", l.lay.MC, "mods", "flesh-0.jar")
	put(t, "mine", l.lay.MC, "mods", "my-own.jar")
	put(t, `{"cachedFiles":{"mods/flesh.pw.toml":{"cachedLocation":"mods/flesh-0.jar"},"README.md":{"cachedLocation":"README.md"},"x":{"cachedLocation":"../../outside"}}}`, l.lay.MC, "packwiz.json")
	put(t, "read me", l.lay.MC, "README.md")
	makeTestKit(t, filepath.Join(l.lay.Root, kitFolder), "12.0.0", map[string]string{"pack/mods/flesh-1.jar": "new flesh"})
	l.look()
	if l.kit != nil {
		t.Error("looked for the kit before the window was there to stand behind the question macOS may ask")
	}
	l.json() // the window asks how things are
	if l.kit == nil {
		t.Fatal("a kit in the FleshCraft folder must be found by itself")
	}
	if err := l.install(); err != nil {
		t.Fatal(err)
	}
	mods, _ := filepath.Glob(filepath.Join(l.lay.MC, "mods", "*"))
	if len(mods) != 2 || fileExists(filepath.Join(l.lay.MC, "mods", "flesh-0.jar")) {
		t.Errorf("mods: %v", mods)
	}
	cfg := readText(filepath.Join(l.lay.Inst, "instance.cfg"))
	has(t, cfg, "totalTimePlayed=11810", "PreLaunchCommand=\n")
	hasNot(t, cfg, "packwiz", "JoinServer")
}

func TestBadKits(t *testing.T) {
	l := home(t)
	dir := filepath.Join(l.lay.Root, kitFolder)
	makeTestKit(t, dir, "12.0.0", map[string]string{"pack/mods/a.jar": "right"})
	use := func() error {
		k, err := readKit(dir)
		if err != nil {
			return err
		}
		l.kit = k
		return l.install()
	}
	put(t, "wrong", dir, "pack", "mods", "a.jar")
	if err := use(); err == nil || !strings.Contains(err.Error(), "not the original") {
		t.Errorf("damaged file: %v", err)
	}
	if fileExists(filepath.Join(l.lay.MC, "mods", "a.jar")) {
		t.Error("a damaged file was installed")
	}
	os.Remove(filepath.Join(dir, "pack", "mods", "a.jar"))
	if err := use(); err == nil || !strings.Contains(err.Error(), "pack/mods/a.jar is not in this copy") {
		t.Errorf("missing file: %v", err)
	}
	if runtime.GOOS != "windows" && os.Getuid() != 0 {
		put(t, "right", dir, "pack", "mods", "a.jar")
		for _, p := range []string{filepath.Join(dir, "pack", "mods", "a.jar"), filepath.Join(dir, kitListFile)} {
			os.Chmod(p, 0)
			if l.kit = nil; use() != errLocked && l.install() != errLocked {
				t.Errorf("does not say that %s is locked", p)
			}
			l.asked = true
			if l.look(); p == filepath.Join(dir, kitListFile) && !l.locked {
				t.Error("the window does not say that the files are locked")
			}
			os.Chmod(p, 0o644)
		}
	}
	for _, p := range []string{"../a", "/a", "pack/../../a", `pack\..\a`, "C:/a", "pack/a:b"} {
		put(t, fmt.Sprintf(`{"format":1,"minecraft":"1","forge":"1","files":[{"path":%q}]}`, p), dir, kitListFile)
		if _, err := readKit(dir); err == nil {
			t.Errorf("accepted the path %q", p)
		}
	}
	for _, p := range []string{filepath.Join(l.lay.Root, "nothing"), filepath.Join(l.lay.Root, "desk")} {
		if err := l.useKit(p); err == nil {
			t.Errorf("accepted %s", p)
		}
	}
}

// ---- the offline profile and starting the game ---------------------------------------------------------------------

const testAccounts = `{"formatVersion":3,"accounts":[
 {"active":false,"type":"Offline","profile":{"name":"Nobody"},"entitlement":{"ownsMinecraft":false}},
 {"active":true,"type":"MSA","msa-client-id":"id","msa":{"exp":1,"token":"SECRET1","refresh_token":"SECRET2","extra":{"x":"SECRET3"}},"utoken":{"token":"SECRET4","extra":{"uhs":"SECRET5"}},
  "xrp-mc":{"token":"SECRET6"},"ygg":{"exp":2,"token":"SECRET7"},"profile":{"id":"aa","name":"Player_One"},"entitlement":{"canPlayMinecraft":true,"ownsMinecraft":true}}]}`

// complete fills in a finished install, as Prism leaves it after its first online start.
func complete(t *testing.T, l *launcher) {
	lay := l.lay
	put(t, "MZ", lay.PrismExe)
	put(t, oldInstanceCfg, lay.Inst, "instance.cfg")
	put(t, fmt.Sprintf(mmcPackTemplate, "1.20.1", "47.4.26"), lay.Inst, "mmc-pack.json")
	put(t, "world", lay.MC, "saves", "W", "level.dat")
	put(t, testAccounts, lay.Data, "accounts.json")
	put(t, "Language=de_DE\nJvmArgs=-XX:+UseZGC\nProxyType=None\n", lay.Data, "prismlauncher.cfg")
	put(t, "x", lay.Data, "java", "j17", "bin", map[bool]string{true: "javaw.exe", false: "java"}[runtime.GOOS == "windows"])
	put(t, `{"assetIndex":{"id":"5"},"libraries":[{"name":"a.b:c:1"},{"name":"d:e:2:natives@zip"},{"name":"no:other:1","rules":[{"action":"allow","os":{"name":"beos"}}]}]}`, lay.Data, "meta", "net.minecraft", "1.20.1.json")
	put(t, `{}`, lay.Data, "meta", "net.minecraftforge", "47.4.26.json")
	put(t, `{}`, lay.Data, "meta", "org.lwjgl3", "3.3.1.json")
	for _, p := range []string{"libraries/a/b/c/1/c-1.jar", "libraries/d/e/2/e-2-natives.zip", "assets/indexes/5.json", "libraries/com/mojang/minecraft/1.20.1/minecraft-1.20.1-client.jar",
		"libraries/net/minecraftforge/forge/1.20.1-47.4.26/forge-1.20.1-47.4.26-client.jar"} {
		put(t, "x", lay.Data, filepath.FromSlash(p))
	}
	l.look()
}

func TestMissingGameFiles(t *testing.T) {
	l := home(t)
	complete(t, l)
	if m := missingGameFiles(l.lay); len(m) > 0 || l.needs != "" || l.account != "Player_One" {
		t.Fatalf("complete install: missing %v, needs %q, account %q", m, l.needs, l.account)
	}
	for _, p := range []string{"libraries/a/b/c/1/c-1.jar", "assets/indexes/5.json", "meta/net.minecraftforge/47.4.26.json"} {
		at := filepath.Join(l.lay.Data, filepath.FromSlash(p))
		os.Rename(at, at+"~")
		if m := missingGameFiles(l.lay); len(m) != 1 || m[0] != p {
			t.Errorf("without %s: %v", p, m)
		}
		os.Rename(at+"~", at)
	}
	os.Remove(filepath.Join(l.lay.Data, "accounts.json"))
	if l.look(); l.needs != "account" {
		t.Errorf("signed out: needs %q", l.needs)
	}
}

func TestOfflineProfile(t *testing.T) {
	l := home(t)
	complete(t, l)
	lay := l.lay
	words := filepath.Join(offlineDir(lay), "translations")
	for i := 0; i < 2; i++ { // the second start finds the first one's profile
		if err := writeOfflineProfile(lay, 5000); err != nil {
			t.Fatal(err)
		}
		if i == 0 { // no list of languages yet: Prism gets an empty one, or it would never stop asking for it
			has(t, readText(filepath.Join(words, "index_v2.json")), "MMC-TRANSLATION-INDEX")
			put(t, "", words, "index_v2.json.Xy12") // left behind by a start that was broken off
			put(t, "the list", lay.Data, "translations", "index_v2.json")
			put(t, "Wörter", lay.Data, "translations", "mmc_de_DE.qm")
		}
	}
	if readText(filepath.Join(words, "index_v2.json")) != "the list" || readText(filepath.Join(words, "mmc_de_DE.qm")) != "Wörter" || fileExists(filepath.Join(words, "index_v2.json.Xy12")) {
		t.Error("Prism's languages were not taken over cleanly")
	}
	accounts := readText(filepath.Join(offlineDir(lay), "accounts.json"))
	has(t, accounts, "Player_One", `"ownsMinecraft": true`, `"active": true`)
	hasNot(t, accounts, "SECRET", "Nobody")
	has(t, readText(filepath.Join(offlineDir(lay), "prismlauncher.cfg")), "ProxyType=HTTP\n", "ProxyAddr="+deadEnd()+"\n", "ProxyPort=9\n", "AutoUpdate=false\n", "AutomaticJavaDownload=false\n", "Language=de_DE\n", "JvmArgs=-XX:+UseZGC\n", "ApplicationTheme=dark\n")
	cfg := readText(filepath.Join(offlineInst(lay), "instance.cfg"))
	has(t, cfg, "MaxMemAlloc=5000\n", "PreLaunchCommand=\n")
	hasNot(t, cfg, "http", "JoinServer")
	if readText(filepath.Join(offlineInst(lay), ".minecraft", "saves", "W", "level.dat")) != "world" || !fileExists(filepath.Join(offlineDir(lay), "libraries", "a")) {
		t.Error("the links do not lead to the player's files")
	}
	// the player's own profile is only read
	if readText(filepath.Join(lay.Data, "accounts.json")) != testAccounts || readText(filepath.Join(lay.Inst, "instance.cfg")) != oldInstanceCfg {
		t.Error("the player's own Prism profile was changed")
	}
	// links that point somewhere old are replaced, real folders never
	at := filepath.Join(offlineDir(lay), "assets")
	other := t.TempDir()
	os.Remove(at)
	makeLink(other, at)
	if err := linkTo(filepath.Join(lay.Data, "assets"), at); err != nil || !fileExists(filepath.Join(at, "indexes", "5.json")) {
		t.Errorf("old link not replaced: %v", err)
	}
	os.Remove(at)
	put(t, "keep me", at, "real.txt")
	if err := linkTo(filepath.Join(lay.Data, "assets"), at); err == nil || readText(filepath.Join(at, "real.txt")) != "keep me" {
		t.Error("a real folder was replaced")
	}
}

// fakePrism is a stand-in for Prism that writes the log lines the real one writes, and then what a game writes.
// What Prism 12.0.0 writes about signing in.
const (
	signsIn  = `echo '0.4 Debug: AuthFlow: "Logging in with Microsoft account."' >> $P; echo '0.5 Debug: RefreshSchedule: Background account refresh succeeded' >> $P`
	noAnswer = `echo '0.4 Debug: AuthFlow: "Logging in with Microsoft account."' >> $P; echo '0.5 Warning: OAuth2 request failed: ""' >> $P; echo '0.5 Debug: RefreshSchedule: Background account refresh failed: "Failed to refresh token."' >> $P; sleep 60`
	refuses  = `echo '0.4 Debug: AuthFlow: "Logging in with Microsoft account."' >> $P; echo '0.5 Warning: OAuth2 request failed: "{\"error\":\"invalid_grant\"}"' >> $P; echo '0.5 Debug: RefreshSchedule: Background account refresh failed: "Failed to refresh token."' >> $P; sleep 2`
)

// fakePrism puts a script in Prism's place. sign is what happens when it starts with the player's own profile, after is
// what it does next, in both profiles.
func fakePrism(t *testing.T, l *launcher, sign, after string) {
	if runtime.GOOS != "linux" {
		t.Skip("the stand-in engine is a shell script")
	}
	put(t, `#!/bin/bash
echo "$@" >> `+l.lay.Root+`/args
D="${0%/*}"; I="`+l.lay.Inst+`"; [ "$1" = -d ] && D="$2" && I="$2/instances/FleshCraft"
mkdir -p "$D/logs" "$I/.minecraft/logs"; P="$D/logs/PrismLauncher-0.log"; G="$I/.minecraft/logs/latest.log"
echo '0.1 Debug: <> Settings loaded.' > $P; sleep .2; echo '0.3 Debug: <> Instance "FleshCraft" launching' >> $P; sleep .2
if [ "$1" != -d ]; then `+sign+`; sleep .2; fi
`+after+"\n", l.lay.PrismExe)
}

func runPlay(t *testing.T, l *launcher) (error, []float64) {
	t.Helper()
	var seen []float64
	done := make(chan error, 1)
	go func() { done <- l.play() }()
	for {
		select {
		case err := <-done:
			return err, seen
		case <-time.After(20 * time.Millisecond):
		}
		l.mu.Lock()
		if p := l.job.Percent; len(seen) == 0 || seen[len(seen)-1] != p {
			seen = append(seen, p)
		}
		l.mu.Unlock()
	}
}

const gameOpens = `echo '[new] ModLauncher running: args' > $G; sleep .4; echo '[new] Requested GL version 4.6 got version 4.6' >> $G; sleep 1`

func TestPlay(t *testing.T) {
	l := home(t)
	complete(t, l)
	put(t, "[old] ModLauncher running\n[old] Requested GL version 4.6 got version 4.6\n", l.lay.MC, "logs", "latest.log") // from the last game
	put(t, `{"transparency":0,"size":100}`, l.lay.MC, "config", "wigo.json")
	fakePrism(t, l, signsIn, gameOpens)
	l.change(func(s *settings) { s.MemoryMB = 3000 })
	err, seen := runPlay(t, l)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Trim(fmt.Sprint(seen), "[]"); !strings.HasPrefix("0 3 12 28 34 66 100", got) && !strings.HasPrefix("3 12 28 34 66 100", got) {
		t.Errorf("progress %v", seen)
	}
	if got := readText(filepath.Join(l.lay.MC, "config", "wigo.json")); got != `{"transparency":50,"size":100}` {
		t.Errorf("WIGO's panels: %s", got)
	}
	// the player's own profile, which can sign in, and no word about a server
	id := filepath.Base(l.lay.Inst)
	if got, want := strings.TrimSpace(readText(filepath.Join(l.lay.Root, "args"))), "--launch "+id+" --profile Player_One"; got != want {
		t.Errorf("Prism was started with\n%s\nwant\n%s", got, want)
	}
	cfg := readText(filepath.Join(l.lay.Inst, "instance.cfg"))
	has(t, cfg, "MaxMemAlloc=3000\n", "PreLaunchCommand=\n")
	hasNot(t, cfg, "http", "JoinServer")
	if readText(filepath.Join(l.lay.Data, "accounts.json")) != testAccounts {
		t.Error("the launcher changed the player's account; only Prism may do that")
	}
	stopAll(l.lay)
	// a crash left its Prism open; the player has another one open, with another Minecraft in it
	fakePrism(t, l, "true", `[ "$1" != -d ] && bash -c 'sleep 60; true' -Djava.library.path=$D/instances/Other/natives `+l.lay.PrismDir+`/jars/NewLaunch.jar; sleep 60`)
	startPrism(l.lay, "-d", offlineDir(l.lay))
	startPrism(l.lay)
	time.Sleep(time.Second)
	before := processes(l.lay)
	fakePrism(t, l, signsIn, `echo '[newer] ModLauncher running: args; got version 4.6' > $G; sleep 1`)
	if err, _ := runPlay(t, l); err != nil || len(before) != 3 {
		t.Errorf("with a Prism left open by a crash (%v): %v", before, err)
	}
	stopAll(l.lay)
	after := processes(l.lay)
	for _, p := range before {
		if slices.Contains(after, p) == p.ours {
			t.Errorf("a leftover has to go, what the player opened has to stay: had %v, now %v", before, after)
		}
		if h, err := os.FindProcess(p.pid); err == nil {
			h.Kill()
		}
	}
	// a Prism that is only open for the account makes room for the start
	fakePrism(t, l, "true", `sleep 60`)
	startPrism(l.lay)
	time.Sleep(time.Second)
	before = processes(l.lay)
	fakePrism(t, l, signsIn, `echo '[newest] ModLauncher running: args; got version 4.6' > $G; sleep 1`)
	if err, _ := runPlay(t, l); err != nil || len(before) != 1 || slices.Contains(processes(l.lay), before[0]) {
		t.Errorf("with an idle Prism open (%v): %v", before, err)
	}
}

// TestGameGoesOn: from FleshCraft 1.0.3 on the game brings a window that goes on with the launcher's picture.
func TestGameGoesOn(t *testing.T) {
	l := home(t)
	complete(t, l)
	put(t, "jar", l.lay.MC, "mods", "fleshcraft-window-1.0.3.jar")
	starts := `echo '[new] ModLauncher running: args' > $G; echo '[new] Loading ImmediateWindowProvider fmlearlywindow' >> $G; sleep .3; `
	for _, c := range []struct {
		name, game string
		on         bool
		most       float64
	}{
		{"its own window", `echo '[new] [main/INFO] [FleshCraft/Window/]: Trying GL version 4.6' >> $G; echo '[new] [main/INFO] [FleshCraft/Window/]: Requested GL version 4.6 got version 4.6' >> $G; sleep .3; echo '[new] [main/INFO] [FleshCraft/Window/]: The window is open after 300 ms' >> $G; sleep 1`, true, 18},
		{"Forge's window after all", `echo '[new] [main/INFO] [FleshCraft/Window/]: Trying GL version 4.6' >> $G; sleep .3; echo '[new] [main/INFO] [EARLYDISPLAY/]: Requested GL version 4.6 got version 4.6' >> $G; sleep 1`, false, 18},
		{"no early window at all", `sleep .3; echo '[new] Backend library: LWJGL version 3.3.1' >> $G; sleep 1`, false, 18},
	} {
		fakePrism(t, l, signsIn, starts+c.game)
		err, seen := runPlay(t, l)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if l.goesOn != c.on || !l.alone || slices.Max(seen) > c.most+0.01 {
			t.Errorf("%s: goes on %v, alone %v, progress %v", c.name, l.goesOn, l.alone, seen)
		}
		stopAll(l.lay)
		os.Remove(gameLog(l.lay))
	}
	// an older game: nothing changes
	os.Remove(filepath.Join(l.lay.MC, "mods", "fleshcraft-window-1.0.3.jar"))
	fakePrism(t, l, signsIn, gameOpens)
	if err, seen := runPlay(t, l); err != nil || l.goesOn || slices.Max(seen) < 60 { // the very last step may come too late to be seen here
		t.Errorf("without that window: %v, goes on %v, progress %v", err, l.goesOn, seen)
	}
}

// While the game loads, the page has no Stop button and no hum, because the game's own window has neither. When the game
// doesn't come after all, both are back at once, also for the next try.
func TestAStartThatFailsIsForgotten(t *testing.T) {
	l := home(t)
	for _, end := range []error{errStopped, errors.New("gone"), nil} {
		l.start("play", "launching", func() error {
			l.mu.Lock()
			l.goesOn, l.alone = true, true
			l.mu.Unlock()
			return end
		})
		for i := 0; i < 500 && l.busy(); i++ {
			time.Sleep(10 * time.Millisecond)
		}
		var page struct {
			Phase string
			Alone bool
		}
		if err := json.Unmarshal(l.json(), &page); err != nil || page.Alone != (end == nil) {
			t.Errorf("a start that ends with %v: phase %s, alone %v, %v", end, page.Phase, page.Alone, err)
		}
	}
}

func TestHandoffNote(t *testing.T) {
	l := home(t)
	note := filepath.Join(l.lay.MC, noteName)
	os.MkdirAll(l.lay.MC, 0o755)
	look := `{"when":1798755412745,"calm":1,"x":-12,"y":30.5,"width":1180,"height":740,"maximized":0,"clock":12.5,"path":7}`
	l.leaveNote(look)
	l.phase, l.job.Status = "launching", "Loading the mods"
	l.leaveNote(look)
	if fileExists(note) {
		t.Error("there is a note although no window waits for it")
	}
	l.goesOn = true
	l.leaveNote("nonsense")
	if fileExists(note) {
		t.Error("nonsense was written down")
	}
	l.leaveNote(look)
	want := "text=Loading the mods\nwhen=1798755412745.0000\ncalm=1.0000\nx=-12.0000\ny=30.5000\nwidth=1180.0000\nheight=740.0000\nmaximized=0.0000\nclock=12.5000\n"
	if got := readText(note); got != want || fileExists(note+".new") {
		t.Errorf("the note says\n%s\nwant\n%s", got, want)
	}
}

func TestPlayWithoutInternet(t *testing.T) {
	l := home(t)
	complete(t, l)
	fakePrism(t, l, noAnswer, gameOpens)
	if err, _ := runPlay(t, l); err != nil {
		t.Fatal(err)
	}
	want := "--launch " + filepath.Base(l.lay.Inst) + " --profile Player_One\n-d " + offlineDir(l.lay) + " --launch FleshCraft --offline Player_One\n"
	if got := readText(filepath.Join(l.lay.Root, "args")); got != want {
		t.Errorf("Prism was started with\n%s\nwant\n%s", got, want)
	}
	has(t, l.job.Detail, "single-player works")
	hasNot(t, readText(filepath.Join(offlineDir(l.lay), "accounts.json")), "SECRET")
	stopAll(l.lay)
	// the very first start cannot do without
	os.Remove(filepath.Join(l.lay.Data, "libraries", "a", "b", "c", "1", "c-1.jar"))
	if err, _ := runPlay(t, l); err == nil || !strings.Contains(err.Error(), "first start fetches Minecraft") || len(processes(l.lay)) > 0 {
		t.Errorf("a first start without internet: %v, still running %v", err, processes(l.lay))
	}
	if l.look(); l.needs != "" || !l.first {
		t.Errorf("needs %q, first %v", l.needs, l.first)
	}
}

// TestSignInAgain: Microsoft can end a sign-in, after a long break for example. Prism asks the player about it.
func TestSignInAgain(t *testing.T) {
	l := home(t)
	complete(t, l)
	fakePrism(t, l, refuses, `exit 0`)
	done := make(chan error, 1)
	go func() { done <- l.play() }()
	asked := false
	for {
		select {
		case err := <-done:
			if !asked || err == nil || !strings.Contains(err.Error(), "press Yes") {
				t.Errorf("asked %v, then %v", asked, err)
			}
			if fileExists(offlineDir(l.lay)) {
				t.Error("started without the internet although Microsoft had answered")
			}
			return
		case <-time.After(20 * time.Millisecond):
		}
		l.mu.Lock()
		asked = asked || l.job.Status == "Sign in again"
		l.mu.Unlock()
	}
}

func TestSignState(t *testing.T) {
	const asks, fails = `1 AuthFlow: "Logging in with Microsoft account."` + "\n", `2 RefreshSchedule: Background account refresh failed: "x"`
	for log, want := range map[string]int{
		"": signNone, asks: signWaits, asks + signedIn: signDone, asks + "Java checker succeeded": signDone,
		asks + `OAuth2 request failed: ""` + "\n" + fails:                                 signOffline, // no network
		asks + `OAuth2 request failed: "<html>log in to the hotel</html>"` + "\n" + fails: signOffline,
		asks + `OAuth2 request failed: "{\"error\":\"invalid_grant\"}"` + "\n" + fails:    signRefused,
		asks + "Reply error: QNetworkReply::HostNotFoundError\n" + fails:                  signOffline,
		asks + "Reply error: QNetworkReply::ServiceUnavailableError\n" + fails:            signOffline,
		asks + "Reply error: QNetworkReply::AuthenticationRequiredError\n" + fails:        signRefused,
		asks + " Internal error no.: QNetworkReply::TimeoutError\n" + fails:               signOffline,
		asks + fails: signRefused,
		asks + `OAuth2 request failed: "{\"error\":\"invalid_grant\"}"` + "\n" + asks:            signWaits, // signing in again
		asks + `OAuth2 request failed: "{\"error\":\"invalid_grant\"}"` + "\n" + asks + signedIn: signDone,
	} {
		if got := signState(log); got != want {
			t.Errorf("%d instead of %d for\n%s", got, want, log)
		}
	}
}

// TestSigningIn: Prism is opened for the sign-in, and closed when the account is there.
func TestSigningIn(t *testing.T) {
	l := home(t)
	complete(t, l)
	os.Remove(filepath.Join(l.lay.Data, "accounts.json"))
	fakePrism(t, l, "true", "sleep 60")
	l.look()
	if l.startPlay(); l.phase != "signin" || l.needs != "account" {
		t.Fatalf("phase %s, needs %q", l.phase, l.needs)
	}
	if err := l.openPrism(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if l.look(); l.phase != "signin" || len(processes(l.lay)) == 0 {
		t.Fatalf("Prism has to stay until the player has signed in: phase %s, %v", l.phase, processes(l.lay))
	}
	before := processes(l.lay)
	if err := l.openPrism(); err != nil { // pressed once more, after closing Prism's question
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if after := processes(l.lay); len(after) != len(before) || after[0].pid == before[0].pid {
		t.Errorf("a second SIGN IN has to start Prism afresh: %v, then %v", before, after)
	}
	put(t, testAccounts, l.lay.Data, "accounts.json")
	if l.look(); l.phase != "idle" || l.account != "Player_One" || len(processes(l.lay)) > 0 {
		t.Errorf("after the sign-in: phase %s, account %q, still open %v", l.phase, l.account, processes(l.lay))
	}
}

func TestPlayStopsAndFails(t *testing.T) {
	l := home(t)
	complete(t, l)
	fakePrism(t, l, signsIn, `sleep 60`)
	idle := func() {
		for i := 0; i < 200 && l.busy(); i++ {
			time.Sleep(20 * time.Millisecond)
		}
		if l.phase != "idle" || len(processes(l.lay)) > 0 {
			t.Errorf("after Stop: phase %s, still running %v", l.phase, processes(l.lay))
		}
	}
	l.startPlay()
	l.stopPlay() // in the very first moment, and twice
	l.stopPlay()
	idle()
	if fileExists(filepath.Join(l.lay.Root, "args")) {
		t.Error("Prism was started although Stop came first")
	}
	l.startPlay()
	for i := 0; i < 100; i++ {
		l.mu.Lock()
		ready := l.stop != nil && l.job.Percent >= 28
		l.mu.Unlock()
		if ready {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	l.stopPlay()
	idle()
	fakePrism(t, l, signsIn, `echo '1.0 Critical: Launch failed: no idea' >> $P; exit 1`)
	err, _ := runPlay(t, l)
	if err == nil {
		t.Fatal("a game that closes at once must be an error")
	}
	has(t, l.details(), "Launch failed: no idea")
	// the game crashes, or its Java does not even start, and Prism stays open to show its log
	for _, c := range []struct{ game, says string }{
		{`echo '[main/INFO] ModLauncher running: args' > $G; sleep 2; true`, "stopped before its window opened"},
		{`sleep 2; true`, "too much memory"},
		{`true`, "too much memory"}, // gone before anyone saw it
	} {
		fakePrism(t, l, signsIn, `echo '1.0 Critical: [launcher.task.net.download] no way out' >> $P; echo '1.1 -Djava.library.path=natives' >> $P
G=$G bash -c "`+c.game+`" -Djava.library.path=natives "$I/natives"; echo '3.0 Critical: exit code 1' >> $P; sleep 60`)
		os.Remove(gameLog(l.lay))
		began := time.Now()
		if err, _ := runPlay(t, l); err == nil || !strings.Contains(err.Error(), c.says) || time.Since(began) > 14*time.Second || len(processes(l.lay)) > 0 {
			t.Errorf("a crash (%s): %v after %v, still running %v", c.game, err, time.Since(began), processes(l.lay))
		}
		has(t, l.details(), "Prism: 3.0 Critical: exit code 1")
		hasNot(t, l.details(), "Prism: 1.0 Critical: [launcher.task.net")
	}
	// the internet goes away in the middle of the first start
	os.Remove(filepath.Join(l.lay.Data, "libraries", "a", "b", "c", "1", "c-1.jar"))
	fakePrism(t, l, signsIn, `exit 1`)
	if err, _ := runPlay(t, l); err == nil || !strings.Contains(err.Error(), "Not everything arrived") {
		t.Errorf("missing library: %v", err)
	}
}

// ---- the page and its server ---------------------------------------------------------------------------------------

func TestServerLetsOnlyItsOwnWindowIn(t *testing.T) {
	l := home(t)
	u, err := serveUI(l)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u.url, "http://127.0.0.1:") {
		t.Fatalf("the page must stay on this computer: %s", u.url)
	}
	ask := func(method, path, host, key string) (int, string, http.Header) {
		r, _ := http.NewRequest(method, "http://"+u.host+"/"+path, nil)
		r.Host = host
		r.Header.Set("X-FleshCraft", key)
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b), resp.Header
	}
	code, page, h := ask("GET", "?t="+u.key, u.host, "")
	if code != 200 || !strings.Contains(page, "<title>FleshCraft</title>") {
		t.Errorf("page: %d", code)
	}
	has(t, h.Get("Content-Security-Policy"), "default-src 'none'", "connect-src 'self'")
	for _, c := range []struct {
		method, path, host, key string
		want                    int
	}{{"GET", "state", u.host, u.key, 200}, {"GET", "state", u.host, "", 403}, {"GET", "state", "evil.example", u.key, 403}, {"POST", "do/quit", u.host, "guess", 403},
		{"GET", "do/quit", u.host, u.key, 405}, {"POST", "do/nonsense", u.host, u.key, 500}, {"GET", "../ui.go", u.host, u.key, 404}, {"POST", "do/memory?v=99", u.host, u.key, 500}, {"POST", "do/memory?v=4096", u.host, u.key, 200},
		{"POST", "do/motion?v=wild", u.host, u.key, 500}, {"POST", "do/motion?v=calm", u.host, u.key, 200}} {
		if code, body, _ := ask(c.method, c.path, c.host, c.key); code != c.want {
			t.Errorf("%s %s (host %s): %d %s, want %d", c.method, c.path, c.host, code, body, c.want)
		}
	}
	if again := newLauncher(); again.memory() != 4096 || again.set.Motion != "calm" {
		t.Error("the chosen memory or motion was not saved")
	}
	for _, f := range []string{"app.js", "style.css", "word.png"} {
		if code, _, h := ask("GET", f, u.host, ""); code != 200 || h.Get("Content-Type") == "" {
			t.Errorf("%s: %d %q", f, code, h.Get("Content-Type"))
		}
	}
}

// ---- no way out ----------------------------------------------------------------------------------------------------

// TestNoNetworkCode reads the launcher's source for every system and fails when something could open a connection. Only
// shader.go may, and only to Modrinth; update.go too, and only to the pack's GitHub releases.
func TestNoNetworkCode(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range src.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			if (p == "net" || strings.HasPrefix(p, "net/") || strings.HasPrefix(p, "crypto/tls") || strings.Contains(p, "x/net")) && !(f == "ui.go" && (p == "net" || p == "net/http")) && !((f == "shader.go" || f == "update.go") && p == "net/http") && !(f == "update.go" && p == "net/url") {
				t.Errorf("%s imports %s", f, p)
			}
		}
		ast.Inspect(src, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ImportSpec: // checked above
				return false
			case *ast.SelectorExpr: // ui.go may serve the page, but not call out
				if pkg, ok := n.X.(*ast.Ident); ok && f != "shader.go" && f != "update.go" && (pkg.Name == "net" || pkg.Name == "http") && regexp.MustCompile(`^(Dial|Lookup|Get|Post|Head|Client|DefaultClient|NewRequest|Transport|DefaultTransport|Resolver)`).MatchString(n.Sel.Name) {
					t.Errorf("%s uses %s.%s", f, pkg.Name, n.Sel.Name)
				}
			case *ast.BasicLit:
				v := strings.ToLower(n.Value)
				if f == "shader.go" && v == `"https://cdn.modrinth.com/"` || f == "update.go" && (v == `"https://github.com/fuckitscomingout/magiclives-pack/releases/download/fleshcraft-channel/channel.json"` || v == `"github.com"` || v == `"objects.githubusercontent.com"` || v == `"release-assets.githubusercontent.com"` || v == `"https"`) {
					return true
				}
				for _, bad := range []string{"https://", "github", "packwiz-installer", "curl", "wget", "webrequest", "15.235.4.37"} {
					if strings.Contains(v, bad) {
						t.Errorf("%s contains %s", f, n.Value)
					}
				}
				if strings.Contains(v, "http://") && f != "ui.go" && f != "mac_starter.go" { // the page's own address; a file format's name
					t.Errorf("%s contains %s", f, n.Value)
				}
			}
			return true
		})
	}
}

// TestPageUsesNothingFromOutside does the same for the page.
func TestPageUsesNothingFromOutside(t *testing.T) {
	outside := regexp.MustCompile(`(?i)https?://|\bwss?://|\burl\(\s*['"]?//|WebSocket|EventSource|sendBeacon|RTCPeerConnection|importScripts|15\.235\.4\.37|multiplayer|join the server`)
	fs.WalkDir(uiFiles, ".", func(p string, d fs.DirEntry, _ error) error {
		switch filepath.Ext(p) {
		case ".html", ".js", ".css":
			b, _ := uiFiles.ReadFile(p)
			for i, line := range strings.Split(string(b), "\n") {
				if m := outside.FindString(line); m != "" {
					t.Errorf("%s:%d contains %q", p, i+1, m)
				}
			}
		}
		return nil
	})
}

// The page's dark start is a line that our own window takes out again, so it has to be there word for word.
func TestPageStartsDark(t *testing.T) {
	b, _ := uiFiles.ReadFile("assets/ui/index.html")
	has(t, string(b), darkPage, `<body bgcolor="#070204">`)
}
