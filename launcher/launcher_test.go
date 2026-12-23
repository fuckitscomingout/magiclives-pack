package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// instance.cfg as Prism saves it on a real 1.1.x install
const oldInstanceCfg = "[General]\nInstanceType=OneSix\nname=FleshCraft\niconKey=fleshcraft\nnotes=Updates itself every time you press Launch. Just play.\nOverrideCommands=true\nPreLaunchCommand=\\\"$INST_JAVA\\\" -jar packwiz-installer-bootstrap.jar -g https://raw.githubusercontent.com/fuckitscomingout/magiclives-pack/main/pack.toml\nOverrideMemory=true\nMinMemAlloc=2048\nMaxMemAlloc=6144\nLowMemWarning=false\nAutomaticJava=true\nOverrideConsole=true\nShowConsole=false\nShowConsoleOnError=true\nOverrideMiscellaneous=true\nJoinServerOnLaunch=true\nJoinServerOnLaunchAddress=15.235.4.37:25628\nConfigVersion=1.3\nJavaPath=C:/x/javaw.exe\ntotalTimePlayed=11810\n\n[UI]\nmods_Page\\Columns=\"AAAA\"\n"

func TestRemoveAutoJoin(t *testing.T) {
	out, changed := removeAutoJoin(oldInstanceCfg)
	if !changed || strings.Contains(out, "JoinServerOnLaunch") {
		t.Fatalf("join settings left:\n%s", out)
	}
	for _, keep := range []string{"JavaPath=C:/x/javaw.exe", "totalTimePlayed=11810", "[UI]", "mods_Page", "ConfigVersion=1.3"} {
		if !strings.Contains(out, keep) {
			t.Errorf("lost %q", keep)
		}
	}
	if _, again := removeAutoJoin(out); again {
		t.Error("second pass changed something")
	}
	crlf := strings.ReplaceAll(oldInstanceCfg, "\n", "\r\n")
	out2, _ := removeAutoJoin(crlf)
	if strings.Contains(out2, "JoinServer") || !strings.Contains(out2, "\r\n") {
		t.Error("CRLF file not handled")
	}
}

func TestInstanceCfgUpgrade(t *testing.T) {
	out := instanceCfg(oldInstanceCfg, 4096, packURLDefault)
	if strings.Contains(out, "JoinServerOnLaunch") {
		t.Fatal("join settings left")
	}
	if !strings.Contains(out, "MaxMemAlloc=4096") || strings.Count(out, "MaxMemAlloc=") != 1 {
		t.Error("memory not set once")
	}
	if !strings.Contains(out, "PreLaunchCommand=\\\"$INST_JAVA\\\" -jar packwiz-installer-bootstrap.jar -g "+packURLDefault) {
		t.Errorf("pre-launch command wrong:\n%s", out)
	}
	ui := strings.Index(out, "[UI]")
	if ui < 0 || strings.Index(out, "MaxMemAlloc=") > ui {
		t.Error("General keys must stay before [UI]")
	}
}

func TestInstanceCfgFresh(t *testing.T) {
	out := instanceCfg("", 6144, "https://example.test/pack.toml")
	for _, want := range []string{"InstanceType=OneSix", "name=FleshCraft", "iconKey=fleshcraft",
		"PreLaunchCommand=\"$INST_JAVA\" -jar packwiz-installer-bootstrap.jar -g https://example.test/pack.toml", "MaxMemAlloc=6144", "AutomaticJava=true"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "Join") {
		t.Error("fresh instance must not join a server")
	}
}

func TestSetCfgSections(t *testing.T) {
	in := "[General]\nA=1\n\n[UI]\nB=2\n"
	out := setCfg(in, "C", "3")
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

func TestServersDat(t *testing.T) {
	newB, _ := base64.StdEncoding.DecodeString(serversNewB64)
	oldB, _ := base64.StdEncoding.DecodeString(serversOldB64)
	if !bytes.Contains(newB, []byte("FleshCraft")) || !bytes.Contains(newB, []byte(serverAddr)) {
		t.Fatal("new servers.dat should name FleshCraft at the server address")
	}
	if out, backup, write := serversDat(nil, false); !write || backup || !bytes.Equal(out, newB) {
		t.Error("missing file: write the FleshCraft entry")
	}
	if out, backup, write := serversDat(oldB, true); !write || !backup || !bytes.Equal(out, newB) {
		t.Error("old MagicLives default: back up and replace")
	}
	custom := append(append([]byte{}, newB...), 1, 2, 3)
	if _, _, write := serversDat(custom, true); write {
		t.Error("a player's own list must be kept")
	}
}

func TestParsePackToml(t *testing.T) {
	p := parsePackToml([]byte("name = \"FleshCraft\"\nauthor = \"x\"\nversion = \"0.9\"\npack-format = \"packwiz:1.1.0\"\n\n[index]\nfile = \"index.toml\"\nhash-format = \"sha256\"\n\n[versions]\nforge = \"47.4.26\"\nminecraft = \"1.20.1\"\n"))
	if p != (packInfo{"FleshCraft", "0.9", "1.20.1", "47.4.26"}) {
		t.Errorf("got %+v", p)
	}
}

func TestPickPrismAsset(t *testing.T) {
	api := []byte("{\"tag_name\":\"11.2.0\",\"assets\":[{\"name\":\"PrismLauncher-Windows-MinGW-w64-Setup-11.2.0.exe\",\"browser_download_url\":\"u0\"},{\"name\":\"PrismLauncher-Windows-MinGW-w64-Portable-11.2.0.zip\",\"browser_download_url\":\"u1\",\"digest\":\"sha256:abcd\",\"size\":5},{\"name\":\"PrismLauncher-macOS-11.2.0.zip\",\"browser_download_url\":\"u2\"}]}")
	a, err := pickPrismAsset(api, "windows-amd64")
	if err != nil || a.URL != "u1" || a.SHA256 != "abcd" || a.Version != "11.2.0" {
		t.Errorf("windows: %+v %v", a, err)
	}
	if a, _ := pickPrismAsset(api, "darwin"); a.URL != "u2" {
		t.Errorf("mac: %+v", a)
	}
	if fb := fallbackPrismAsset("windows-amd64"); fb.URL != "https://github.com/PrismLauncher/PrismLauncher/releases/download/11.1.1/PrismLauncher-Windows-MinGW-w64-Portable-11.1.1.zip" {
		t.Errorf("fallback %s", fb.URL)
	}
}

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{{"1.1.2", "1.1.1", true}, {"1.1.1", "1.1.2", false}, {"1.1.10", "1.1.9", true}, {"1.2", "1.1.9", true}, {"1.1.2", "1.1.2", false}}
	for _, c := range cases {
		if newerVersion(c.a, c.b) != c.want {
			t.Errorf("%s > %s should be %v", c.a, c.b, c.want)
		}
	}
}

func TestParseManifest(t *testing.T) {
	b := []byte("{\"version\":\"1.1.1\",\"windows\":{\"url\":\"https://x/FleshCraft-Setup.exe\",\"sha256\":\"2b91\",\"size\":8523264},\"mac\":{\"url\":\"https://x/mac.zip\",\"sha256\":\"2a40\",\"size\":6448308},\"linux\":{\"url\":\"https://x/l\",\"sha256\":\"dc3b\",\"size\":6375}}")
	m, err := parseManifest(b)
	if err != nil || m.Version != "1.1.1" || m.Windows.Size != 8523264 || m.Mac.SHA256 != "2a40" || m.Linux.URL != "https://x/l" {
		t.Errorf("%+v %v", m, err)
	}
}

func TestPrismArgsNeverJoin(t *testing.T) {
	lay := windowsLayout("C:\\Users\\a\\AppData\\Local", "")
	for _, acct := range []bool{true, false} {
		a := strings.Join(prismArgs(lay, acct), " ")
		if strings.Contains(a, "--server") || strings.Contains(a, "-s ") || strings.Contains(a, serverAddr) {
			t.Fatalf("args join a server: %s", a)
		}
		if acct && !strings.Contains(a, "--launch "+instanceFolder) {
			t.Errorf("should launch the instance: %s", a)
		}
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
	if a := strings.Join(prismArgsFor("darwin", m, true), " "); a != "-d /Users/a/Library/Application Support/MagicLives/PrismData --launch MagicLives" {
		t.Errorf("mac args %q", a)
	}
}

func TestMacStarterScript(t *testing.T) {
	s := starterScript(macLayout("/Users/o'neil", ""))
	if strings.Contains(s, "--server") || strings.Contains(s, serverAddr) {
		t.Fatal("starter joins a server")
	}
	for _, want := range []string{"#!/bin/bash\n", "made by FleshCraft Setup", "exec \"$L\" --play", "--launch MagicLives", "L='/Users/o'\\''neil/Library/Application Support/MagicLives/fleshcraft-launcher'"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
}

func TestDownloadChecksum(t *testing.T) {
	body := []byte("hello launcher")
	sum := sha256.Sum256(body)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer srv.Close()
	dir := t.TempDir()
	st := newState("setup")
	if err := download(st, srv.URL, filepath.Join(dir, "a"), hex.EncodeToString(sum[:]), nil); err != nil {
		t.Fatal(err)
	}
	if err := download(st, srv.URL, filepath.Join(dir, "b"), strings.Repeat("0", 64), nil); err == nil || fileExists(filepath.Join(dir, "b")) {
		t.Fatal("bad checksum must fail and leave no file")
	}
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

func TestBinFromZipAndUnzip(t *testing.T) {
	z := zipOf(t, map[string]string{
		"FleshCraft Setup.app/Contents/Info.plist":             "plist",
		"FleshCraft Setup.app/Contents/MacOS/FleshCraft Setup": "BINARY",
		"FleshCraft Setup.app/Contents/Frameworks/Current":     "A",
	}, map[string]os.FileMode{
		"FleshCraft Setup.app/Contents/MacOS/FleshCraft Setup": 0o755,
		"FleshCraft Setup.app/Contents/Frameworks/Current":     os.ModeSymlink | 0o777,
	})
	b, err := binFromZip(z)
	if err != nil || string(b) != "BINARY" {
		t.Fatalf("%q %v", b, err)
	}
	dir := t.TempDir()
	zp := filepath.Join(dir, "u.zip")
	os.WriteFile(zp, z, 0o644)
	if err := unzipTo(zp, filepath.Join(dir, "out"), ""); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return // no exec bits or symlinks there; unzipTo is only used for app bundles on macOS
	}
	fi, err := os.Stat(filepath.Join(dir, "out", "FleshCraft Setup.app", "Contents", "MacOS", "FleshCraft Setup"))
	if err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Error("program must stay executable")
	}
	if tgt, err := os.Readlink(filepath.Join(dir, "out", "FleshCraft Setup.app", "Contents", "Frameworks", "Current")); err != nil || tgt != "A" {
		t.Errorf("symlink not kept: %q %v", tgt, err)
	}
}

func TestUIPage(t *testing.T) {
	for _, bad := range []string{"joins the server", "joined automatically", "straight into the FleshCraft server", "Server list", "Multiplayer", "15.235.4.37", "d-ip", "PebbleHost", "luvyu2", "server", "Server"} {
		if bytes.Contains(indexHTML, []byte(bad)) {
			t.Fatalf("the page still contains server/connect UI text: %q", bad)
		}
	}
	st := newState("setup")
	u, err := serveUI(st)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(strings.Replace(u.url, "/?mode=setup", "/state", 1))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.NewDecoder(resp.Body).Decode(&m)
	resp.Body.Close()
	if _, ok := m["server"]; ok {
		t.Error("state should not expose server")
	}
	for _, k := range []string{"phase", "step", "percent", "status", "launcher", "ramTotalMB", "ramAutoMB", "installed", "firstSignIn"} {
		if _, ok := m[k]; !ok {
			t.Errorf("state lacks %s", k)
		}
	}
	if m["launcher"] != launcherVersion {
		t.Errorf("launcher version %v", m["launcher"])
	}
	page, _ := http.Get(strings.Replace(u.url, "/?mode=setup", "/", 1))
	pb, _ := io.ReadAll(page.Body)
	if !bytes.Contains(pb, []byte("FleshCraft pack")) || !bytes.Contains(pb, []byte("Desktop icon")) {
		t.Error("page not served")
	}
}

// TestSetupEndToEnd installs into a temp folder against a local fake GitHub and checks every file setup writes,
// then upgrades a 1.1.x-style install and checks that the join settings are gone.
func TestSetupEndToEnd(t *testing.T) {
	var tgz bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	for _, f := range []struct{ n, b string }{{"PrismLauncher", "#!/bin/sh\n"}, {"portable.txt", ""}} {
		tw.WriteHeader(&tar.Header{Name: f.n, Mode: 0o755, Size: int64(len(f.b)), Typeflag: tar.TypeReg})
		io.WriteString(tw, f.b)
	}
	tw.Close()
	gz.Close()
	jar := zipOf(t, map[string]string{"META-INF/MANIFEST.MF": "Manifest-Version: 1.0\n"}, nil)
	mux := http.NewServeMux()
	var srv *httptest.Server
	pzip := zipOf(t, map[string]string{"prismlauncher.exe": "MZ", "portable.txt": ""}, nil)
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "{\"tag_name\":\"11.1.1\",\"assets\":[{\"name\":\"PrismLauncher-Linux-Qt6-Portable-11.1.1.tar.gz\",\"browser_download_url\":\"%s/prism.tgz\"},{\"name\":\"PrismLauncher-Windows-MinGW-w64-Portable-11.1.1.zip\",\"browser_download_url\":\"%s/prism.zip\"}]}", srv.URL, srv.URL)
	})
	mux.HandleFunc("/prism.tgz", func(w http.ResponseWriter, r *http.Request) { w.Write(tgz.Bytes()) })
	mux.HandleFunc("/prism.zip", func(w http.ResponseWriter, r *http.Request) { w.Write(pzip) })
	mux.HandleFunc("/pack.toml", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "name = \"FleshCraft\"\nversion = \"0.9\"\n[versions]\nforge = \"47.4.26\"\nminecraft = \"1.20.1\"\n")
	})
	mux.HandleFunc("/jar", func(w http.ResponseWriter, r *http.Request) { w.Write(jar) })
	srv = httptest.NewServer(mux)
	defer srv.Close()
	bootstrapLatest, installerLatest = srv.URL+"/jar", srv.URL+"/jar"
	root := t.TempDir()
	t.Setenv("ML_ROOT", root)
	t.Setenv("ML_PRISM_API", srv.URL+"/api")
	t.Setenv("ML_PACK_URL", srv.URL+"/pack.toml")
	t.Setenv("ML_DESKTOP", filepath.Join(root, "desk"))
	os.MkdirAll(filepath.Join(root, "desk"), 0o755)
	st := newState("setup")
	if err := runSetup(st, 4096); err != nil {
		t.Fatal(err)
	}
	st.closeLog()
	lay := getLayout()
	cfg := readText(filepath.Join(lay.Inst, "instance.cfg"))
	if strings.Contains(cfg, "Join") || !strings.Contains(cfg, "MaxMemAlloc=4096") || !strings.Contains(cfg, srv.URL+"/pack.toml") {
		t.Errorf("instance.cfg:\n%s", cfg)
	}
	if mmc := readText(filepath.Join(lay.Inst, "mmc-pack.json")); !strings.Contains(mmc, "\"version\": \"47.4.26\"") {
		t.Errorf("mmc-pack.json:\n%s", mmc)
	}
	sd, _ := os.ReadFile(filepath.Join(lay.MC, "servers.dat"))
	if !bytes.Contains(sd, []byte("FleshCraft")) {
		t.Error("servers.dat missing")
	}
	pcfg := readText(filepath.Join(lay.Data, "prismlauncher.cfg"))
	for _, want := range []string{"SelectedInstance=MagicLives", "AutomaticJavaDownload=true", "Analytics=false"} {
		if !strings.Contains(pcfg, want) {
			t.Errorf("prismlauncher.cfg lacks %s", want)
		}
	}
	for _, f := range []string{"packwiz-installer-bootstrap.jar", "packwiz-installer.jar", "options.txt"} {
		if !fileExists(filepath.Join(lay.MC, f)) {
			t.Errorf("%s missing", f)
		}
	}
	if runtime.GOOS == "windows" {
		for _, p := range []string{filepath.Join(root, "desk", "FleshCraft.lnk"), lay.Starter, filepath.Join(root, "FleshCraft.ico")} {
			if !fileExists(p) {
				t.Errorf("%s missing", p)
			}
		}
		if tg := lnkTarget(filepath.Join(root, "desk", "FleshCraft.lnk")); !strings.EqualFold(tg, lay.Starter) {
			t.Errorf("shortcut points to %q", tg)
		}
	}
	if !strings.Contains(readText(filepath.Join(root, "setup-log.txt")), "FleshCraft is installed!") {
		t.Error("setup log incomplete")
	}
	// upgrade: an old install that joins the server, started from the icon
	os.WriteFile(filepath.Join(lay.Inst, "instance.cfg"), []byte(oldInstanceCfg), 0o644)
	t.Setenv("ML_NO_LAUNCH", "1")
	t.Setenv("ML_NO_SELFUPDATE", "1")
	ps := newState("play")
	if err := runPlay(ps, true); err != nil {
		t.Fatal(err)
	}
	ps.closeLog()
	if cfg := readText(filepath.Join(lay.Inst, "instance.cfg")); strings.Contains(cfg, "JoinServer") || !strings.Contains(cfg, "totalTimePlayed=11810") {
		t.Errorf("upgrade did not clean instance.cfg:\n%s", cfg)
	}
	// running setup again over the upgraded install keeps the player's server list
	os.WriteFile(filepath.Join(lay.MC, "servers.dat"), []byte("mine"), 0o644)
	s2 := newState("setup")
	if err := runSetup(s2, 0); err != nil {
		t.Fatal(err)
	}
	s2.closeLog()
	if b, _ := os.ReadFile(filepath.Join(lay.MC, "servers.dat")); string(b) != "mine" {
		t.Error("player's server list overwritten")
	}
	if cfg := readText(filepath.Join(lay.Inst, "instance.cfg")); !strings.Contains(cfg, "MaxMemAlloc=6144") {
		t.Errorf("RAM from the existing install should be kept when Auto is picked:\n%s", cfg)
	}
}

// TestSelfUpdateCheck: an older launcher.json is ignored, a newer one is offered.
func TestSelfUpdateCheck(t *testing.T) {
	ver := "1.1.1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "{\"version\":\"%s\",\"windows\":{\"url\":\"w\"},\"mac\":{\"url\":\"m\"},\"linux\":{\"url\":\"l\"}}", ver)
	}))
	defer srv.Close()
	t.Setenv("ML_UPDATE_URL", srv.URL)
	if _, ok := checkLauncherUpdate(newState("play")); ok {
		t.Error("1.1.1 is older than this launcher")
	}
	ver = "1.1.4"
	if _, ok := checkLauncherUpdate(newState("play")); !ok {
		t.Error("1.1.4 should be offered")
	}
	t.Setenv("ML_SELFUPDATED", "1")
	if _, ok := checkLauncherUpdate(newState("play")); ok {
		t.Error("no second update right after a restart")
	}
}
