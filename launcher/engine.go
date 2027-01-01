package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// The engine is Prism Launcher, an open-source program that knows how to start Minecraft with Forge. FleshCraft has its
// own copy; a Prism the player installed elsewhere is never touched.

const prismVersionFile = "magiclives-prism-version.txt" // holds for example "11.1.1 windows-amd64"

func unpackPrism(arc string, lay layout) error {
	switch {
	case runtime.GOOS == "darwin":
		// the zip holds "Prism Launcher.app"; the player's data is elsewhere (PrismData)
		stage := lay.PrismApp + ".new"
		os.RemoveAll(stage)
		defer os.RemoveAll(stage)
		if err := unzipTo(arc, stage, ""); err != nil {
			return err
		}
		apps, _ := filepath.Glob(filepath.Join(stage, "*.app"))
		if len(apps) == 0 {
			return fmt.Errorf("no .app in %s", filepath.Base(arc))
		}
		os.RemoveAll(lay.PrismApp)
		return os.Rename(apps[0], lay.PrismApp)
	case strings.HasSuffix(arc, ".tar.gz"):
		return untarGz(arc, lay.PrismDir)
	}
	if err := unzipTo(arc, lay.PrismDir, commonTop(arc)); err != nil {
		return err
	}
	portable := filepath.Join(lay.PrismDir, "portable.txt") // tells Prism to keep its data in this folder
	if !fileExists(portable) {
		return os.WriteFile(portable, nil, 0o644)
	}
	return nil
}

func unpackJava(arc string, lay layout) error {
	dir := filepath.Join(lay.Data, "java", "fleshcraft-java-17")
	os.RemoveAll(dir)
	if strings.HasSuffix(arc, ".tar.gz") {
		return untarGz(arc, dir)
	}
	return unzipTo(arc, dir, commonTop(arc))
}

// commonTop returns the one folder that everything in a zip sits in ("" when there is none).
func commonTop(arc string) string {
	zr, err := zip.OpenReader(arc)
	if err != nil {
		return ""
	}
	defer zr.Close()
	top := ""
	for _, f := range zr.File {
		i := strings.Index(f.Name, "/")
		if i < 0 || (top != "" && f.Name[:i+1] != top) {
			return ""
		}
		top = f.Name[:i+1]
	}
	return top
}

// unzipTo extracts a zip into dir, keeping file modes and symlinks (macOS apps need both).
func unzipTo(arc, dir, strip string) error {
	zr, err := zip.OpenReader(arc)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		name := strings.TrimPrefix(f.Name, strip)
		if name == "" || !safePath(strings.TrimSuffix(name, "/")) {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		if f.Mode()&os.ModeSymlink != 0 && runtime.GOOS != "windows" {
			target, _ := io.ReadAll(rc)
			rc.Close()
			os.Remove(p)
			if err := os.Symlink(string(target), p); err != nil {
				return err
			}
			continue
		}
		perm := f.Mode().Perm()
		if perm == 0 {
			perm = 0o644
		}
		err = writeFrom(p, rc, perm|0o200)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func untarGz(arc, dir string) error {
	f, err := os.Open(arc)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(strings.TrimPrefix(h.Name, "./"), "/")
		if name == "" || name == "." || !safePath(name) {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if h.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeReg:
			os.Remove(p) // never write through a link that is already there
			err = writeFrom(p, tr, os.FileMode(h.Mode).Perm()|0o200)
		case tar.TypeSymlink:
			os.Remove(p)
			err = os.Symlink(h.Linkname, p)
		case tar.TypeLink: // a second name for a file earlier in the archive; Prism's Linux build uses these
			from := strings.TrimPrefix(h.Linkname, "./")
			if !safePath(from) {
				continue
			}
			os.Remove(p)
			err = os.Link(filepath.Join(dir, filepath.FromSlash(from)), p)
		}
		if err != nil {
			return err
		}
	}
}

func writeFrom(p string, r io.Reader, perm os.FileMode) error {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

type sha struct{ hash.Hash }

func newSHA() sha         { return sha{sha256.New()} }
func (s sha) hex() string { return hex.EncodeToString(s.Sum(nil)) }

func sha256Of(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	s := newSHA()
	_, err = io.Copy(s, f)
	return s.hex(), err
}

// ---- Prism's normal profile: it signs the player in and starts the game ----------------------------------------------

func configurePrism(lay layout) error {
	if err := os.MkdirAll(filepath.Join(lay.Data, "icons"), 0o755); err != nil {
		return err
	}
	p := filepath.Join(lay.Data, "prismlauncher.cfg")
	text := readText(p)
	if strings.TrimSpace(text) == "" {
		text = "[General]\nConfigVersion=1.3\nLanguage=en_US\nApplicationTheme=dark\nIconTheme=pe_colored\n"
	}
	for _, kv := range [][2]string{
		{"Analytics", "false"}, {"AnalyticsSeen", "2"}, {"AutoUpdate", "false"}, {"IgnoreJavaWizard", "true"},
		{"UserAskedAboutAutomaticJavaDownload", "true"}, {"SelectedInstance", filepath.Base(lay.Inst)},
	} {
		text = setCfg(text, kv[0], kv[1])
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		return err
	}
	os.WriteFile(filepath.Join(lay.Data, "prismlauncher_update.cfg"), []byte("[General]\nauto_check=false\n"), 0o644)
	return os.WriteFile(filepath.Join(lay.Data, "icons", "fleshcraft.png"), prismIconPNG, 0o644)
}

const mmcPackTemplate = `{
    "components": [
        { "cachedName": "LWJGL 3", "cachedVersion": "3.3.1", "cachedVolatile": true, "dependencyOnly": true, "uid": "org.lwjgl3", "version": "3.3.1" },
        { "cachedName": "Minecraft", "cachedRequires": [ { "suggests": "3.3.1", "uid": "org.lwjgl3" } ], "cachedVersion": "%[1]s", "important": true, "uid": "net.minecraft", "version": "%[1]s" },
        { "cachedName": "Forge", "cachedRequires": [ { "equals": "%[1]s", "uid": "net.minecraft" } ], "cachedVersion": "%[2]s", "uid": "net.minecraftforge", "version": "%[2]s" }
    ],
    "formatVersion": 1
}
`

// writeInstance describes FleshCraft to Prism: which Minecraft and Forge, how much memory, which Java. It leaves out
// everything that used the network: the update command that ran before every start, and joining a server.
func writeInstance(lay layout, minecraft, forge string, memMB int) error {
	if err := os.MkdirAll(lay.MC, 0o755); err != nil {
		return err
	}
	have := componentVersions(lay.Inst)
	mmc := filepath.Join(lay.Inst, "mmc-pack.json")
	if have["net.minecraft"] != minecraft || have["net.minecraftforge"] != forge {
		if err := os.WriteFile(mmc, []byte(fmt.Sprintf(mmcPackTemplate, minecraft, forge)), 0o644); err != nil {
			return err
		}
	}
	cfg := filepath.Join(lay.Inst, "instance.cfg")
	if err := os.WriteFile(cfg, []byte(instanceCfg(readText(cfg), memMB, findJava(lay))), 0o644); err != nil {
		return err
	}
	opts := filepath.Join(lay.MC, "options.txt")
	if !fileExists(opts) {
		return os.WriteFile(opts, []byte("onboardAccessibility:false\nskipMultiplayerWarning:true\n"), 0o644)
	}
	return nil
}

func instanceCfg(old string, memMB int, java string) string {
	text := old
	if strings.TrimSpace(text) == "" {
		text = "[General]\n"
	}
	set := [][2]string{
		{"ConfigVersion", "1.3"}, {"InstanceType", "OneSix"}, {"name", instanceName}, {"iconKey", "fleshcraft"}, {"notes", ""},
		{"OverrideCommands", "true"}, {"PreLaunchCommand", ""},
		{"OverrideMemory", "true"}, {"MinMemAlloc", fmt.Sprint(min(memMB, 2048))}, {"MaxMemAlloc", fmt.Sprint(memMB)}, {"LowMemWarning", "false"},
		{"OverrideConsole", "true"}, {"ShowConsole", "false"}, {"AutoCloseConsole", "true"}, {"ShowConsoleOnError", "true"},
	}
	if java != "" {
		set = append(set, [][2]string{{"AutomaticJava", "false"}, {"OverrideJavaLocation", "true"}, {"JavaPath", iniValue(filepath.ToSlash(java))}}...)
	}
	for _, kv := range set {
		text = setCfg(text, kv[0], kv[1])
	}
	text, _ = removeAutoJoin(text)
	return text
}

var plainValue = regexp.MustCompile(`^[A-Za-z0-9_./:+ -]*$`)

// iniValue writes a value the way Prism's settings files expect: anything unusual goes in quotes.
func iniValue(v string) string {
	if plainValue.MatchString(v) {
		return v
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`
}

// componentVersions reads which Minecraft, Forge and so on an instance uses.
func componentVersions(inst string) map[string]string {
	var p struct {
		Components []struct{ UID, Version, CachedVersion string }
	}
	json.Unmarshal([]byte(readText(filepath.Join(inst, "mmc-pack.json"))), &p)
	out := map[string]string{}
	for _, c := range p.Components {
		if out[c.UID] = c.Version; c.Version == "" {
			out[c.UID] = c.CachedVersion
		}
	}
	return out
}

// findJava finds the Java 17 that belongs to FleshCraft: the one its settings name, or any in Prism's own java folder.
func findJava(lay layout) string {
	exe := []string{"java"}
	if runtime.GOOS == "windows" {
		exe = []string{"javaw.exe", "java.exe"}
	}
	if p := strings.Trim(getCfg(readText(filepath.Join(lay.Inst, "instance.cfg")), "JavaPath"), `"`); p != "" && filepath.IsAbs(filepath.FromSlash(p)) && fileExists(p) {
		return filepath.FromSlash(p)
	}
	for _, name := range exe {
		var found string
		filepath.WalkDir(filepath.Join(lay.Data, "java"), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && d.Name() == name && filepath.Base(filepath.Dir(p)) == "bin" && (found == "" || isJava17(p) && !isJava17(found)) {
				found = p
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

// isJava17 reads the "release" file every Java comes with.
func isJava17(java string) bool {
	return strings.Contains(readText(filepath.Join(filepath.Dir(filepath.Dir(java)), "release")), `JAVA_VERSION="17`)
}

// ---- what is on this computer ----------------------------------------------------------------------------------------

// missingGameFiles names the parts of Minecraft itself that are not here yet. They belong to Mojang, so a kit for
// everyone cannot contain them; Prism fetches them from Mojang on the first start, after the player has signed in.
func missingGameFiles(lay layout) []string {
	vers := componentVersions(lay.Inst)
	mc, forge := vers["net.minecraft"], vers["net.minecraftforge"]
	if mc == "" || forge == "" {
		return []string{"mmc-pack.json"}
	}
	var out []string
	need := func(rel string) {
		if !fileExists(filepath.Join(lay.Data, filepath.FromSlash(rel))) {
			out = append(out, rel)
		}
	}
	type library struct {
		Name  string
		Rules []struct {
			Action string
			OS     struct{ Name string }
		}
	}
	var libs []library
	for uid, v := range vers {
		if v == "" || fileExists(filepath.Join(lay.Inst, "patches", uid+".json")) {
			continue
		}
		rel := "meta/" + uid + "/" + v + ".json"
		need(rel)
		var m struct {
			AssetIndex            struct{ ID string }
			Libraries, MavenFiles []library
		}
		json.Unmarshal([]byte(readText(filepath.Join(lay.Data, filepath.FromSlash(rel)))), &m)
		libs = append(append(libs, m.Libraries...), m.MavenFiles...)
		if m.AssetIndex.ID != "" {
			need("assets/indexes/" + m.AssetIndex.ID + ".json")
		}
	}
	need("libraries/com/mojang/minecraft/" + mc + "/minecraft-" + mc + "-client.jar")
	need("libraries/net/minecraftforge/forge/" + mc + "-" + forge + "/forge-" + mc + "-" + forge + "-client.jar") // made on the first start
	// Files for both kinds of processor are listed. Java decides which kind counts, so the shorter list of missing ones is the true one.
	base := len(out)
	var best []string
	for i, cpu := range []string{"-x86_64", "-arm64"} {
		out = out[:base:base]
		for _, l := range libs {
			wanted := len(l.Rules) == 0
			for _, r := range l.Rules {
				if r.OS.Name == "" || r.OS.Name == systemName+cpu || r.OS.Name == systemName && cpu == "-x86_64" {
					wanted = r.Action == "allow"
				}
			}
			if p := libraryPath(l.Name); wanted && p != "" {
				need("libraries/" + p)
			}
		}
		if i == 0 || len(out) < len(best) {
			best = out
		}
	}
	return best
}

// fetched counts Minecraft's pictures, sounds and languages: how many are here, and how many there will be. They are most
// of what the first start fetches.
func fetched(lay layout) (have, all int) {
	lists, _ := filepath.Glob(filepath.Join(lay.Data, "assets", "indexes", "*.json"))
	for _, list := range lists {
		var index struct {
			Objects map[string]struct{ Hash string }
		}
		json.Unmarshal([]byte(readText(list)), &index)
		for _, o := range index.Objects {
			if all++; len(o.Hash) > 2 && fileExists(filepath.Join(lay.Data, "assets", "objects", o.Hash[:2], o.Hash)) {
				have++
			}
		}
	}
	return have, all
}

// systemName is what Minecraft's file lists call this system.
var systemName = map[string]string{"darwin": "osx"}[runtime.GOOS] + map[string]string{"windows": "windows", "linux": "linux"}[runtime.GOOS]

// libraryPath turns a name like org.ow2.asm:asm:9.9.1 into its place in the libraries folder.
func libraryPath(name string) string {
	name, ext, found := strings.Cut(name, "@")
	if !found {
		ext = "jar"
	}
	p := strings.Split(name, ":")
	if len(p) < 3 {
		return ""
	}
	file := p[1] + "-" + p[2]
	if len(p) > 3 {
		file += "-" + p[3]
	}
	return strings.ReplaceAll(p[0], ".", "/") + "/" + p[1] + "/" + p[2] + "/" + file + "." + ext
}

type prismAccounts struct {
	Accounts []struct {
		Active      bool
		Type        string
		Profile     struct{ ID, Name string }
		Entitlement struct{ OwnsMinecraft bool }
	}
}

// accountName is the Minecraft name of the player who signed in to FleshCraft's Prism ("" when nobody has).
func accountName(lay layout) string {
	var a prismAccounts
	json.Unmarshal([]byte(readText(filepath.Join(lay.Data, "accounts.json"))), &a)
	name := ""
	for _, x := range a.Accounts {
		if x.Type == "MSA" && x.Profile.Name != "" && x.Entitlement.OwnsMinecraft && (name == "" || x.Active) {
			name = x.Profile.Name
		}
	}
	return name
}
