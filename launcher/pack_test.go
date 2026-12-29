package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestPackShader: the pack says where Modrinth has the shader but never contains it, as its license asks. Its index still
// names the four shader files that the pack used to bring, or packwiz (in the launchers up to 1.1.3) would delete them from
// the computers of players who have them.
func TestPackShader(t *testing.T) {
	in, _ := os.ReadDir(filepath.Join("..", "shaderpacks"))
	if len(in) != 1 || in[0].Name() != "complementary-reimagined.pw.toml" {
		t.Errorf("shaderpacks may only hold the shader's Modrinth entry: %v", in)
	}
	meta := readText(filepath.Join("..", "shaderpacks", "complementary-reimagined.pw.toml"))
	file := regexp.MustCompile(`filename = "(.+)"`).FindStringSubmatch(meta)[1]
	has(t, meta, `url = "`+modrinth, `mod-id = "HVnmMxH1"`, `hash-format = "sha512"`)
	if got := readText(filepath.Join("..", "config", "oculus.properties")); got != "shaderPack="+file+"\nenableShaders=true\n" {
		t.Errorf("the shader must be on in a new install: %q", got)
	}
	readme := readText(filepath.Join("..", "README.md"))
	has(t, readme, "https://www.complementary.dev/", "EminGT", "FleshCraft's responsibility")
	hasNot(t, readme, "Spooklementary", "Hysteria")
	index := readText(filepath.Join("..", "index.toml"))
	kept := 0
	for _, e := range strings.Split(index, "[[files]]")[1:] {
		if !strings.Contains(e, `file = "shaderpacks/`) || strings.Contains(e, `file = "shaderpacks/complementary-reimagined.pw.toml"`) {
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

// TestPanelsGetClearOnce: an install with WIGO's old default gets the new one a single time; a player's own value stays.
func TestPanelsGetClearOnce(t *testing.T) {
	has(t, readText(filepath.Join("..", "config", "wigo.json")), `"transparency":50,`)
	const rest = `{"enabled":true,"transparency":%,"size":80}`
	with := func(v string) string { return strings.Replace(rest, "%", v, 1) }
	for old, want := range map[string]string{"": "50", "0": "50", " 0 ": " 50 ", "35": "35", "100": "100", "0.5": "0.5"} {
		l := home(t)
		dir := filepath.Join(l.lay.Root, "kit")
		makeTestKit(t, dir, "1", map[string]string{"pack/mods/a.jar": "a", "pack/config/wigo.json": with("50")})
		list := filepath.Join(dir, kitListFile)
		var k map[string]any
		json.Unmarshal([]byte(readText(list)), &k)
		k["keep"] = []string{"config/wigo.json"}
		b, _ := json.Marshal(k)
		os.WriteFile(list, b, 0o644)
		l.kit, _ = readKit(dir)
		if old != "" {
			put(t, with(old), l.lay.MC, "config", "wigo.json")
		}
		check := func(want string) {
			t.Helper()
			if err := l.install(); err != nil {
				t.Fatal(err)
			}
			if got := readText(filepath.Join(l.lay.MC, "config", "wigo.json")); got != with(want) {
				t.Errorf("from %q: got %s, want %s", old, got, want)
			}
		}
		check(want)
		put(t, with("0"), l.lay.MC, "config", "wigo.json") // the player wants solid panels
		k2 := l.kit
		l = newLauncher() // also after the launcher was closed
		l.kit = k2
		check("0")
		l.logFile.Close() // Windows cannot delete an open file
	}
}
