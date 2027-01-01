package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A kit is what a new computer needs to install FleshCraft: a folder called FleshCraft-Files
// (or that folder as a zip). It comes in one piece with the launcher (own.go), sits next to it, or is chosen by the player.
// tools/make-kit.py builds it.
//
//	fleshcraft-files.json   what is inside, with the size and SHA-256 of every file
//	                        and where Modrinth has the shader, which may not be in the kit itself
//	pack/                   mods and configs, exactly as they go into the game folder
//	engine/                 Prism Launcher, one archive for each system
//	java/                   Java 17, one archive for each system
//	licenses/               whose work this is, under which terms, and where its source code is
//	minecraft/              only in a personal kit made from your own install: Minecraft's own files
const (
	kitFolder   = "FleshCraft-Files"
	kitListFile = "fleshcraft-files.json"
)

type kitFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type kitPart struct {
	File    string `json:"file"`
	Version string `json:"version"`
}

type kitList struct {
	Format    int                `json:"format"`
	Version   string             `json:"version"`
	Minecraft string             `json:"minecraft"`
	Forge     string             `json:"forge"`
	Keep      []string           `json:"keep"` // settings files that stay as the player left them
	Engine    map[string]kitPart `json:"engine"`
	Java      map[string]kitPart `json:"java"`
	Files     []kitFile          `json:"files"`
	Downloads []download         `json:"downloads"` // fetched from Modrinth, see shader.go
}

type kit struct {
	kitList
	Name string // what the page calls it
	Path string // the folder or the zip
}

// open gives access to the kit's files, whether it is a folder or a zip (with or without a top folder).
func (k *kit) open() (fs.FS, func(), error) { return openKit(k.Path) }

func openKit(p string) (fs.FS, func(), error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, nil, err
	}
	if fi.IsDir() {
		return os.DirFS(p), func() {}, nil
	}
	zr, err := zip.OpenReader(p)
	if err != nil {
		return nil, nil, err
	}
	var files fs.FS = zr
	if _, err := fs.Stat(files, kitListFile); err != nil {
		for _, at := range []string{"*/", "*.app/Contents/Resources/" + kitFolder + "/"} { // the second is a Mac download that is still zipped
			if m, _ := fs.Glob(files, at+kitListFile); len(m) == 1 {
				files, _ = fs.Sub(files, path.Dir(m[0]))
			}
		}
	}
	return files, func() { zr.Close() }, nil
}

func readKit(p string) (*kit, error) {
	if filepath.Base(p) == kitListFile {
		p = filepath.Dir(p)
	}
	p = kitIn(p)
	files, done, err := openKit(p)
	if err != nil {
		return nil, err
	}
	defer done()
	b, err := fs.ReadFile(files, kitListFile)
	if err != nil {
		return nil, err
	}
	k := &kit{Name: filepath.Base(p), Path: p}
	if err := json.Unmarshal(b, &k.kitList); err != nil {
		return nil, err
	}
	if k.Format != 1 || k.Minecraft == "" || k.Forge == "" || len(k.Files) == 0 {
		return nil, fmt.Errorf("%s is not a FleshCraft kit this launcher can read", k.Name)
	}
	for _, f := range k.Files {
		if !safePath(f.Path) {
			return nil, fmt.Errorf("the kit names a file outside its folder: %q", f.Path)
		}
	}
	for _, d := range k.Downloads {
		if !safePath(d.Path) {
			return nil, fmt.Errorf("the kit names a file outside its folder: %q", d.Path)
		}
	}
	return k, nil
}

// safePath accepts only plain relative paths, so a damaged or hostile kit cannot write outside the game folder.
func safePath(p string) bool {
	return p != "." && fs.ValidPath(p) && !strings.ContainsAny(p, "\\:\x00")
}

var errLocked = &problem{"The files are locked", "This computer does not let the launcher read its files where they are now. Move FleshCraft into a new folder in your home folder, then open it there."}

// findKit looks in this download, at the place chosen last, then next to the launcher, then in the launcher's own folder. locked means that
// there are files, but the system does not let the launcher read them: macOS asks the player about some folders.
func findKit(chosen string, lay layout) (k *kit, locked bool) {
	if k := ownKit(); k != nil {
		return k, false
	}
	try := []string{}
	if chosen != "" {
		try = append(try, chosen)
	}
	for _, d := range []string{launcherFolder(), lay.Root} {
		if _, err := os.ReadDir(d); errors.Is(err, fs.ErrPermission) {
			locked = true
		}
		try = append(try, filepath.Join(d, kitFolder))
		zips, _ := filepath.Glob(filepath.Join(d, kitFolder+"*.zip"))
		sort.Sort(sort.Reverse(sort.StringSlice(zips)))
		try = append(try, zips...)
	}
	for _, p := range try {
		if fileExists(p) {
			k, err := readKit(p)
			if err == nil {
				return k, false
			}
			locked = locked || errors.Is(err, fs.ErrPermission)
		}
	}
	return nil, locked
}

// installed is <Root>/installed-files.json: what the last kit put into the game folder, so the next one can tidy up.
type installed struct {
	Version string   `json:"version"`
	Kit     string   `json:"kit"` // which kit it was, see id in own.go
	Files   []string `json:"files"`
}

func (l *launcher) installedFile() string { return filepath.Join(l.lay.Root, "installed-files.json") }

// earlierFiles lists what was put into the game folder before: by this launcher, or by the updater of launchers up to 1.1.3.
func (l *launcher) earlierFiles() []string {
	var in installed
	if json.Unmarshal([]byte(readText(l.installedFile())), &in) == nil && len(in.Files) > 0 {
		return in.Files
	}
	var old struct {
		Cached map[string]struct {
			Location string `json:"cachedLocation"`
		} `json:"cachedFiles"`
	}
	json.Unmarshal([]byte(readText(filepath.Join(l.lay.MC, "packwiz.json"))), &old)
	var out []string
	for _, f := range old.Cached {
		if f.Location != "" {
			out = append(out, filepath.ToSlash(f.Location))
		}
	}
	return out
}

// lacksMods says whether one of the kit's mods is not in the game folder. The big ones are only measured: reading them
// through would hold up the window.
func (l *launcher) lacksMods(k *kit) bool {
	for _, f := range k.Files {
		rest, ok := strings.CutPrefix(f.Path, "pack/mods/")
		if !ok {
			continue
		}
		p := filepath.Join(l.lay.MC, "mods", filepath.FromSlash(rest))
		if f.Size > 16<<20 && fileSize(p) != f.Size || f.Size <= 16<<20 && !matches(p, f) {
			return true
		}
	}
	return false
}

// copyChecked copies one file of the kit and fails when its content is not what the list promises.
// A file that is already there with the right content is left alone.
func copyChecked(files fs.FS, f kitFile, dest string, tick func(int64)) (changed bool, err error) {
	if fi, err := os.Stat(dest); err == nil && fi.Size() == f.Size {
		if sum, err := sha256Of(dest); err == nil && strings.EqualFold(sum, f.SHA256) {
			tick(f.Size)
			return false, nil
		}
	}
	in, err := files.Open(f.Path)
	if errors.Is(err, fs.ErrPermission) {
		return false, errLocked
	}
	if err != nil {
		return false, &problem{"A file is missing", f.Path + " is not in this copy of FleshCraft. Download FleshCraft again, then try again."}
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return false, err
	}
	sum := newSHA()
	if err := writeFrom(dest+".new", io.TeeReader(&ticking{in, tick}, sum), 0o644); err != nil {
		os.Remove(dest + ".new")
		return false, err
	}
	if !strings.EqualFold(sum.hex(), f.SHA256) {
		os.Remove(dest + ".new")
		return false, &problem{"A file is damaged", f.Path + " is not the original file. Download FleshCraft again, then try again."}
	}
	return true, os.Rename(dest+".new", dest)
}

type ticking struct {
	r    io.Reader
	tick func(int64)
}

func (t *ticking) Read(b []byte) (int, error) { n, err := t.r.Read(b); t.tick(int64(n)); return n, err }

// install puts FleshCraft together from the kit. It repairs and updates an existing install the same way, and never
// touches worlds, screenshots, options or mods the player added.
func (l *launcher) install() error {
	l.openLog("setup-log.txt")
	l.progress(1, "Looking at the files", "")
	lay, k := l.lay, l.kit
	if k == nil {
		found, locked := findKit("", lay)
		if locked {
			return errLocked
		}
		if found == nil {
			return &problem{"The files are missing", "Download FleshCraft again and open it, or choose the file you have, then try again."}
		}
		k = found
	}
	if len(processes(lay)) > 0 {
		return &problem{"FleshCraft is open", "Close Minecraft and Prism Launcher first, then try again."}
	}
	files, done, err := k.open()
	if err != nil {
		return err
	}
	defer done()
	l.say(fmt.Sprintf("Installing FleshCraft %s (Minecraft %s, Forge %s) from %s", k.Version, k.Minecraft, k.Forge, k.Path))

	byPath := map[string]kitFile{}
	for _, f := range k.Files {
		byPath[f.Path] = f
	}
	engine, needEngine := l.wantEngine(k)
	java, needJava := k.Java[javaKey], findJava(lay) == ""
	if needEngine && byPath[engine.File].Path == "" {
		return &problem{"Not for this machine", "This copy of FleshCraft has no Prism Launcher for this kind of computer (" + platformKey() + ")."}
	}
	if needJava && byPath[java.File].Path == "" {
		return &problem{"Not for this machine", "This copy of FleshCraft has no Java for this kind of computer (" + javaKey + ")."}
	}

	// the whole job, in bytes, for an honest percentage
	var total, did int64
	for _, f := range k.Files {
		if strings.HasPrefix(f.Path, "pack/") || strings.HasPrefix(f.Path, "licenses/") || strings.HasPrefix(f.Path, "minecraft/") || (needEngine && f.Path == engine.File) || (needJava && f.Path == java.File) {
			total += f.Size
		}
	}
	status, detail := "", ""
	tick := func(n int64) {
		did += n
		l.progress(2+96*float64(did)/float64(max(total, 1)), status, detail)
	}
	if needEngine {
		status, detail = "Setting up the engine", "Prism Launcher "+engine.Version
		if err := l.unpackPart(files, byPath[engine.File], tick, func(arc string) error { return unpackPrism(arc, lay) }); err != nil {
			return err
		}
		os.WriteFile(filepath.Join(lay.Root, prismVersionFile), []byte(engine.Version+" "+platformKey()), 0o644)
		l.say("Installed Prism Launcher " + engine.Version)
	}
	if needJava {
		status, detail = "Setting up Java", "Java "+java.Version
		if err := l.unpackPart(files, byPath[java.File], tick, func(arc string) error { return unpackJava(arc, lay) }); err != nil {
			return err
		}
		if findJava(lay) == "" {
			return fmt.Errorf("the Java in the kit has no java program inside")
		}
		l.say("Installed Java " + java.Version)
	}

	keep := map[string]bool{}
	for _, p := range k.Keep {
		keep[p] = true
	}
	var mine []string
	for _, f := range k.Files {
		if rest, ok := strings.CutPrefix(f.Path, "minecraft/"); ok {
			status, detail = "Copying Minecraft", path.Base(rest)
			if _, err := copyChecked(files, f, filepath.Join(lay.Data, filepath.FromSlash(rest)), tick); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(f.Path, "licenses/") {
			status, detail = "Copying the licenses", path.Base(f.Path)
			if _, err := copyChecked(files, f, filepath.Join(lay.Root, filepath.FromSlash(f.Path)), tick); err != nil {
				return err
			}
			continue
		}
		rest, ok := strings.CutPrefix(f.Path, "pack/")
		if !ok {
			continue
		}
		mine = append(mine, rest)
		dest := filepath.Join(lay.MC, filepath.FromSlash(rest))
		status, detail = "Copying the mods", path.Base(rest)
		if !strings.HasPrefix(rest, "mods/") {
			status = "Copying the settings"
		}
		if keep[rest] && fileExists(dest) {
			tick(f.Size)
			continue
		}
		changed, err := copyChecked(files, f, dest, tick)
		if err != nil {
			return err
		}
		if changed {
			l.say("   copied " + rest)
		}
	}
	l.tidy(mine)
	l.clearPanels()
	l.fetchAll(k.Downloads)

	l.progress(98, "Finishing", "Settings and Desktop icon")
	if err := writeInstance(lay, k.Minecraft, k.Forge, l.memory()); err != nil {
		return err
	}
	if err := configurePrism(lay); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(installed{k.Version, k.id(), mine}, "", " ")
	os.WriteFile(l.installedFile(), b, 0o644)
	os.Remove(filepath.Join(lay.MC, "packwiz.json")) // the old updater's notes no longer match; without them it checks everything afresh
	if err := makeShortcuts(l, lay); err != nil {
		l.say("The Desktop icon could not be made: " + err.Error())
	}
	l.change(func(s *settings) { s.KitPath = k.Path })
	l.progress(100, "It is ready", "")
	l.say("FleshCraft " + k.Version + " is installed in " + lay.Root)
	return nil
}

var oldTransparency = regexp.MustCompile(`("transparency"\s*:\s*)0(\s*[,}])`)

// clearPanels makes WIGO's panels half transparent in an install that still has the old default, 0. The file is the
// player's, so this happens once: whoever sets 0 again afterwards keeps it, and every other value stays. PLAY calls it
// too, for players who get a new launcher but no new kit.
func (l *launcher) clearPanels() {
	if l.set.WigoClear {
		return
	}
	p := filepath.Join(l.lay.MC, "config", "wigo.json")
	if old := readText(p); oldTransparency.MatchString(old) {
		err := writeFrom(p+".new", strings.NewReader(oldTransparency.ReplaceAllString(old, "${1}50${2}")), 0o644)
		if err == nil {
			err = os.Rename(p+".new", p)
		}
		if err != nil {
			os.Remove(p + ".new")
			l.say("The setting for WIGO's panels could not be changed: " + err.Error())
			return
		}
		l.say("   made WIGO's panels half transparent")
	}
	l.change(func(s *settings) { s.WigoClear = true })
}

// tidy moves files that an earlier version installed and this one no longer has (an old mod, for example) out of the
// game folder. They are kept in <Root>/replaced, not deleted. Shader packs stay: earlier versions brought some along, and
// a player who uses one must not lose it.
func (l *launcher) tidy(now []string) {
	have := map[string]bool{}
	for _, p := range now {
		have[p] = true
	}
	for _, p := range l.earlierFiles() {
		if have[p] || !safePath(p) || !strings.Contains(p, "/") || strings.HasPrefix(p, "shaderpacks/") {
			continue
		}
		from, to := filepath.Join(l.lay.MC, filepath.FromSlash(p)), filepath.Join(l.lay.Root, "replaced", filepath.FromSlash(p))
		if !fileExists(from) {
			continue
		}
		os.MkdirAll(filepath.Dir(to), 0o755)
		if strings.HasPrefix(path.Base(p), "magiclives-") { // FleshCraft's jar is big and comes with every update: only the last one stays aside
			older, _ := filepath.Glob(filepath.Join(filepath.Dir(to), "magiclives-*.jar"))
			for _, o := range older {
				os.Remove(o)
			}
		}
		os.Remove(to)
		if err := os.Rename(from, to); err == nil {
			l.say("   moved an older file away: " + p)
		}
	}
}

// unpackPart copies one archive out of the kit (checking it on the way) and unpacks it.
func (l *launcher) unpackPart(files fs.FS, f kitFile, tick func(int64), unpack func(string) error) error {
	tmp, err := os.MkdirTemp("", "fleshcraft-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	arc := filepath.Join(tmp, path.Base(f.Path))
	if _, err := copyChecked(files, f, arc, tick); err != nil {
		return err
	}
	return unpack(arc)
}

// wantEngine says whether Prism has to be unpacked: when there is none yet, or the kit has a newer one.
func (l *launcher) wantEngine(k *kit) (kitPart, bool) {
	part := k.Engine[platformKey()]
	if !fileExists(l.lay.PrismExe) {
		return part, true
	}
	have, _, _ := strings.Cut(strings.TrimSpace(readText(filepath.Join(l.lay.Root, prismVersionFile))), " ")
	return part, part.File != "" && have != "" && newer(part.Version, have)
}

// newer compares version numbers part by part: 12.0.0 is newer than 9.4.1.
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		var p, q int
		if i < len(x) {
			fmt.Sscan(x[i], &p)
		}
		if i < len(y) {
			fmt.Sscan(y[i], &q)
		}
		if p != q {
			return p > q
		}
	}
	return false
}
