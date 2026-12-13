package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var prismAssetRe = map[string]*regexp.Regexp{
	"windows-amd64": regexp.MustCompile("^PrismLauncher-Windows-MinGW-w64-Portable-[0-9.]+\\.zip$"),
	"windows-arm64": regexp.MustCompile("^PrismLauncher-Windows-MinGW-arm64-Portable-[0-9.]+\\.zip$"),
	"darwin":        regexp.MustCompile("^PrismLauncher-macOS-[0-9.]+\\.zip$"),
	"linux-amd64":   regexp.MustCompile("^PrismLauncher-Linux-Qt6-Portable-[0-9.]+\\.tar\\.gz$"),
}

var prismFallbackName = map[string]string{
	"windows-amd64": "PrismLauncher-Windows-MinGW-w64-Portable-%s.zip",
	"windows-arm64": "PrismLauncher-Windows-MinGW-arm64-Portable-%s.zip",
	"darwin":        "PrismLauncher-macOS-%s.zip",
	"linux-amd64":   "PrismLauncher-Linux-Qt6-Portable-%s.tar.gz",
}

type prismAsset struct {
	Version, Name, URL, SHA256 string
	Size                       int64
}

// pickPrismAsset reads a GitHub "latest release" answer and returns the portable build for this computer.
func pickPrismAsset(apiJSON []byte, key string) (prismAsset, error) {
	var rel struct {
		Tag    string
		Assets []struct {
			Name, URL, Digest string
			Size              int64
		}
	}
	var raw map[string]any
	if err := json.Unmarshal(apiJSON, &raw); err != nil {
		return prismAsset{}, err
	}
	rel.Tag, _ = raw["tag_name"].(string)
	as, _ := raw["assets"].([]any)
	re := prismAssetRe[key]
	if re == nil {
		return prismAsset{}, fmt.Errorf("this computer (%s) isn't supported", key)
	}
	for _, a := range as {
		m, _ := a.(map[string]any)
		name, _ := m["name"].(string)
		if !re.MatchString(name) {
			continue
		}
		url, _ := m["browser_download_url"].(string)
		dig, _ := m["digest"].(string)
		size, _ := m["size"].(float64)
		return prismAsset{Version: strings.TrimPrefix(rel.Tag, "v"), Name: name, URL: url,
			SHA256: strings.TrimPrefix(dig, "sha256:"), Size: int64(size)}, nil
	}
	return prismAsset{}, fmt.Errorf("no Prism Launcher download for %s in release %s", key, rel.Tag)
}

func fallbackPrismAsset(key string) prismAsset {
	name := fmt.Sprintf(prismFallbackName[key], prismFallback)
	return prismAsset{Version: prismFallback, Name: name,
		URL: "https://github.com/PrismLauncher/PrismLauncher/releases/download/" + prismFallback + "/" + name}
}

func installPrism(st *state, lay layout) error {
	st.step(1, 5, "Prism Launcher (the game launcher)")
	key := platformKey()
	verFile := filepath.Join(lay.Root, "magiclives-prism-version.txt")
	have := strings.TrimSpace(readText(verFile))
	installed := fileExists(lay.PrismExe)
	var asset prismAsset
	body, err := get(env("ML_PRISM_API", prismAPIDefault))
	if err == nil {
		asset, err = pickPrismAsset(body, key)
	}
	if err != nil {
		if installed {
			st.say("   Couldn't ask GitHub for the newest Prism right now; keeping the one you have.")
			return nil
		}
		asset = fallbackPrismAsset(key)
	}
	want := asset.Version + " " + key
	if installed && have == want {
		st.say(fmt.Sprintf("   Prism Launcher %s (newest) is already installed.", asset.Version))
		return nil
	}
	if installed && prismRunning(lay) {
		st.say("   Prism Launcher is open, so it is updated next time.")
		return nil
	}
	st.say(fmt.Sprintf("   Downloading Prism Launcher %s (about 45 MB)...", asset.Version))
	tmp, err := os.MkdirTemp("", "fleshcraft-")
	if err != nil {
		return fmt.Errorf("can't make a temporary folder: %v", err)
	}
	defer os.RemoveAll(tmp)
	arc := filepath.Join(tmp, filepath.Base(asset.Name))
	err = download(st, asset.URL, arc, asset.SHA256, func(done, total int64) {
		if total > 0 {
			st.setPercent(float64(done) * 20 / float64(total))
			st.setDetail(fmt.Sprintf("%.0f of %.0f MB", float64(done)/1e6, float64(total)/1e6))
		}
	})
	if err != nil {
		return fmt.Errorf("couldn't download Prism Launcher (%v)", err)
	}
	st.say("   Unpacking...")
	st.setDetail("Unpacking...")
	if err := unpackPrism(arc, lay); err != nil {
		return fmt.Errorf("couldn't unpack Prism Launcher (%v)", err)
	}
	os.WriteFile(verFile, []byte(want), 0o644)
	st.setDetail("")
	st.say("   Done.")
	return nil
}

func unpackPrism(arc string, lay layout) error {
	switch {
	case runtime.GOOS == "darwin":
		// the zip holds "Prism Launcher.app"; replace the old app, keep PrismData
		os.RemoveAll(lay.PrismApp + ".new")
		stage := lay.PrismApp + ".new"
		if err := unzipTo(arc, stage, ""); err != nil {
			return err
		}
		apps, _ := filepath.Glob(filepath.Join(stage, "*.app"))
		if len(apps) == 0 {
			os.RemoveAll(stage)
			return fmt.Errorf("no .app in the Prism download")
		}
		os.RemoveAll(lay.PrismApp)
		if err := os.Rename(apps[0], lay.PrismApp); err != nil {
			return err
		}
		os.RemoveAll(stage)
		return nil
	case strings.HasSuffix(arc, ".tar.gz"):
		return untarGz(arc, lay.PrismDir)
	default:
		if err := os.MkdirAll(lay.PrismDir, 0o755); err != nil {
			return err
		}
		// some zips have one top folder; strip it
		strip := ""
		if zr, err := zip.OpenReader(arc); err == nil {
			strip = commonTop(zr.File)
			zr.Close()
		}
		if err := unzipTo(arc, lay.PrismDir, strip); err != nil {
			return err
		}
		if !fileExists(filepath.Join(lay.PrismDir, "portable.txt")) {
			os.WriteFile(filepath.Join(lay.PrismDir, "portable.txt"), nil, 0o644)
		}
		return nil
	}
}

func commonTop(files []*zip.File) string {
	top := ""
	for _, f := range files {
		i := strings.Index(f.Name, "/")
		if i < 0 {
			return ""
		}
		t := f.Name[:i+1]
		if top == "" {
			top = t
		} else if top != t {
			return ""
		}
	}
	if strings.HasSuffix(top, ".app/") {
		return ""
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
		if name == "" || strings.Contains(name, "..") {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		mode := f.Mode()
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
		if mode&os.ModeSymlink != 0 && runtime.GOOS != "windows" {
			target, _ := io.ReadAll(rc)
			rc.Close()
			os.Remove(p)
			if err := os.Symlink(string(target), p); err != nil {
				return err
			}
			continue
		}
		perm := mode.Perm()
		if perm == 0 {
			perm = 0o644
		}
		if err := writeFrom(p, rc, perm|0o200); err != nil {
			rc.Close()
			if runtime.GOOS == "windows" && (strings.Contains(err.Error(), "used by another process") || strings.Contains(err.Error(), "Access is denied")) {
				return fmt.Errorf("%s is in use; Prism Launcher or the game is still open", filepath.Base(p))
			}
			return err
		}
		rc.Close()
	}
	return nil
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
		if strings.Contains(h.Name, "..") {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(h.Name))
		switch h.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(p, 0o755)
		case tar.TypeSymlink:
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.Remove(p)
			os.Symlink(h.Linkname, p)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := writeFrom(p, tr, os.FileMode(h.Mode).Perm()|0o200); err != nil {
				return err
			}
		}
	}
}

// configurePrism writes the Prism settings FleshCraft needs (Java downloads by itself, no analytics, our instance selected).
func configurePrism(st *state, lay layout, ramMB int) error {
	st.step(2, 5, "Setting up Prism (Java downloads by itself)")
	if err := os.MkdirAll(lay.Data, 0o755); err != nil {
		return fmt.Errorf("couldn't save Prism's settings (%v)", err)
	}
	p := filepath.Join(lay.Data, "prismlauncher.cfg")
	text := readText(p)
	if strings.TrimSpace(text) == "" {
		text = "[General]\n"
	}
	set := [][2]string{
		{"Language", "en_US"}, {"Analytics", "false"}, {"AnalyticsSeen", "2"},
		{"AutomaticJavaDownload", "true"}, {"AutomaticJavaSwitch", "true"}, {"UserAskedAboutAutomaticJavaDownload", "true"},
		{"IgnoreJavaWizard", "true"}, {"AutoUpdate", "false"}, {"LowMemWarning", "false"},
		{"ShowConsole", "false"}, {"ShowConsoleOnError", "true"}, {"AutoCloseConsole", "true"},
		{"SelectedInstance", instanceFolder},
	}
	if getCfg(text, "ApplicationTheme") == "" {
		set = append(set, [2]string{"ApplicationTheme", "dark"})
	}
	if getCfg(text, "IconTheme") == "" {
		set = append(set, [2]string{"IconTheme", "pe_colored"})
	}
	if getCfg(text, "ConfigVersion") == "" {
		set = append(set, [2]string{"ConfigVersion", "1.3"})
	}
	for _, kv := range set {
		text = setCfg(text, kv[0], kv[1])
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		return fmt.Errorf("couldn't save Prism's settings (%v)", err)
	}
	// Prism's own updater stays off; the launcher brings the newest Prism
	os.WriteFile(filepath.Join(lay.Data, "prismlauncher_update.cfg"), []byte("[General]\nauto_check=false\n"), 0o644)
	icons := filepath.Join(lay.Data, "icons")
	os.MkdirAll(icons, 0o755)
	os.WriteFile(filepath.Join(icons, "fleshcraft.png"), prismIconPNG, 0o644)
	return nil
}

func readText(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}
