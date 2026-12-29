package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestPackHasNoShaders: the pack brings no shader pack, but its index still names the four shader files that it used to
// bring, or packwiz (in the launchers up to 1.1.3) would delete them from the computers of players who have them.
func TestPackHasNoShaders(t *testing.T) {
	if fileExists(filepath.Join("..", "shaderpacks")) {
		t.Error("the pack has a shaderpacks folder again")
	}
	if got := readText(filepath.Join("..", "config", "oculus.properties")); got != "shaderPack=\nenableShaders=false\n" {
		t.Errorf("shaders must be off in a new install: %q", got)
	}
	index := readText(filepath.Join("..", "index.toml"))
	kept := 0
	for _, e := range strings.Split(index, "[[files]]")[1:] {
		if !strings.Contains(e, `file = "shaderpacks/`) {
			continue
		}
		kept++
		has(t, e, `alias = "packwiz-installer-bootstrap.jar"`, "preserve = true")
		hasNot(t, e, "metafile")
	}
	if kept != 4 {
		t.Errorf("index.toml has %d of the 4 entries that protect the players' shader packs", kept)
	}
	has(t, index, `file = "mods/oculus.pw.toml"`, `file = "mods/embeddium.pw.toml"`)
	// the hashes that packwiz checks
	sum := func(p ...string) string { s, _ := sha256Of(filepath.Join(append([]string{".."}, p...)...)); return s }
	has(t, readText(filepath.Join("..", "pack.toml")), sum("index.toml"))
	for _, m := range regexp.MustCompile(`file = "([^"]+)"\nhash = "([0-9a-f]+)"`).FindAllStringSubmatch(index, -1) {
		if _, err := os.Stat(filepath.Join("..", m[1])); err == nil && sum(m[1]) != m[2] {
			t.Errorf("index.toml has an old hash for %s", m[1])
		} else if err != nil && !strings.HasPrefix(m[1], "shaderpacks/") {
			t.Errorf("index.toml names %s, which is not there", m[1])
		}
	}
}

func TestUpdateKeepsShaderPacks(t *testing.T) {
	const pack, own = "shaderPack=Spook.zip\nenableShaders=true\n", "SHADOW_QUALITY=3\n"
	for _, from := range []string{"an earlier kit", "the old launcher"} {
		l := home(t)
		mc := l.lay.MC
		if from == "an earlier kit" {
			makeTestKit(t, filepath.Join(l.lay.Root, "one"), "1", map[string]string{"pack/mods/old.jar": "old", "pack/shaderpacks/Spook.zip": "shader", "pack/shaderpacks/Spook.zip.txt": "SHADOW_QUALITY=-1\n"})
			l.kit, _ = readKit(filepath.Join(l.lay.Root, "one"))
			if err := l.install(); err != nil {
				t.Fatal(err)
			}
		} else {
			put(t, oldInstanceCfg, l.lay.Inst, "instance.cfg")
			put(t, "old", mc, "mods", "old.jar")
			put(t, "shader", mc, "shaderpacks", "Spook.zip")
			put(t, `{"cachedFiles":{"a":{"cachedLocation":"mods/old.jar"},"b":{"cachedLocation":"shaderpacks/Spook.zip"},"c":{"cachedLocation":"shaderpacks/Spook.zip.txt"}}}`, mc, "packwiz.json")
		}
		put(t, own, mc, "shaderpacks", "Spook.zip.txt")
		put(t, "mine", mc, "shaderpacks", "My own.zip")
		put(t, pack, mc, "config", "mine.toml") // a settings file the kit keeps, as it does with oculus.properties
		makeTestKit(t, filepath.Join(l.lay.Root, "two"), "2", map[string]string{"pack/mods/new.jar": "new", "pack/config/mine.toml": "enableShaders=false\n"})
		for i := 0; i < 2; i++ { // an update, then a repair
			l.kit, _ = readKit(filepath.Join(l.lay.Root, "two"))
			if err := l.install(); err != nil {
				t.Fatal(err)
			}
			for p, want := range map[string]string{"shaderpacks/Spook.zip": "shader", "shaderpacks/Spook.zip.txt": own, "shaderpacks/My own.zip": "mine", "config/mine.toml": pack, "mods/old.jar": "", "mods/new.jar": "new"} {
				if got := readText(filepath.Join(mc, filepath.FromSlash(p))); got != want {
					t.Errorf("from %s, %s: got %q, want %q", from, p, got, want)
				}
			}
		}
	}
}
